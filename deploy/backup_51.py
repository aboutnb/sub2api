#!/usr/bin/env python3
"""51 only. Check the application's daily S3 backup and manage a separate local PG chain."""
import argparse
from datetime import datetime
import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time

WEEK = 7 * 86400
PG = ["docker", "exec", "aivoza-postgres"]
STANZA = "aivoza51"
CONFIG = Path("/etc/aivoza/backup-51.json")
VERIFIED = Path("/root/aivoza-deploy/state/verified-pg-full")


def check(condition, message):
    if not condition:
        raise RuntimeError(message)


def output(*args):
    return subprocess.check_output(args, text=True, stdin=subprocess.DEVNULL).strip()


def timestamp(value):
    dt = datetime.fromisoformat(value.replace("Z", "+00:00"))
    check(dt.tzinfo is not None, "Missing backup timezone")
    return dt.timestamp()


def s3_check(records, config, now):
    check(not any(r.get("restore_status") == "running" for r in records), "Restore in progress")
    # The application can mark an ordinary daily dump for monthly retention.
    daily = [r for r in records if r.get("backup_type") == "postgres"
             and r.get("triggered_by") == "scheduled" and r.get("status") == "completed"]
    check(daily, "No scheduled S3 backup")
    rec = max(daily, key=lambda r: timestamp(r["finished_at"]))
    check(now - 26 * 3600 <= timestamp(rec["started_at"]) <= timestamp(rec["finished_at"]) <= now,
          "Stale or invalid S3 backup")
    check(not rec.get("expires_at") or timestamp(rec["expires_at"]) > now, "Expired S3 backup")
    check(re.fullmatch("[a-f0-9]{8}", rec["id"]), "Invalid S3 backup ID")
    parts = rec.get("parts") or [dict(index=1, s3_key=rec["s3_key"], size_bytes=rec["size_bytes"])]
    check(len({p["s3_key"] for p in parts}) == len(parts)
          and sum(p["size_bytes"] for p in parts) == rec["size_bytes"], "Invalid S3 parts")
    for i, part in enumerate(parts, 1):
        key = part["s3_key"]
        check(part["index"] == i and part["size_bytes"] > 0 and key.startswith(config["prefix"])
              and rec["id"] in key and ".." not in key.split("/"), "Unexpected S3 object")
        size = output("aws", "--profile", "aivoza-backup-read", "--no-cli-pager", "s3api",
                      "head-object", "--bucket", config["bucket"], "--key", key,
                      "--query", "ContentLength", "--output", "text")
        check(int(size) == part["size_bytes"], "S3 object size mismatch")
    return {"s3_id": rec["id"], "finished": rec["finished_at"], "bytes": rec["size_bytes"],
            "objects": len(parts)}


def pg(*args):
    return output("docker", "exec", "-u", "postgres", "aivoza-postgres", "pgbackrest",
                  "--stanza=" + STANZA, "--repo=1", *args)


def chain():
    info, = json.loads(pg("--output=json", "info"))
    backups = info["backup"]
    check(info["name"] == STANZA and len(info["repo"]) == 1
          and (info["status"]["code"] == 0 or (not backups and info["status"]["code"] == 2)),
          "Local repository unavailable")
    check(all(not b.get("error") for b in backups), "Local backup contains errors")
    return sorted(backups, key=lambda b: b["timestamp"]["stop"])


def local_backup(mode, now, rotate):
    before = chain()
    full = [b for b in before if b["type"] == "full"]
    due = not full or now - full[-1]["timestamp"]["start"] >= WEEK
    if full:
        check(full[-1]["timestamp"]["stop"] <= now, "Invalid full backup timestamp")
    if not due and (not VERIFIED.exists() or VERIFIED.read_text() != full[-1]["label"]):
        check(mode == "weekly", "Unverified full backup; rerun weekly verification")
        pg("--set=" + full[-1]["label"], "verify")
        VERIFIED.write_text(full[-1]["label"])
    if mode == "ready":
        check(not due, "Weekly full backup required first")
        return {"verified_full": full[-1]["label"]}
    if mode == "weekly" and not due:
        return {"weekly": "not due"}
    check(mode != "release" or not due, "Weekly full backup required first")
    kind = "full" if mode == "weekly" else "incr"
    # A weekly full seeds block maps. Never force a new full for a legacy chain.
    pg("--type=" + kind, "--repo1-bundle", "--repo1-block", "--no-expire-auto", "backup")
    after = chain()
    latest = after[-1]
    label = latest["label"]
    check(latest["type"] == kind and label not in {b["label"] for b in before}
          and latest["timestamp"]["start"] >= int(now) - 5
          and latest["timestamp"]["stop"] >= latest["timestamp"]["start"],
          "Missing or unexpected local backup")
    if kind == "incr":
        check(latest["prior"] == before[-1]["label"], "Unexpected incremental parent")
    pg("--set=" + label, "verify")
    if kind == "full":
        VERIFIED.write_text(label)
    if kind == "full" and full and rotate:
        check(chain() == after, "Repository changed during verification")
        pg("--repo1-retention-full-type=count", "--repo1-retention-full=1", "expire")
        check([b["label"] for b in chain()] == [label], "Unexpected retention result")
    return {"pg_label": label, "pg_type": kind, "pg_stop": latest["timestamp"]["stop"]}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=["check", "ready", "weekly", "release"])
    mode = parser.parse_args().mode
    os.umask(0o077)
    with open("/run/lock/aivoza-51-backup.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        config = json.loads(CONFIG.read_text())
        records = json.loads(output(*PG, "psql", "-X", "-v", "ON_ERROR_STOP=1", "-U", "sub2api",
                                    "-d", "sub2api", "-Atc", "SELECT value FROM settings WHERE key='backup_records'"))
        evidence = s3_check(records, config, time.time())
        if mode != "check":
            evidence.update(local_backup(mode, time.time(), config.get("rotate_dedicated_repo") is True))
        print(json.dumps(evidence))


if __name__ == "__main__":
    try:
        main()
    except subprocess.CalledProcessError as exc:
        sys.exit(f"STOP: {exc.cmd[0]} failed ({exc.returncode})")
    except (OSError, RuntimeError, ValueError, KeyError, TypeError, IndexError) as exc:
        sys.exit(f"STOP: {exc}")
