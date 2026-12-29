"""Read the frozen Git history plus a public, metadata-only release index."""
import argparse
import hashlib
from pathlib import Path
import re
import subprocess
import sys

INDEX = Path(".github/aivoza-ledger")
SECTIONS = {"non-merge": "LEDGER_NON_MERGE", "merge": "LEDGER_MERGE",
            "migration": "MIGRATION_LEDGER"}


def git(*args):
    return subprocess.check_output(["git", *args])


def pending_migrations():
    """Only new files may be previewed. Never substitute a local edit for HEAD."""
    paths = ("--", "backend/migrations/*.sql")
    others = git("ls-files", "--others", "--exclude-standard", "-z", *paths)
    pending = set(others.decode().split("\0")[:-1])
    changes = git("diff", "--name-status", "--no-renames", "-z", "HEAD", *paths)
    fields = changes.decode().split("\0")[:-1]
    for status, path in zip(fields[::2], fields[1::2]):
        if status != "A":
            raise ValueError("Existing migration changed in working tree: " + path)
        pending.add(path)
    if pending:
        previous = git("show", f"HEAD:{INDEX}").decode()
        for path in re.findall(r"^(?:migration|compatibility) (\S+) ", previous, re.MULTILINE):
            if path in pending:
                raise ValueError("Indexed migration missing from HEAD: " + path)
    return pending


def verify_migration(kind, key, checksum, pending):
    if key in pending:
        path = Path(key)
        if kind != "migration" or path.is_symlink() or not path.is_file():
            raise ValueError("Expected a new regular SQL migration: " + key)
        content = path.read_bytes()
    else:
        content = git("show", "HEAD:" + key)
    if hashlib.sha256(content).hexdigest() != checksum:
        raise ValueError("Migration checksum mismatch: " + key)


def ledger(action, committed=False):
    # Never let an unpublished working-copy entry satisfy CI locally.
    history = git("show", "HEAD:docs/AIVOZA_CHANGELOG.md").decode()
    sections = {}
    for kind, marker in SECTIONS.items():
        start, end = (f"<!-- AIVOZA_{marker}_{side} -->" for side in ("BEGIN", "END"))
        if history.count(start) != 1 or history.count(end) != 1 or history.index(start) >= history.index(end):
            raise ValueError("Missing or ambiguous historical ledger: " + kind)
        sections[kind] = history.split(start)[1].split(end)[0]

    index = git("show", f"HEAD:{INDEX}").decode() if committed else INDEX.read_text()
    header, *lines = index.splitlines()
    if header != "# v1":
        raise ValueError("Invalid release index version")
    # Commit coverage is independent of SQL content. The migration check and
    # record command validate digests; record never accepts pending SQL.
    verify_sql = action in ("migration", "record")
    pending = pending_migrations() if action == "migration" and not committed else set()
    seen = set()
    for number, line in enumerate(lines, 2):
        if re.fullmatch(r"(non-merge|merge) [0-9a-f]{40}", line):
            kind, key = line.split()
            if any(f"`{key[:9]}`" in s or f"`{key}`" in s for s in sections.values()):
                raise ValueError(f"Duplicate release commit at line {number}")
            sections[kind] += f"\n`{key}`"
        elif re.fullmatch(r"(migration|compatibility) backend/migrations/[\w.-]+\.sql [0-9a-f]{64}", line):
            kind, key, checksum = line.split()
            if verify_sql:
                verify_migration(kind, key, checksum, pending)
            notice = "checksum compatibility" if kind == "compatibility" else "added"
            sections["migration"] += f"\n`{key}` {notice}"
        else:
            raise ValueError(f"Invalid release metadata at line {number}")
        if key in seen:
            raise ValueError(f"Duplicate release metadata at line {number}")
        seen.add(key)
    missing = pending - seen
    if missing:
        raise ValueError("New migration missing from index: " + ", ".join(sorted(missing)))
    if pending:
        print(f"[PASS] Verified {len(pending)} pending SQL migration(s) in the working tree (not committed)",
              file=sys.stderr)
    return sections


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=[*SECTIONS, "record"])
    parser.add_argument("--committed", action="store_true", help="read both release index and SQL from HEAD")
    args = parser.parse_args()
    action = args.action
    if args.committed and action == "record":
        parser.error("record needs the writable release index")
    sections = ledger(action, args.committed)
    if action != "record":
        print(sections[action])
        return
    commit, *parents = git("rev-list", "--parents", "-1", "HEAD").decode().split()
    kind = "merge" if len(parents) > 1 else "non-merge"
    if any(f"`{commit[:9]}`" in s or f"`{commit}`" in s for s in sections.values()):
        raise ValueError("HEAD is already recorded")
    if not INDEX.read_bytes().endswith(b"\n"):
        raise ValueError("Missing final newline in release index")
    with INDEX.open("a") as index:
        print(kind, commit, file=index)
    print("Review and commit only .github/aivoza-ledger with [aivoza-governance].")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit(f"Release index: {exc}")
