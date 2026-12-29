import importlib.util
import json
import os
from types import SimpleNamespace
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('bluegreen', Path(__file__).parents[1] / 'deploy-aivoza-bluegreen.py')
bluegreen = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bluegreen)

CONFIG = '''aivoza.com, cf.nodx.net {
  handle /pay/* {
    reverse_proxy gm:8000
  }
  reverse_proxy sub2api:8080
}
us.aivoza.com {
  handle @api {
    reverse_proxy sub2api:8080
  }
}
'''


class BlueGreenTests(unittest.TestCase):
    def setUp(self):
        owner = patch.object(bluegreen, 'WALLET_OWNER', (os.getuid(), os.getgid()))
        owner.start()
        self.addCleanup(owner.stop)

    def test_policy_directory_never_replaces_existing_authorization(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            layout = bluegreen.Layout('aivoza', root, root / 'Caddyfile')
            policy = root / 'security'
            bluegreen.prepare_wallet_dir(layout)
            self.assertEqual(policy.stat().st_mode & 0o777, 0o750)
            self.assertEqual(list(policy.iterdir()), [])
            grants = policy / 'wallet-admins.json'
            grants.write_text('unchanged')
            bluegreen.prepare_wallet_dir(layout)
            self.assertEqual(grants.read_text(), 'unchanged')
            policy.chmod(0o770)
            with self.assertRaisesRegex(RuntimeError, 'security directory'):
                bluegreen.prepare_wallet_dir(layout)
            policy.rename(root / 'other')
            policy.symlink_to(root / 'other', target_is_directory=True)
            with self.assertRaisesRegex(RuntimeError, 'security directory'):
                bluegreen.prepare_wallet_dir(layout)

    def test_rejects_unsafe_mounts_and_legacy_grants(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        layout = bluegreen.AIVOZA._replace(directory=Path(tmp.name))
        alias = layout.directory / 'alias'
        alias.symlink_to(layout.directory / 'security', target_is_directory=True)
        mount = {'Type': 'bind', 'Source': str(layout.directory / 'security'),
                 'Destination': '/run/aivoza/security', 'RW': False}
        container = {'Config': {'Env': []}, 'Mounts': []}
        for mounts in ([dict(mount, RW=True)], [dict(mount, Source='/other')], [mount, mount],
                       [dict(mount, Destination='/run/aivoza/security/wallet-admins.json')],
                       [dict(mount, Destination='/app/data', Source=str(layout.directory), RW=True)],
                       [dict(mount, Destination='/app/data', Source=str(alias), RW=True)],
                       [dict(mount, Destination='/app/data', Source='/other', Type='volume')]):
            with self.subTest(mounts=mounts), self.assertRaisesRegex(RuntimeError, 'mount'):
                bluegreen.wallet_environment(layout, dict(container, Mounts=mounts))
        with self.assertRaisesRegex(RuntimeError, 'Candidate'):
            bluegreen.wallet_environment(layout, container, candidate=True)
        container['Config']['Env'] = ['CRYPTO_ADMIN_USER_IDS=321']
        with self.assertRaisesRegex(RuntimeError, 'Unsafe rollback') as caught:
            bluegreen.wallet_environment(layout, container)
        self.assertNotIn('321', str(caught.exception))
        container['Config']['Env'] = ['CRYPTO_ADMIN_FILE=/app/data/local.json']
        with self.assertRaisesRegex(RuntimeError, 'policy path'):
            bluegreen.wallet_environment(layout, container)

    def test_mounted_policy_rejects_nonempty_legacy_grants(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        layout = bluegreen.LEGACY._replace(directory=Path(tmp.name))
        mount = {'Type': 'bind', 'Source': str(layout.directory / 'security'),
                 'Destination': '/run/aivoza/security', 'RW': False}
        container = {'Config': {'Env': ['CRYPTO_ADMIN_USER_IDS=321', 'TZ=UTC']}, 'Mounts': [mount]}
        with self.assertRaisesRegex(RuntimeError, 'Unsafe rollback'):
            bluegreen.wallet_environment(layout, container)
        container['Config']['Env'][0] = 'CRYPTO_ADMIN_USER_IDS='
        env = bluegreen.wallet_environment(layout, container)
        self.assertEqual(env, {'TZ': 'UTC', 'CRYPTO_ADMIN_FILE': '/run/aivoza/security/wallet-admins.json'})
        with self.assertRaisesRegex(RuntimeError, 'Candidate'):
            bluegreen.wallet_environment(layout, container, candidate=True)

    def test_stage_only_known_routes(self):
        source = CONFIG.replace('sub2api', 'aivoza-0123456789ab') + (
            'pay.example {\n  reverse_proxy gm:8000\n}\n'
            'other.example {\n  reverse_proxy magpie:3430\n}\n')
        staged = bluegreen.stage_routes(source, '127.0.0.1:13000')
        self.assertEqual(staged, source.replace('aivoza-0123456789ab:8080', '127.0.0.1:13000'))
        with self.assertRaisesRegex(RuntimeError, 'loopback'):
            bluegreen.stage_routes(source, '0.0.0.0:13000')
        with self.assertRaisesRegex(RuntimeError, 'Mixed'):
            bluegreen.stage_routes(source.replace('0123456789ab', '1123456789ab', 1), '127.0.0.1:13000')

    def test_legacy_state_and_cross_profile_guard(self):
        with tempfile.TemporaryDirectory() as directory:
            args = SimpleNamespace(layout=bluegreen.LEGACY, state=Path(directory) / 'state')
            args.state.write_text(json.dumps({'caddy_path': str(args.layout.caddy)}))
            self.assertEqual(bluegreen.read_state(args)['caddy_path'], '/root/flowai/deploy/Caddyfile.flowai')
            args.layout = bluegreen.AIVOZA
            with self.assertRaisesRegex(RuntimeError, 'profile'):
                bluegreen.rollback(args)

    def test_aivoza_lifecycle(self):
        self.check_lifecycle(False)

    def test_aivoza_lifecycle_with_existing_policy(self):
        self.check_lifecycle(True)

    def check_lifecycle(self, existing):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            layout = bluegreen.Layout('aivoza', root, root / 'Caddyfile')
            before = CONFIG.replace('sub2api', 'aivoza-123456789abc')
            layout.caddy.write_text(before)
            args = SimpleNamespace(layout=layout, state=root / 'state', port=3001,
                                   image='ghcr.io/aboutnb/aivoza-sub2api@sha256:' + 'a'*64)
            old = {'Id': 'old', 'State': {'Health': {'Status': 'healthy'}},
                   'NetworkSettings': {'Networks': {layout.network: {'Aliases': ['aivoza-123456789abc']}}},
                   'Config': {'Image': 'old', 'Env': ['CRYPTO_ADMIN_USER_IDS=']}, 'Mounts': [], 'HostConfig': {}}
            policy = {'Type': 'bind', 'Source': str(root / 'security'),
                      'Destination': '/run/aivoza/security', 'RW': False}
            grants = root / 'security' / 'wallet-admins.json'
            if existing:
                bluegreen.prepare_wallet_dir(layout)
                grants.write_text('{"enabled":true,"admin_ids":[4]}')
                old['Mounts'] = [policy.copy()]
                old['Config']['Env'] = ['CRYPTO_ADMIN_FILE=' + bluegreen.WALLET_FILE]
            candidate = {'Id': 'new', 'Mounts': [policy], 'Config': {}}
            objects = {'aivoza-app': old, 'old': old, 'aivoza-app-next-aaaaaaaaaaaa': candidate,
                       args.image: {'Config': {'Labels': {'org.opencontainers.image.revision': 'a'*40}}}}
            def execute(*cmd, **kwargs):
                if cmd[:2] == ('docker', 'create'):
                    env = Path(cmd[cmd.index('--env-file') + 1]).read_text().splitlines()
                    self.assertIn('CRYPTO_ADMIN_FILE=/run/aivoza/security/wallet-admins.json', env)
                    self.assertFalse(any(line.startswith('CRYPTO_ADMIN_USER_IDS=') for line in env))
                    candidate['Config']['Env'] = env
            with patch.object(bluegreen, 'inspect', side_effect=lambda name: objects.get(name, {'State': {'StartedAt': 'ok'}})), \
                    patch.object(bluegreen, 'run', side_effect=execute) as run, patch.object(bluegreen, 'wait_healthy'):
                bluegreen.prepare(args)
                self.assertEqual(layout.caddy.read_text(), before)
                self.assertIn('aivoza-network', run.call_args_list[1].args)
                expected = f'type=bind,src={root}/security,dst=/run/aivoza/security,readonly'
                self.assertEqual(run.call_args_list[1].args.count(expected), 1)
                if existing:
                    self.assertEqual(json.loads(grants.read_text())['admin_ids'], [4])
                    grants.write_text('{"enabled":false,"admin_ids":[]}')
                else:
                    self.assertEqual(list((root / 'security').iterdir()), [])
                self.assertIn('aivoza-postgres', bluegreen.read_state(args)['dependencies'])
                self.assertIn('aivoza-gm', bluegreen.read_state(args)['dependencies'])
                with patch.dict(policy, RW=True), self.assertRaisesRegex(RuntimeError, 'read-only'):
                    bluegreen.promote(args)
                self.assertEqual(layout.caddy.read_text(), before)
                bluegreen.promote(args)
                run.assert_any_call('docker', 'rename', 'old', 'aivoza-app-rollback-old')
                self.assertEqual(layout.caddy.read_text().count('aivoza-aaaaaaaaaaaa:8080'), 2)
                objects['aivoza-app'] = {'Id': 'new'}
                bluegreen.rollback(args)
                run.assert_any_call('docker', 'rename', 'old', 'aivoza-app')
                self.assertEqual(layout.caddy.read_text(), before)
                self.assertFalse((root / '.env').exists())
                if existing:
                    self.assertEqual(json.loads(grants.read_text()), {'enabled': False, 'admin_ids': []})
                self.assertNotIn('flowai-', str(run.call_args_list))

    def test_preserves_payment_route_and_newlines(self):
        new = bluegreen.replace_upstreams(CONFIG, 'sub2api', 'aivoza-tested')
        self.assertIn('reverse_proxy gm:8000\n', new)
        self.assertEqual(new.count('reverse_proxy aivoza-tested:8080\n'), 2)
        self.assertEqual(bluegreen.replace_upstreams(new, 'aivoza-tested', 'sub2api'), CONFIG)

    def test_rejects_unexpected_route_before_mutation(self):
        with self.assertRaises(RuntimeError):
            bluegreen.replace_upstreams(CONFIG.replace('gm:8000', 'other:8080'), 'sub2api', 'new')

    def test_rejects_mixed_routes(self):
        with self.assertRaises(RuntimeError):
            bluegreen.replace_upstreams(CONFIG.replace('sub2api:8080', 'changed:8080', 1), 'sub2api', 'new')

    def test_validation_failure_preserves_active_configuration(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / 'Caddyfile'
            path.write_text(CONFIG)
            def execute(*args, **kwargs):
                if 'validate' in args:
                    raise RuntimeError('invalid config')
                return ''
            with patch.object(bluegreen, 'run', side_effect=execute):
                with self.assertRaises(RuntimeError):
                    bluegreen.load_config('invalid', path)
            self.assertEqual(path.read_text(), CONFIG)

    def test_private_state_is_not_world_readable(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / 'state.json'
            bluegreen.private_write(path, '{}')
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)


if __name__ == '__main__':
    unittest.main()
