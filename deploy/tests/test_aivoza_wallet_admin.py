import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor


class WalletAdminTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name)
        self.cli = self.base / "aivoza"
        shutil.copy(Path(__file__).parents[1] / "aivoza", self.cli)
        self.policy = self.base / "security" / "wallet-admins.json"

    def run_cli(self, *args, fail=False):
        result = subprocess.run([sys.executable, "-I", self.cli, "wallet-admin", *args], text=True,
                                capture_output=True, timeout=15)
        self.assertEqual(result.returncode != 0, fail, result.stderr)
        return result.stdout

    def test_lifecycle(self):
        self.assertIn("access denied", self.run_cli("list"))
        self.assertFalse(self.policy.exists())
        self.run_cli("add", "8")
        with self.policy.open() as before:
            self.run_cli("add", "3")
            self.assertEqual(json.load(before)["admin_ids"], [8])
        self.run_cli("add", "8")
        self.assertEqual(json.loads(self.run_cli("list")), {"enabled": True, "admin_ids": [3, 8]})
        self.assertEqual(self.policy.stat().st_mode & 0o777, 0o640 if os.geteuid() == 0 else 0o600)
        if os.geteuid() == 0:
            self.assertEqual(self.policy.stat().st_gid, 1000)
            self.assertEqual(self.policy.parent.stat().st_gid, 1000)
            self.assertEqual(self.policy.parent.stat().st_mode & 0o777, 0o750)
        self.run_cli("disable")
        self.run_cli("remove", "8")
        self.run_cli("add", "5")
        self.assertEqual(json.loads(self.run_cli("list")), {"enabled": False, "admin_ids": [3, 5]})
        self.run_cli("enable")
        self.run_cli("remove", "3")
        self.assertIn("access denied", self.run_cli("remove", "5"))
        self.run_cli("enable", fail=True)
        self.run_cli("remove", "5", fail=True)
        self.assertEqual(json.loads(self.run_cli("list"))["admin_ids"], [])

    def test_bad_input_never_grants_or_clobbers(self):
        for value in ["", "0", "-1", "+1", "1,2", "9.1", "9223372036854775808"]:
            self.run_cli("add", value, fail=True)
        self.assertFalse(self.policy.exists())
        self.policy.parent.mkdir(mode=0o700)
        for text in ['{"enabled":true,"admin_ids":[1,1]}', '{"admin_ids":[1]}', 'invalid',
                     '{"enabled":true,"admin_ids":[true]}', '{"enabled":true,"admin_ids":[0]}',
                     '{"enabled":false,"enabled":true,"admin_ids":[1]}',
                     '{"enabled":true,"admin_ids":[1],"unknown":1}', ' ' * 16385]:
            self.policy.write_text(text)
            self.policy.chmod(0o600)
            self.run_cli("add", "4", fail=True)
            self.assertEqual(self.policy.read_text(), text)

    def test_rejects_unsafe_paths(self):
        other = self.base / "other"
        other.mkdir()
        self.policy.parent.symlink_to(other, target_is_directory=True)
        self.run_cli("add", "1", fail=True)
        self.policy.parent.unlink()
        self.run_cli("add", "1")
        self.policy.chmod(0o666)
        self.run_cli("add", "2", fail=True)
        self.policy.chmod(0o600)
        dest = self.policy.rename(other / "file")
        self.policy.symlink_to(dest)
        self.run_cli("add", "2", fail=True)
        self.assertEqual(json.loads(dest.read_text())["admin_ids"], [1])

    def test_concurrent_writers_use_the_same_lock(self):
        with ThreadPoolExecutor(max_workers=6) as executor:
            list(executor.map(lambda n: self.run_cli("add", str(n)), range(1, 13)))
        self.assertEqual(json.loads(self.run_cli("list"))["admin_ids"], list(range(1, 13)))
        self.assertEqual(list(self.policy.parent.iterdir()), [self.policy])
