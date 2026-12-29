import base64
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import call, patch

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location("release_51", ROOT / "tools/release_51.py")
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)
SHA = "a" * 40
DIGEST = "sha256:" + "b" * 64
UPSTREAM_VERSION = "1.2.3"
VERSION = "1.2.3_1"


def workflow(path="backend-ci.yml", name="CI", **options):
    item = dict(head_sha=SHA, head_branch="main", path=".github/workflows/" + path,
                event="push", name=name, id=10, status="completed", conclusion="success",
                html_url="https://github.com/example")
    return {**item, **options}


class ReleaseTests(unittest.TestCase):
    def test_server_script_drift_blocks_release(self):
        with patch.object(release, "run", return_value="{}") as ssh, self.assertRaises(RuntimeError):
            release.server_check()
        ssh.assert_called_once_with(*release.SSH, "check")

    def test_restricted_ssh_requires_exact_action_and_full_sha(self):
        with patch.object(release, "api") as api, patch.object(subprocess, "run") as cmd:
            for value in ("", "run main", "run " + SHA[:12], "run " + SHA + " latest",
                          "run " + SHA + "\n", "shell " + SHA):
                with self.assertRaises(RuntimeError):
                    release.receive(value)
            api.assert_not_called()
            cmd.assert_not_called()

    def test_server_rechecks_main_and_latest_ci_before_start(self):
        with patch.object(release.os, "chdir"), patch.object(release.os, "umask"), \
                patch.object(subprocess, "run") as cmd, patch.object(release, "api") as api:
            api.side_effect = [{"object": {"sha": "other"}}, {"object": {"sha": SHA}},
                               {"workflow_runs": [workflow(conclusion="failure")]}]
            for _ in range(2):
                with self.assertRaises(RuntimeError):
                    release.receive("run " + SHA)
            cmd.assert_not_called()

    def test_wrong_events_refs_and_other_builds_never_count(self):
        runs = [workflow(head_sha="b" * 40), workflow(head_branch="v1.2.3"),
                workflow(event="pull_request"), workflow("other.yml"),
                workflow("preview-image.yml", "Aivoza Image", event="workflow_dispatch")]
        selected = release.jobs(runs, SHA, "main")
        self.assertIsNone(selected["backend-ci.yml"])
        self.assertIsNotNone(selected[release.BUILD])
        self.assertNotIn(release.BUILD, release.jobs(runs, SHA, "v1.2.3"))

    def test_newer_failed_run_stops_immediately(self):
        runs = [workflow(id=11, conclusion="failure"), workflow()]
        with patch.object(release, "api", return_value={"workflow_runs": runs}), \
                self.assertRaisesRegex(RuntimeError, "https://github.com/example"):
            release.wait(SHA, "main")

    def test_build_record_bound_to_attempt_commit_version_and_digest(self):
        record = dict(sha=SHA, upstream_version=UPSTREAM_VERSION, aivoza_version=VERSION, digest=DIGEST)

        def download(*args):
            self.assertIn("aivoza-deploy-2", args)
            (Path(args[-1]) / "deployment.json").write_text(json.dumps(record))

        build = dict(id=11, run_attempt=2)
        with patch.object(release, "gh", download):
            self.assertEqual(release.reference(build, SHA, UPSTREAM_VERSION, VERSION), DIGEST)
            for key, bad in (("upstream_version", "9.8.7"), ("sha", "b" * 40), ("digest", "latest")):
                with patch.dict(record, {key: bad}), self.assertRaises(RuntimeError):
                    release.reference(build, SHA, UPSTREAM_VERSION, VERSION)

    def test_peel_annotated_tag(self):
        ref = "refs/tags/v1.2.3"
        with patch.object(release, "run", return_value=f"abc\t{ref}\n{SHA}\t{ref}^{{}}"):
            self.assertEqual(release.resolve("origin", ref), SHA)

    def test_reviewed_snapshot_is_validated_without_upstream_ancestry(self):
        marker = ("AIVOZA_CODE_ONLY_SNAPSHOT_V1\norigin_base=" + "b" * 40 +
                  "\nupstream_ref=" + SHA + "\nsource_head=" + "c" * 40 + "\n")
        with patch.object(release.Path, "is_file", return_value=True), \
                patch.object(release.Path, "read_text", return_value=marker), \
                patch.object(subprocess, "run") as validator, patch.object(release, "run") as command:
            release.check_reviewed_upstream(SHA, "d" * 40)
        validator.assert_called_once_with(["bash", "tools/check_aivoza_snapshot.sh"], check=True)
        command.assert_not_called()

    def test_non_snapshot_requires_upstream_ancestry(self):
        with patch.object(release.Path, "is_file", return_value=False), patch.object(release, "run") as command:
            release.check_reviewed_upstream(SHA, "d" * 40)
        self.assertEqual(command.call_args_list, [
            call("git", "merge-base", "--is-ancestor", SHA, "d" * 40),
            call("git", "merge-base", "--is-ancestor", "upstream/main", "d" * 40),
        ])

    def test_conflict_cannot_move_tag(self):
        with patch.object(release, "check_main"), patch.object(release, "resolve", return_value="other"), \
                patch.object(subprocess, "run") as cmd, self.assertRaises(RuntimeError):
            release.official(SHA, VERSION, DIGEST, {})
        cmd.assert_not_called()

    def test_pinned_handoff(self):
        with patch.object(subprocess, "check_output", return_value=b"script"):
            command = release.handoff(SHA, UPSTREAM_VERSION, VERSION, DIGEST)
        self.assertIn("/" + SHA + "/deploy/release-51.sh", command)
        self.assertLess(command.index("sha256sum -c"), command.index("bash state/"))
        subprocess.run(["bash", "-n", "-c", command], check=True)


# All commands with side effects outside the fixture are shell doubles.
DOUBLES = r'''
flock() { :; }
sleep() { :; }
stat() { if [[ -d $3 ]]; then echo 0:700; else echo 0:600; fi; }
ss() { [[ $* != *3002* ]] || echo busy; }
nsenter() { if [[ -f busy ]]; then echo connection; fi; }
curl() {
    local url=${!#} slot=old
    if [[ $url == *":${port:-none}/"* || ( $url == https:* && -f live ) ]]; then slot=new; fi
    case "$url" in
        */health) if [[ $1 == *I ]]; then echo "x-sub2api-boot-id: $slot"; else echo '{"status":"ok"}'; fi ;;
        */public) if [[ $slot == new ]]; then echo '{"data":{"version":"1.2.3_1"}}'; else echo '{"data":{"version":"1.2.2"}}'; fi ;;
        */me|*/models) echo 401 ;;
        *) echo 200 ;;
    esac
}
docker() {
    local name=${!#} id=$active image=${old:-}
    if [[ $name == "${stale:-}" || $name == "$retired" ]]; then id=$retired image=$ancient; fi
    if [[ $name == "$next" || ( $name == aivoza-app && -f live ) ]]; then id=$new image=$ref; fi
    case "$1" in
        inspect)
            if [[ $2 != -f ]]; then
                echo '[{"Id":"'"$active"'","Config":{"Env":["JWT_SECRET=test","TOTP_ENCRYPTION_KEY=test"]}},{"Id":"'"$retired"'"}]'
                return
            fi
            case "$3" in
                *version*) echo "1.2.3_1" ;;
                *revision*) if [[ $id == "$active" ]]; then echo "$prevsha"; else echo "$sha"; fi ;;
                *Health*) echo healthy ;;
                *StartedAt*) echo started ;;
                *Running*) echo true ;;
                *Pid*) echo 123 ;;
                *Config.Image*) echo "$image" ;;
                *Id*|*Image*) echo "$id" ;;
                *) return 1 ;;
            esac ;;
        image) if [[ $2 == rm ]]; then echo "image rm $name" >>calls
               elif [[ $4 == *Architecture* ]]; then echo linux/amd64
               elif [[ $4 == *version* ]]; then echo 1.2.3_1
               else echo "$sha"; fi ;;
        ps) if [[ $* == *rollback* ]]; then echo "$retired"; fi ;;
        exec) if [[ $* == *psql* ]]; then echo '435|2'; else echo fixture; fi ;;
        pull|run|diff) : ;;
        stop|rm) echo "$1 $name" >>calls ;;
        *) return 1 ;;
    esac
}
python3() {
    echo "$2" >>calls
    case "$2" in
        prepare)
            jq -n --arg old "$old" --arg ref "$ref" --arg rev "$sha" --arg new "$new" --arg active "$active" \
                --argjson port "$6" '{profile:"aivoza", phase:"ready", revision:$rev, alias:("aivoza-"+$rev[0:12]), port:$port,
                  new_image:$ref, old_image:$old, new_id:$new, old_id:$active,
                  dependencies: (["caddy","postgres","redis","gm","mihomo"] | map({key:("aivoza-"+.),value:"started"})|from_entries)}' >"$s" ;;
        promote)
            jq '.phase="promoted" | .rollback_container=("aivoza-app-rollback-"+.old_id[0:12])' "$s" >tmp
            mv tmp "$s"
            printf 'reverse_proxy aivoza-%s:8080\n' "$short" "$short" >"$cfg"
            printf 'SUB2API_IMAGE=%s\nSERVER_PORT=%s\n' "$ref" "$port" >.env
            touch live ;;
        rollback)
            rm live
            printf 'reverse_proxy aivoza-%s:8080\n' "$previous" "$previous" >"$cfg" ;;
        *) return 1 ;;
    esac
}
'''


class TermiusTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.directory = self.root / "aivoza-deploy"
        self.script = (ROOT / release.SERVER).read_text().replace("/root/", str(self.root) + "/")
        self.script = self.script.replace("$EUID == 0", "1 == 1")
        verifier = self.root / "aivoza-backup-51"
        verifier.write_text("""#!/bin/sh
test "$1" = release || exit 1
jq -n '{s3_id:"daily",objects:1,bytes:12345,pg_type:"incr",pg_label:"inc",pg_stop:(now|floor)}'
""")
        verifier.chmod(0o700)
        self.script = self.script.replace("/usr/local/sbin/aivoza-backup-51", str(verifier))
        self.state = self.directory / "state" / f"aivoza-{SHA[:12]}.json"
        self.calls = self.directory / "calls"
        self.retired = "c" * 64
        previous = "d" * 40
        ancient = release.IMAGE + "@sha256:" + "e" * 64
        initial = dict(profile="aivoza", phase="promoted", revision=previous, port=3003,
                       old_image=ancient, new_image=release.IMAGE + "@sha256:" + "f" * 64,
                       new_id="1" * 64, old_id=self.retired,
                       rollback_container="aivoza-app-rollback-" + self.retired[:12])
        self.setup = (f"active={initial['new_id']} new={'2'*64} retired={self.retired} "
                      f"ancient={ancient} prevsha={previous}\n")
        for name in ["aivoza-deploy/state", "aivoza-backups", "aivoza-deploy/caddy/etc",
                     "aivoza-data/app/mihomo", "aivoza-data/redis/appendonlydir"]:
            (self.root / name).mkdir(parents=True)
        for name in [".env", "app.env"]:
            (self.directory / name).touch()
        for name in ["dump.rdb", "appendonlydir/appendonly.aof.manifest"]:
            (self.root / "aivoza-data/redis" / name).touch()
        (self.directory / "bluegreen-wallet-v1.py").write_bytes(
            (ROOT / "deploy/deploy-aivoza-bluegreen.py").read_bytes())
        (self.directory / "caddy/etc/Caddyfile").write_text(f"reverse_proxy aivoza-{previous[:12]}:8080\n" * 2)
        (self.state.parent / f"aivoza-{previous[:12]}.json").write_text(json.dumps(initial))

    def invoke(self, action="run", answer=SHA[:12], success=True):
        result = subprocess.run(["bash", "-c", DOUBLES + self.setup + self.script,
                                 f"state/release-{SHA[:12]}.sh", action, SHA, DIGEST, UPSTREAM_VERSION, VERSION],
                                input=answer + "\n", cwd=self.directory, text=True, capture_output=True)
        self.assertEqual(result.returncode == 0, success, result.stdout + result.stderr)
        return result.stdout

    def test_receiver_handoff_to_bluegreen(self):
        installed = {key: str(ROOT / key) for key in release.INSTALLED}
        sources = {path: Path(local).read_bytes() for path, local in installed.items()}
        sources["backend/cmd/server/VERSION"] = UPSTREAM_VERSION.encode()
        sources["backend/cmd/server/AIVOZA_VERSION"] = VERSION.encode()
        runs = [workflow(), workflow("security-scan.yml", "Security Scan", id=11),
                workflow(release.BUILD, "Aivoza Image", id=12, run_attempt=2, event="workflow_run")]

        def api(path):
            if path == "git/ref/heads/main":
                return {"object": {"sha": SHA}}
            if path == f"actions/runs?head_sha={SHA}&per_page=100":
                return {"workflow_runs": runs}
            self.assertTrue(path.startswith("contents/") and path.endswith("?ref=" + SHA))
            content = sources[path[len("contents/"):].split("?")[0]]
            return {"content": base64.b64encode(content).decode()}

        def download(*args):
            self.assertEqual(args[:-1], ("run", "download", "12", "--name", "aivoza-deploy-2", "--dir"))
            record = dict(sha=SHA, upstream_version=UPSTREAM_VERSION, aivoza_version=VERSION, digest=DIGEST)
            (Path(args[-1]) / "deployment.json").write_text(json.dumps(record))

        run = subprocess.run
        script = f"state/release-{SHA[:12]}.sh"

        def sandbox(argv, check):
            self.assertEqual(argv, ["bash", script, "run", SHA, DIGEST, UPSTREAM_VERSION, VERSION])
            self.assertEqual(Path(script).read_bytes(), sources[release.SERVER])
            result = run(["bash", "-c", DOUBLES + self.setup + self.script, *argv[1:]],
                         input=SHA[:12] + "\n", text=True, capture_output=True, check=check)
            self.assertIn("LIVE_OK", result.stdout)

        self.addCleanup(os.chdir, Path.cwd())
        os.chdir(self.directory)
        with patch.object(release, "INSTALLED", installed), patch.object(release, "api", api), \
                patch.object(release, "gh", download), patch.object(os, "chdir"), \
                patch.object(os, "umask"), patch.object(subprocess, "run", sandbox):
            with patch.dict(sources, {"deploy/backup_51.py": b"changed"}), self.assertRaises(RuntimeError):
                release.receive("run " + SHA)
            self.assertFalse(Path(script).exists())
            release.receive("run " + SHA)
            self.assertEqual(self.calls.read_text(), "prepare\npromote\n")

    def test_interrupt_resume_verify_and_cleanup(self):
        self.invoke(answer="cancel", success=False)
        self.assertEqual(self.calls.read_text(), "prepare\n")
        self.assertIn("LIVE_OK", self.invoke())
        self.assertIn("LIVE_OK", self.invoke())
        (self.directory / "busy").touch()
        self.invoke("cleanup", success=False)
        self.assertEqual(self.calls.read_text(), "prepare\npromote\n")
        (self.directory / "busy").unlink()
        self.assertIn("CLEANUP_OK", self.invoke("cleanup"))
        self.assertIn(f"stop {self.retired}\nrm {self.retired}", self.calls.read_text())

    def test_rollback(self):
        self.invoke()
        self.assertIn("ROLLBACK_OK", self.invoke("rollback"))

    def test_corrupt_backup_blocks_promotion(self):
        self.invoke(answer="cancel", success=False)
        next(self.root.glob("aivoza-backups/*/database.json")).write_text("bad")
        self.invoke(success=False)
        self.assertEqual(self.calls.read_text(), "prepare\n")

    def test_config_changed_after_prepare(self):
        self.invoke(answer="cancel", success=False)
        (self.directory / "app.env").write_text("updated")
        self.invoke(success=False)
        self.assertEqual(self.calls.read_text(), "prepare\n")

    def test_incomplete_promotion_requires_review(self):
        self.state.write_text('{"phase":"routed"}')
        self.invoke(success=False)
        self.assertFalse(self.calls.exists())

    def test_missing_checkpoint_blocks_prepare(self):
        (self.root / "aivoza-backup-51").unlink()
        self.invoke(success=False)
        self.assertFalse(self.calls.exists())

    def test_outdated_bluegreen_blocks_prepare(self):
        (self.directory / "bluegreen-wallet-v1.py").write_text("wrong release script")
        self.invoke(success=False)
        self.assertFalse(self.calls.exists())
