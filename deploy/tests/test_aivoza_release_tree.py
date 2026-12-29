import hashlib
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

TOOLS = Path(__file__).resolve().parents[2] / "tools"


class ReleaseTreeTests(unittest.TestCase):
    def call(self, *cmd, ok=True):
        result = subprocess.run(cmd, cwd=self.root, text=True, capture_output=True,
                                env=self.env)
        self.assertEqual(result.returncode == 0, ok, result.stderr)
        return result.stdout.strip()

    def git(self, *args):
        return self.call("git", *args)

    def changes(self, *args):
        return self.call("bash", TOOLS / "aivoza_release_tree.sh", *args)

    def ledger(self, action, *args, **kwargs):
        return self.call(sys.executable, TOOLS / "aivoza_ledger.py", action, *args, **kwargs)

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1")
        self.git("init", "-q")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "user.name", "test")
        (self.root / "docs/legal").mkdir(parents=True)
        (self.root / ".github").mkdir()
        self.index = self.root / ".github/aivoza-ledger"
        self.index.write_text("# v1\n")
        self.doc = self.root / "docs/AIVOZA_CHANGELOG.md"
        self.doc.write_text("".join(f"<!-- AIVOZA_{name}_{side} -->\n"
                                    for name in ("LEDGER_MERGE", "LEDGER_NON_MERGE", "MIGRATION_LEDGER")
                                    for side in ("BEGIN", "END")))
        self.git("add", ".")
        self.git("commit", "-qm", "base")

    def test_only_unstaged_non_build_docs_are_local(self):
        self.doc.write_text("private")
        self.assertFalse(self.changes())
        self.git("add", "docs")
        self.assertTrue(self.changes())
        self.git("restore", "--staged", "docs")
        for name in ("docs/legal/test.md", "app/docs/test.md", "main.go"):
            path = self.root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.touch()
            self.assertTrue(self.changes(), name)
            path.unlink()
        self.assertEqual(self.doc.read_text(), "private")

    def test_reverted_docs_still_block_publication(self):
        self.doc.unlink()
        self.git("commit", "-qam", "remove")
        self.git("revert", "--no-edit", "HEAD")
        self.assertFalse(self.changes())
        self.assertTrue(self.changes("HEAD~2"))

    def test_record_only_metadata_and_ignore_local_text(self):
        sha = self.git("rev-parse", "HEAD")
        self.doc.write_text("private")
        self.ledger("record")
        self.assertEqual(self.index.read_text(), f"# v1\nnon-merge {sha}\n")
        self.assertEqual(self.ledger("non-merge"), f"`{sha}`")
        self.ledger("record", ok=False)
        for line in ("private", f"merge {sha}", "non-merge 12345"):
            self.index.write_text(f"# v1\nnon-merge {sha}\n{line}\n")
            self.ledger("non-merge", ok=False)

    def test_sql_digest_is_bound_to_commit(self):
        path = "backend/migrations/001_test.sql"
        sql = self.root / path
        sql.parent.mkdir(parents=True)
        sql.write_text("SELECT 1;")
        self.git("add", path)
        self.git("commit", "-qm", "add migration")
        self.index.write_text(f"# v1\nmigration {path} {hashlib.sha256(sql.read_bytes()).hexdigest()}\n")
        self.assertIn(path, self.ledger("migration"))
        sql.write_text("SELECT 2;")
        self.git("commit", "-qam", "change migration")
        self.ledger("migration", ok=False)

    def new_migration(self):
        sql = Path("backend/migrations/441_test.sql")
        file = self.root / sql
        file.parent.mkdir(parents=True)
        file.write_bytes(b"SELECT 1;\n")
        digest = hashlib.sha256(file.read_bytes()).hexdigest()
        return file, f"migration {sql.as_posix()} {digest}\n"

    def test_pending_migration_is_checked_but_not_published(self):
        sql, entry = self.new_migration()
        self.ledger("migration", ok=False)  # Unregistered, untracked.
        self.index.write_text("# v1\n" + entry)
        self.assertIn(sql.name, self.ledger("migration"))
        self.assertNotIn(sql.name, self.ledger("migration", "--committed"))
        self.ledger("record", ok=False)
        self.assertEqual(self.index.read_text(), "# v1\n" + entry)
        self.git("add", ".")
        self.assertIn(sql.name, self.ledger("migration"))
        self.assertNotIn(sql.name, self.ledger("migration", "--committed"))
        self.assertTrue(self.changes())
        sql.write_text("SELECT 2;")
        self.ledger("migration", ok=False)
        self.git("commit", "-qm", "add migration and digest")
        self.assertIn(sql.name, self.ledger("migration", "--committed"))
        self.ledger("migration", ok=False)  # Local change must not substitute for HEAD.
        self.git("commit", "-qam", "change SQL without updating digest")
        sql.write_text("SELECT 1;\n")
        self.ledger("migration", ok=False)
        self.ledger("migration", "--committed", ok=False)

    def test_invalid_pending_migration_does_not_break_commit_coverage(self):
        sql, entry = self.new_migration()
        sha = self.git("rev-parse", "HEAD")
        self.index.write_text(f"# v1\nnon-merge {sha}\n" + entry)
        sql.unlink()
        self.ledger("migration", ok=False)
        self.assertEqual(self.ledger("non-merge"), f"`{sha}`")
        self.assertNotIn(sha, self.ledger("non-merge", "--committed"))
        original = self.root / "other.sql"
        original.write_bytes(b"SELECT 1;\n")
        sql.symlink_to(original)
        self.ledger("migration", ok=False)
        sql.unlink()
        original.rename(sql)
        self.index.write_text("# v1\n" + entry.replace("migration ", "compatibility "))
        self.ledger("migration", ok=False)

    def test_untracked_copy_cannot_repair_missing_committed_migration(self):
        sql, entry = self.new_migration()
        self.index.write_text("# v1\n" + entry)
        self.git("add", ".github")
        self.git("commit", "-qm", "index without SQL")
        self.ledger("migration", ok=False)
        self.ledger("migration", "--committed", ok=False)
