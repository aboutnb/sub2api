import importlib.util
from datetime import datetime, timezone
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("backup_51", Path(__file__).parents[1] / "backup_51.py")
backup = importlib.util.module_from_spec(spec)
spec.loader.exec_module(backup)
NOW = 1800000000
CONFIG = {"prefix": "daily/", "bucket": "test"}


def iso(seconds):
    return datetime.fromtimestamp(seconds, timezone.utc).isoformat()


def record():
    return dict(id="deadbeef", backup_type="postgres", status="completed", triggered_by="scheduled",
                started_at=iso(NOW-400), finished_at=iso(NOW-50), size_bytes=10,
                s3_key="daily/db_deadbeef.sql.gz")


def point(label, when, prior=None):
    return dict(type="incr" if prior else "full", label=label, prior=prior,
                timestamp=dict(start=when, stop=when+1))


class BackupTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        marker = Path(temp.name) / "verified"
        marker.write_text("full")
        guard = patch.object(backup, "VERIFIED", marker)
        guard.start()
        self.addCleanup(guard.stop)

    def test_recent_single_object(self):
        with patch.object(backup, "output", return_value="10") as head:
            self.assertEqual(backup.s3_check([{**record(), "monthly_archive": {"month": "12"}}],
                                             CONFIG, NOW)["objects"], 1)
            self.assertIn("head-object", head.call_args.args)

    def test_stale_or_mislabeled_records_stop_before_head(self):
        with patch.object(backup, "output") as head:
            for change in (dict(started_at=iso(NOW-100000)), dict(status="failed"),
                           dict(restore_status="running"), dict(triggered_by="manual"),
                           dict(s3_key="other/deadbeef"), dict(expires_at=iso(NOW-1))):
                with self.assertRaises(RuntimeError):
                    backup.s3_check([{**record(), **change}], CONFIG, NOW)
            head.assert_not_called()

    def test_missing_or_truncated_part(self):
        rec = record()
        rec["parts"] = [dict(index=i, s3_key=f"daily/deadbeef/{i}", size_bytes=5) for i in (1, 2)]
        with patch.object(backup, "output", side_effect=["5", "5", "5", "3", "5", OSError()]):
            self.assertEqual(backup.s3_check([rec], CONFIG, NOW)["objects"], 2)
            with self.assertRaises(RuntimeError):
                backup.s3_check([rec], CONFIG, NOW)
            with self.assertRaises(OSError):
                backup.s3_check([rec], CONFIG, NOW)

    def test_no_implicit_full_at_release(self):
        for before in ([], [point("old", NOW-backup.WEEK)], [point("unverified", NOW-5)]):
            with patch.object(backup, "chain", return_value=before), patch.object(backup, "pg") as pg:
                with self.assertRaises(RuntimeError):
                    backup.local_backup("release", NOW, True)
                pg.assert_not_called()

    def test_readiness_never_writes_backups(self):
        for label in ("full", "unverified"):
            with patch.object(backup, "chain", return_value=[point(label, NOW-10)]), \
                    patch.object(backup, "pg") as pg:
                if label == "full":
                    self.assertEqual(backup.local_backup("ready", NOW, True)["verified_full"], label)
                else:
                    with self.assertRaises(RuntimeError):
                        backup.local_backup("ready", NOW, True)
                pg.assert_not_called()

    def test_release_requires_incremental_parent_and_never_expires(self):
        before = [point("full", NOW-30)]
        for parent in ("other", "full"):
            after = before + [point("new", NOW, parent)]
            with patch.object(backup, "chain", side_effect=[before, after]), patch.object(backup, "pg") as pg:
                if parent == "other":
                    with self.assertRaises(RuntimeError):
                        backup.local_backup("release", NOW, True)
                else:
                    self.assertEqual(backup.local_backup("release", NOW, True)["pg_label"], "new")
                self.assertNotIn("expire", [c.args[-1] for c in pg.call_args_list])
                pg.assert_any_call("--type=incr", "--repo1-bundle", "--repo1-block",
                                   "--no-expire-auto", "backup")

    def test_unsupported_block_option_stops_without_retry_or_rotation(self):
        with patch.object(backup, "chain", return_value=[point("old", NOW-backup.WEEK)]), \
                patch.object(backup, "pg", side_effect=subprocess.CalledProcessError(1, "backup")) as pg:
            with self.assertRaises(subprocess.CalledProcessError):
                backup.local_backup("weekly", NOW, True)
            pg.assert_called_once_with("--type=full", "--repo1-bundle", "--repo1-block",
                                       "--no-expire-auto", "backup")
            self.assertEqual(backup.VERIFIED.read_text(), "full")

    def test_failed_verification_never_expires(self):
        before = [point("old", NOW-backup.WEEK)]
        with patch.object(backup, "chain", side_effect=[before, before+[point("new", NOW)]]), \
                patch.object(backup, "pg", side_effect=["", subprocess.CalledProcessError(1, "verify")]) as pg:
            with self.assertRaises(subprocess.CalledProcessError):
                backup.local_backup("weekly", NOW, True)
            self.assertEqual([c.args[-1] for c in pg.call_args_list], ["backup", "verify"])

    def test_full_rotation_only_after_verify_and_explicit_opt_in(self):
        before = [point("old", NOW-backup.WEEK)]
        new = [point("new", NOW)]
        after = before + new
        for rotate in (False, True):
            with patch.object(backup, "chain", side_effect=[before, after, after, new]), \
                    patch.object(backup, "pg") as pg:
                backup.local_backup("weekly", NOW, rotate)
                self.assertEqual([c.args[-1] for c in pg.call_args_list],
                                 ["backup", "verify"] + (["expire"] if rotate else []))
                self.assertIn("--no-expire-auto", pg.call_args_list[0].args)
