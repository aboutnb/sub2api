#!/usr/bin/env python3
"""Prepare and promote a digest-pinned app without stopping the serving container.

Run on the production host. Preparation never changes the active Caddy config.
Promotion changes only the two app upstreams, keeps the old container running,
and records rollback state. Secrets are kept in mode-0600 local state files.
"""
import argparse
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import tempfile
import time
import urllib.request
from typing import NamedTuple


class Layout(NamedTuple):
    prefix: str
    directory: Path
    caddy: Path

    @property
    def app(self):
        return self.prefix + '-app'

    @property
    def network(self):
        return self.prefix + '-network'


LEGACY = Layout('flowai', Path('/root/flowai/deploy'), Path('/root/flowai/deploy/Caddyfile.flowai'))
AIVOZA = Layout('aivoza', Path('/root/aivoza-deploy'), Path('/root/aivoza-deploy/caddy/etc/Caddyfile'))
LAYOUTS = {layout.prefix: layout for layout in (LEGACY, AIVOZA)}
WALLET_DIR = Path('/run/aivoza/security')
WALLET_FILE = str(WALLET_DIR / 'wallet-admins.json')
WALLET_OWNER = (0, 1000)  # root:sub2api


def prepare_wallet_dir(layout):
    directory = layout.directory / 'security'
    try:
        directory.mkdir(mode=0o700)
    except FileExistsError:
        pass
    else:
        os.chown(directory, *WALLET_OWNER)
        directory.chmod(0o750)
    info = directory.lstat()
    if (not stat.S_ISDIR(info.st_mode) or (info.st_uid, info.st_gid) != WALLET_OWNER
            or stat.S_IMODE(info.st_mode) != 0o750):
        raise RuntimeError('Expected a dedicated security directory owned by root:1000, mode 0750')


def wallet_environment(layout, container, *, candidate=False):
    """Require a single shared read-only policy directory, including after rollback."""
    directory = layout.directory / 'security'
    resolved = directory.resolve()
    mounted = False
    for mount in container['Mounts']:
        if mount['Type'] != 'bind':
            raise RuntimeError('Unexpected non-bind app mount; manual review required')
        source = Path(mount['Source'])
        target = Path(mount['Destination'])
        if target == WALLET_DIR:
            if mounted or source != directory or mount['RW']:
                raise RuntimeError('Expected one read-only wallet policy mount from the deployment directory')
            mounted = True
        else:
            source = source.resolve()
            if (WALLET_DIR in target.parents or target in WALLET_DIR.parents or
                    resolved in source.parents or source in resolved.parents or source == resolved):
                raise RuntimeError('App mount overlaps the wallet policy directory; manual review required')
    env = dict(item.split('=', 1) for item in container['Config']['Env'] if '=' in item)
    if candidate and (not mounted or env.get('CRYPTO_ADMIN_FILE') != WALLET_FILE or 'CRYPTO_ADMIN_USER_IDS' in env):
        raise RuntimeError('Candidate must use only the shared wallet policy directory')
    # A mounted directory alone does not prove the rollback binary reads it.
    if env.get('CRYPTO_ADMIN_USER_IDS', '').strip():
        raise RuntimeError('Unsafe rollback: first stage a legacy container without wallet grants')
    if env.get('CRYPTO_ADMIN_FILE') not in (None, '', WALLET_FILE):
        raise RuntimeError('Unexpected wallet policy path; manual review required')
    env.pop('CRYPTO_ADMIN_USER_IDS', None)
    env['CRYPTO_ADMIN_FILE'] = WALLET_FILE
    return env


def read_state(args):
    state = json.loads(args.state.read_text())
    if (state.get('profile', 'flowai') != args.layout.prefix or
            state['caddy_path'] != str(args.layout.caddy)):
        raise RuntimeError('Deployment profile or Caddy path does not match saved state')
    return state


def run(*args, capture=True):
    result = subprocess.run(args, check=True, text=True, stdout=subprocess.PIPE if capture else None)
    return result.stdout.strip() if capture else ''


def inspect(name):
    return json.loads(run('docker', 'inspect', name))[0]


def private_write(path, text):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(fd, 'w') as stream:
        stream.write(text)
        stream.flush()
        os.fsync(stream.fileno())


def healthy(port):
    with urllib.request.urlopen(f'http://127.0.0.1:{port}/health', timeout=5) as response:
        return response.status == 200 and json.load(response).get('status') == 'ok'


def app_upstreams(config):
    # Restrict replacement to complete reverse_proxy directives; never touch GM.
    return re.findall(r'(?m)^\s*reverse_proxy\s+([^\s{}]+):8080[ \t]*$', config)


def replace_upstreams(config, old, new):
    if app_upstreams(config) != [old, old]:
        raise RuntimeError('Expected exactly two identical app upstreams; review current Caddyfile')
    return re.sub(r'(?m)^(\s*reverse_proxy\s+)' + re.escape(old) + r':8080[ \t]*$',
                  lambda match: match[1] + new + ':8080', config)


def stage_routes(config, target):
    """Stage only the two app routes on the original edge, via a local tunnel."""
    if not re.fullmatch(r'127\.0\.0\.1:[0-9]{4,5}', target) or not 1024 <= int(target.split(':')[1]) <= 65535:
        raise RuntimeError('Expected a loopback tunnel address')
    old = app_upstreams(config)
    if len(old) != 2 or not re.fullmatch(r'aivoza-[0-9a-f]{12}', old[0]):
        raise RuntimeError('Unexpected source app routes')
    if old[0] != old[1]:
        raise RuntimeError('Mixed app upstreams')
    return re.sub(r'(?m)^([ \t]*reverse_proxy[ \t]+)' + re.escape(old[0]) + r':8080(?=[ \t]*$)',
                  lambda match: match[1] + target, config)


def dependency_state(layout):
    services = ['caddy', 'postgres', 'redis', 'mihomo', 'gm']
    names = [f'{layout.prefix}-{service}' for service in services]
    return {name: inspect(name)['State']['StartedAt'] for name in names}


def wait_healthy(port, seconds=120):
    for _ in range(seconds):
        try:
            if healthy(port):
                return
        except (OSError, ValueError):
            pass
        time.sleep(1)
    raise RuntimeError('Candidate did not become healthy; active app is unchanged')


def prepare(args):
    if not re.fullmatch(r'ghcr\.io/aboutnb/aivoza-sub2api@sha256:[0-9a-f]{64}', args.image or ''):
        raise RuntimeError('Require ghcr.io/aboutnb/aivoza-sub2api@sha256:<digest>')
    if args.state.exists():
        raise RuntimeError('State file already exists; inspect it rather than overwriting rollback data')
    layout = args.layout
    if layout.prefix == 'flowai' and not (layout.directory / '.env').exists():
        raise RuntimeError('Legacy deployment requires its production .env')
    old = inspect(layout.app)
    if old['State'].get('Health', {}).get('Status') != 'healthy':
        raise RuntimeError(f'Current {layout.app} must be healthy')
    networks = old['NetworkSettings']['Networks']
    if list(networks) != [layout.network]:
        raise RuntimeError('Unexpected app networks; manual review required')
    env = wallet_environment(layout, old)
    caddy = layout.caddy
    before = caddy.read_text()
    upstreams = app_upstreams(before)
    if len(upstreams) != 2 or len(set(upstreams)) != 1:
        raise RuntimeError('Unexpected Caddy app upstreams')
    if layout.prefix == 'aivoza' and (not re.fullmatch(r'aivoza-[a-f0-9]{12}', upstreams[0]) or
                                      upstreams[0] not in (networks[layout.network].get('Aliases') or [])):
        raise RuntimeError('Expected a versioned Caddy alias on the active app')
    run('docker', 'pull', args.image, capture=False)
    image = inspect(args.image)
    revision = image['Config'].get('Labels', {}).get('org.opencontainers.image.revision', '')
    if not re.fullmatch(r'[a-f0-9]{40}', revision):
        raise RuntimeError('Image must contain a full source revision label')
    suffix = revision[:12]
    name = f'{layout.app}-next-{suffix}'
    alias = f'aivoza-{suffix}'
    if alias == upstreams[0]:
        raise RuntimeError('Candidate alias is already serving traffic')
    after = replace_upstreams(before, upstreams[0], alias)
    prepare_wallet_dir(layout)
    env['AIVOZA_ROLLING_DEPLOY'] = 'true'
    env['SERVER_PORT'] = '8080'
    args.state.parent.mkdir(parents=True, exist_ok=True)
    state = {'old_id': old['Id'], 'old_image': old['Config']['Image'], 'new_image': args.image,
             'revision': revision, 'candidate': name, 'alias': alias, 'port': args.port,
             'caddy_path': str(caddy), 'before': before, 'after': after,
             'profile': layout.prefix, 'dependencies': dependency_state(layout), 'phase': 'preparing',
             'env_existed': (layout.directory / '.env').exists(),
             'env_before': ((layout.directory / '.env').read_text()
                            if (layout.directory / '.env').exists() else '')}
    private_write(args.state, json.dumps(state, indent=2))
    command = ['docker', 'create', '--name', name, '--restart', 'unless-stopped',
               '--network', layout.network, '--network-alias', alias,
               '--publish', f'127.0.0.1:{args.port}:8080']
    for mount in old['Mounts']:
        if Path(mount['Destination']) == WALLET_DIR:
            continue
        command += ['--mount', f'type=bind,src={mount["Source"]},dst={mount["Destination"]}' +
                    (',readonly' if not mount['RW'] else '')]
    command += ['--mount', f'type=bind,src={layout.directory}/security,dst={WALLET_DIR},readonly']
    host = old['HostConfig']
    for extra in host.get('ExtraHosts') or []:
        command += ['--add-host', extra]
    for value, flag in [(host.get('Memory'), '--memory'), (host.get('MemorySwap'), '--memory-swap'),
                        (host.get('PidsLimit'), '--pids-limit')]:
        if value:
            command += [flag, str(value)]
    if host.get('NanoCpus'):
        command += ['--cpus', str(host['NanoCpus'] / 1_000_000_000)]
    if host.get('ReadonlyRootfs'):
        command += ['--read-only']
    for option in host.get('SecurityOpt') or []:
        command += ['--security-opt', option]
    for capability in host.get('CapDrop') or []:
        command += ['--cap-drop', capability]
    with tempfile.NamedTemporaryFile(mode='w', prefix='aivoza-env-', delete=True) as stream:
        os.chmod(stream.name, 0o600)
        stream.write('\n'.join(f'{key}={value}' for key, value in env.items()) + '\n')
        stream.flush()
        command += ['--env-file', stream.name, args.image]
        run(*command)
    candidate = inspect(name)
    wallet_environment(layout, candidate, candidate=True)
    run('docker', 'start', name)
    state['new_id'] = candidate['Id']
    private_write(args.state, json.dumps(state, indent=2))
    wait_healthy(args.port)
    state['phase'] = 'ready'
    private_write(args.state, json.dumps(state, indent=2))
    print(json.dumps({'phase': 'ready', 'candidate': name, 'port': args.port, 'revision': revision}))


def load_config(config, path, layout=LEGACY):
    container = layout.prefix + '-caddy'
    # Validate a separate file before changing the bind-mounted inode in place.
    with tempfile.NamedTemporaryFile(mode='w', suffix='.Caddyfile') as stream:
        stream.write(config)
        stream.flush()
        run('docker', 'cp', stream.name, container + ':/tmp/aivoza-candidate.Caddyfile')
    run('docker', 'exec', container, 'caddy', 'validate', '--config',
        '/tmp/aivoza-candidate.Caddyfile', '--adapter', 'caddyfile')
    private_write(path, config)
    run('docker', 'exec', container, 'caddy', 'reload', '--config',
        '/etc/caddy/Caddyfile', '--adapter', 'caddyfile')


def promote(args):
    layout = args.layout
    state = read_state(args)
    if state['phase'] != 'ready':
        raise RuntimeError('Candidate must be ready; never rerun an incomplete promotion blindly')
    if inspect(layout.app)['Id'] != state['old_id']:
        raise RuntimeError('Active app changed since preparation')
    candidate = inspect(state['candidate'])
    if candidate['Id'] != state['new_id']:
        raise RuntimeError('Candidate changed since preparation')
    wallet_environment(layout, candidate, candidate=True)
    if dependency_state(layout) != state['dependencies']:
        raise RuntimeError('Dependencies changed since preparation')
    path = Path(state['caddy_path'])
    if path.read_text() != state['before']:
        raise RuntimeError('Caddyfile changed since preparation')
    wait_healthy(state['port'], 10)
    try:
        load_config(state['after'], path, layout)
    except Exception:
        load_config(state['before'], path, layout)
        raise
    state['phase'] = 'routed'
    private_write(args.state, json.dumps(state, indent=2))
    rollback_name = layout.app + '-rollback-' + state['old_id'][:12]
    run('docker', 'rename', state['old_id'], rollback_name)
    run('docker', 'rename', state['new_id'], layout.app)
    # Persist the new immutable image/port for later administrative operations.
    env_path = layout.directory / '.env'
    env = state['env_before']
    for key, value in [('SUB2API_IMAGE', state['new_image']), ('SERVER_PORT', str(state['port'])),
                       ('AIVOZA_ROLLING_DEPLOY', 'true')]:
        line = f'{key}={value}'
        if re.search(rf'(?m)^{key}=', env):
            env = re.sub(rf'(?m)^{key}=.*$', lambda _: line, env)
        else:
            env += '\n' + line + '\n'
    private_write(env_path, env)
    state.update(phase='promoted', rollback_container=rollback_name)
    private_write(args.state, json.dumps(state, indent=2))
    print(json.dumps({'phase': state['phase'], 'image': state['new_image'],
                      'rollback_container': rollback_name, 'old_container_still_running': True}))


def rollback(args):
    layout = args.layout
    state = read_state(args)
    if state['phase'] not in ('routed', 'promoted'):
        raise RuntimeError('No promoted route to roll back')
    old = inspect(state['old_id'])
    if old['State'].get('Health', {}).get('Status') != 'healthy':
        raise RuntimeError('Rollback container must still be healthy')
    path = Path(state['caddy_path'])
    if path.read_text() != state['after']:
        raise RuntimeError('Caddyfile changed after promotion; manual review required')
    load_config(state['before'], path, layout)
    if inspect(layout.app)['Id'] == state['new_id']:
        run('docker', 'rename', state['new_id'], state['candidate'])
        run('docker', 'rename', state['old_id'], layout.app)
    if state.get('env_existed', True):
        private_write(layout.directory / '.env', state['env_before'])
    else:
        (layout.directory / '.env').unlink(missing_ok=True)
    state['phase'] = 'rolled_back'
    private_write(args.state, json.dumps(state, indent=2))
    print('Rolled back route; both app containers remain running')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['prepare', 'promote', 'rollback', 'stage-routes'])
    parser.add_argument('--image')
    parser.add_argument('--profile', choices=LAYOUTS, default='flowai')
    parser.add_argument('--port', type=int, default=3001)
    parser.add_argument('--state', type=Path)
    parser.add_argument('--source', type=Path)
    parser.add_argument('--tunnel', help='Verified loopback listener inside the source Caddy network namespace')
    args = parser.parse_args()
    if args.action == 'stage-routes':
        if not args.source or not args.tunnel or args.profile != 'flowai':
            parser.error('stage-routes needs --source and --tunnel on the original edge')
        print(stage_routes(args.source.read_text(), args.tunnel), end='')
        return
    if not args.state:
        parser.error('--state is required for deployment actions')
    args.layout = LAYOUTS[args.profile]
    globals()[args.action](args)


if __name__ == '__main__':
    main()
