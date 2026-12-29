#!/usr/bin/env python3
"""Preview, review upstream, or release a checked main commit to server 51."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time

REPO = "aboutnb/sub2api"
UPSTREAM = "https://github.com/Wei-Shaw/sub2api.git"
IMAGE = "ghcr.io/aboutnb/aivoza-sub2api"
SERVER = "deploy/release-51.sh"
CHECKS = {"backend-ci.yml": "CI", "security-scan.yml": "Security Scan"}
BUILD = "preview-image.yml"
SSH = ["ssh", "-T", "-oBatchMode=yes", "-oStrictHostKeyChecking=yes",
       "-oClearAllForwardings=yes", "-oForwardAgent=no", "aivoza-51-release"]
OPERATIONS = ("status", "verify", "rollback", "cleanup")
INSTALLED = {SERVER: "/usr/local/lib/aivoza/release-51.sh",
             "deploy/backup_51.py": "/usr/local/sbin/aivoza-backup-51",
             "tools/release_51.py": "/usr/local/lib/aivoza/release_51.py"}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def gh(*args):
    return run("gh", *args, "--repo", "github.com/" + REPO)


def api(path):
    endpoint = f"repos/{REPO}" + ("/" + path if path else "")
    return json.loads(run("gh", "api", "--hostname", "github.com", endpoint))


def resolve(remote, ref):
    refs = {}
    for line in run("git", "ls-remote", remote, ref, ref + "^{}").splitlines():
        sha, name = line.split()
        refs[name] = sha
    return refs.get(ref + "^{}", refs.get(ref))


def check_main(sha):
    require(resolve("origin", "refs/heads/main") == sha, "origin/main 已变化，停止交接")


def check_reviewed_upstream(baseline, sha):
    marker = Path(".github/aivoza-snapshot")
    if marker.is_file():
        fields = marker.read_text().splitlines()
        require(len(fields) == 4 and fields[0] == "AIVOZA_CODE_ONLY_SNAPSHOT_V1"
                and fields[2] == "upstream_ref=" + baseline,
                "代码快照未绑定当前已审上游基线")
        subprocess.run(["bash", "tools/check_aivoza_snapshot.sh"], check=True)
        return
    run("git", "merge-base", "--is-ancestor", baseline, sha)
    run("git", "merge-base", "--is-ancestor", "upstream/main", sha)


def jobs(runs, sha, branch):
    required = dict(CHECKS)
    if branch == "main":
        required[BUILD] = "Aivoza Image"
    result = {}
    for path, name in required.items():
        events = ("workflow_run", "workflow_dispatch") if path == BUILD else ("push",)
        eligible = [r for r in runs if r["head_sha"] == sha and r["head_branch"] == branch
                    and r["event"] in events and r["path"] == ".github/workflows/" + path
                    and r["name"] == name]
        result[path] = max(eligible, key=lambda r: r["id"], default=None)
    return result


def wait(sha, branch):
    deadline = time.monotonic() + 5400
    last = None
    while time.monotonic() < deadline:
        selected = jobs(api(f"actions/runs?head_sha={sha}&per_page=100")["workflow_runs"], sha, branch)
        status = " | ".join(f"{r['name']} #{r['id']} {r['conclusion'] or r['status']}"
                            if r else path + " waiting" for path, r in selected.items())
        if last != status:
            print(branch, status, flush=True)
            last = status
        for r in selected.values():
            if r and r["status"] == "completed":
                require(r["conclusion"] == "success", f"检查未通过，请先诊断：{r['html_url']}")
        if all(r and r["status"] == "completed" and r["conclusion"] == "success"
               for r in selected.values()):
            return selected
        time.sleep(20)
    raise RuntimeError("等待超时，核对 Actions 后重跑同一命令即可")


def reference(build, sha, upstream_version, aivoza_version):
    with tempfile.TemporaryDirectory() as tmp:
        gh("run", "download", str(build["id"]), "--name",
           f"aivoza-deploy-{build['run_attempt']}", "--dir", tmp)
        record = json.loads((Path(tmp) / "deployment.json").read_text())
    require(record["sha"] == sha and record["upstream_version"] == upstream_version
            and record["aivoza_version"] == aivoza_version, "构建来源或发布版本不匹配")
    require(re.fullmatch(r"sha256:[0-9a-f]{64}", record["digest"]), "镜像摘要格式错误")
    return record["digest"]


def server_check():
    result = json.loads(run(*SSH, "check"))
    expected = {name: hashlib.sha256(Path(name).read_bytes()).hexdigest() for name in INSTALLED}
    require(result == expected, "51 预装脚本版本不同，请先复核并安装")
    print("51 SSH、GitHub 读取、备份基线及脚本版本检查通过", flush=True)


def receive(command):
    """Forced SSH command: never execute client-supplied code or accept a client image."""
    if command == "check":
        api("git/ref/heads/main")["object"]["sha"]
        api("actions/runs?per_page=1")["workflow_runs"]
        run(INSTALLED["deploy/backup_51.py"], "ready")
        print(json.dumps({name: hashlib.sha256(Path(path).read_bytes()).hexdigest()
                          for name, path in INSTALLED.items()}))
        return
    match = re.fullmatch(r"(run|status|verify|rollback|cleanup) ([0-9a-f]{40})", command)
    require(match, "Expected a release operation and full commit SHA")
    operation, sha = match.groups()
    os.umask(0o077)
    os.chdir("/root/aivoza-deploy")
    script = Path(f"state/release-{sha[:12]}.sh")
    args = []
    if operation == "run":
        def check_remote():
            require(api("git/ref/heads/main")["object"]["sha"] == sha, "main 已变化")

        check_remote()
        runs = api(f"actions/runs?head_sha={sha}&per_page=100")["workflow_runs"]
        selected = jobs(runs, sha, "main")
        require(all(r and r["status"] == "completed" and r["conclusion"] == "success"
                    for r in selected.values()), "同 SHA 发布检查未通过")
        def source(path):
            return base64.b64decode(api(f"contents/{path}?ref={sha}")["content"])

        upstream = source("backend/cmd/server/VERSION").decode().strip()
        version = source("backend/cmd/server/AIVOZA_VERSION").decode().strip()
        digest = reference(selected[BUILD], sha, upstream, version)
        args = [sha, digest, upstream, version]
        trusted = {name: Path(path).read_bytes() for name, path in INSTALLED.items()}
        for name, content in trusted.items():
            require(content == source(name), f"服务器需先人工审核并更新 {name}")
        installed = trusted[SERVER]
        check_remote()
        if not script.exists():
            with script.open("xb") as stream:
                stream.write(installed)
        require(script.read_bytes() == installed, "已有脚本与目标提交不符")
    else:
        state = json.loads(Path(f"state/aivoza-{sha[:12]}.json").read_text())
        require(state["revision"] == sha, "服务器发布状态不匹配")
    subprocess.run(["bash", str(script), operation, *args], check=True)


def handoff(sha, upstream_version, aivoza_version, digest):
    content = subprocess.check_output(["git", "show", f"{sha}:{SERVER}"])
    checksum = hashlib.sha256(content).hexdigest()
    url = f"https://raw.githubusercontent.com/{REPO}/{sha}/{SERVER}"
    # Use a private temporary file. Never pipe a remote response into a shell.
    return (f'(set -eu; umask 077; cd /root/aivoza-deploy; '
            f'f=$(mktemp state/installer.XXXXXXXX); curl -fsS --max-time 60 {url} -o "$f"; '
            f'echo "{checksum}  $f" | sha256sum -c -; '
            f'mv "$f" state/release-{sha[:12]}.sh; '
            f'bash state/release-{sha[:12]}.sh run {sha} {digest} '
            f'{upstream_version} {aivoza_version})')


def upstream_plan():
    require(run("git", "branch", "--show-current") == "main", "上游审阅请在 main 工作区进行")
    fetch_sources()
    head = run("git", "rev-parse", "HEAD")
    upstream = run("git", "rev-parse", "upstream/main")
    baseline = Path(".github/aivoza-upstream-ref").read_text().strip()
    print(f"main: {head}\norigin/main: {run('git', 'rev-parse', 'origin/main')}")
    print(f"upstream/main: {upstream}\nreviewed baseline: {baseline}")
    incoming = int(run("git", "rev-list", "--count", f"{head}..upstream/main"))
    print(f"Unmerged upstream commits: {incoming}")
    if incoming:
        print("\nIncoming commits:")
        subprocess.run(["git", "log", "--format=%h %s", f"{head}..upstream/main"], check=True)
        print("\nAffected paths:")
        subprocess.run(["git", "diff", "--stat", f"{head}...upstream/main"], check=True)
        print("\nMigrations:")
        subprocess.run(["git", "diff", "--name-status", f"{head}...upstream/main",
                        "--", "backend/migrations"], check=True)
    else:
        print("No new upstream commits. The merge gate will enforce this again before publishing.")
    print("\nReview with: make review-aivoza-upstream")
    print(f"Only after reviewing the report, acknowledge: AIVOZA_UPSTREAM_REVIEW_ACK={upstream} make review-aivoza-upstream")


def fetch_sources():
    require(run("git", "remote", "get-url", "--all", "upstream") in
            (UPSTREAM, "git@github.com:Wei-Shaw/sub2api.git"), "upstream 不匹配")
    for remote in ("origin", "upstream"):
        subprocess.run(["git", "fetch", "--no-tags", remote,
                        f"refs/heads/main:refs/remotes/{remote}/main"], check=True)


def official(sha, version, digest, build):
    tag = "v" + version
    ref = "refs/tags/" + tag
    check_main(sha)
    if not resolve("origin", ref):
        subprocess.run(["git", "push", "--no-follow-tags", "origin", f"{sha}:{ref}"], check=True)
    require(resolve("origin", ref) == sha, "远端标签不匹配，禁止移动标签")
    wait(sha, tag)
    check_main(sha)
    require(resolve("origin", ref) == sha, "等待期间标签已变化")
    latest = api("releases/latest")
    if latest["tag_name"] != tag:
        current = latest["tag_name"]
        require(re.fullmatch(r"v\d+\.\d+\.\d+", current)
                and tuple(map(int, current[1:].split("."))) < tuple(map(int, version.split("."))),
                "不能覆盖或降级现有 Latest")
        notes = f"Commit: {sha}\n\nImage: {IMAGE}@{digest}\n\nBuild: {build['html_url']}"
        print(gh("release", "create", tag, "--verify-tag", "--latest", "--title",
                 f"Aivoza {tag}", "--generate-notes", "--notes", notes))
    require(api("releases/latest")["tag_name"] == tag, "Latest 尚未确认")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--publish", action="store_true")
    mode.add_argument("--server-check", action="store_true")
    mode.add_argument("--receive", action="store_true", help=argparse.SUPPRESS)
    mode.add_argument("--operate", choices=OPERATIONS)
    parser.add_argument("--sha")
    parser.add_argument("--termius", action="store_true")
    parser.add_argument("--official", action="store_true")
    mode.add_argument("--upstream-plan", action="store_true")
    args = parser.parse_args()
    if args.server_check:
        server_check()
        return
    if args.receive:
        receive(os.environ.get("SSH_ORIGINAL_COMMAND", ""))
        return
    if args.operate:
        require(re.fullmatch("[0-9a-f]{40}", args.sha or ""), "请指定完整 SHA")
        subprocess.run([*SSH, args.operate, args.sha], check=True)
        return
    if args.upstream_plan:
        upstream_plan()
        return
    sha = run("git", "rev-parse", "HEAD")
    upstream_version = Path("backend/cmd/server/VERSION").read_text().strip()
    aivoza_version = Path("backend/cmd/server/AIVOZA_VERSION").read_text().strip()
    baseline = Path(".github/aivoza-upstream-ref").read_text().strip()
    require(re.fullmatch(r"\d+\.\d+\.\d+", upstream_version)
            and re.fullmatch(re.escape(upstream_version) + r"(?:_[1-9]\d*)?", aivoza_version)
            and re.fullmatch("[0-9a-f]{40}", baseline),
            "VERSION 或上游基线格式错误")
    branch = run("git", "branch", "--show-current")
    dirty = bool(run("bash", "tools/aivoza_release_tree.sh"))
    print(f"{branch} {sha} / upstream {upstream_version} ({baseline}) / Aivoza {aivoza_version} / "
          f"{'有未提交修改' if dirty else '发布代码干净（本地文档除外）'}", flush=True)
    if not args.publish:
        print("仅预览。日常发布 make release-51；新正式版 make release-51-official。")
        return
    require(branch == "main" and not dirty, "只能发布已提交且干净的 main")
    for key in ((), ("--push",)):
        require(run("git", "remote", "get-url", *key, "--all", "origin") in
                (f"git@github.com:{REPO}.git", f"https://github.com/{REPO}.git"), "origin 不匹配")
    require(api("")["permissions"]["push"], "请先通过 gh auth login 登录有推送权限的 GitHub 账户")
    fetch_sources()
    run("git", "merge-base", "--is-ancestor", "origin/main", sha)
    require(not run("bash", "tools/aivoza_release_tree.sh", "origin/main"),
            "待推送历史包含 docs/ 修改或工作区已变化")
    check_reviewed_upstream(baseline, sha)
    upstream_head = run("git", "rev-parse", "upstream/main")
    require(upstream_head == baseline,
            f"上游已有未合并提交 {upstream_head[:12]}；先运行 make upstream-plan 并完成人工审阅")
    require(run("git", "show", baseline + ":backend/cmd/server/VERSION") == upstream_version,
            "VERSION 与已审上游不一致")
    if args.official:
        require(aivoza_version == upstream_version, "本地修订版不能创建上游正式标签")
        ref = "refs/tags/v" + upstream_version
        require(resolve(UPSTREAM, ref) == baseline, "版本必须对应已审上游正式标签")
        if run("git", "tag", "--list", "v" + upstream_version):
            require(run("git", "rev-parse", ref + "^{commit}") == sha, "本地同名标签指向其他提交")
        require(resolve("origin", ref) in (None, sha), "正式标签已指向其他提交，日常修复请用 make release-51")
    if not args.termius:
        server_check()
    subprocess.run(["make", "release-preflight"], check=True)
    require(run("git", "rev-parse", "HEAD") == sha and run("git", "branch", "--show-current") == "main"
            and not run("bash", "tools/aivoza_release_tree.sh"), "检查期间 main 工作区已变化")
    subprocess.run(["git", "push", "--no-follow-tags", "origin", sha + ":refs/heads/main"], check=True)
    check_main(sha)
    build = wait(sha, "main")[BUILD]
    digest = reference(build, sha, upstream_version, aivoza_version)
    if args.official:
        official(sha, upstream_version, digest, build)
    check_main(sha)
    print(f"{IMAGE}@{digest}\nAivoza version: {aivoza_version}", flush=True)
    if args.termius:
        print(handoff(sha, upstream_version, aivoza_version, digest))
    else:
        subprocess.run([*SSH, "run", sha], check=True)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, RuntimeError, subprocess.CalledProcessError) as error:
        sys.exit(f"STOP: {error}")
