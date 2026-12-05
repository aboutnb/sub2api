import json
import pathlib
import subprocess
import sys
import tempfile
import unittest


class AuditReportTests(unittest.TestCase):
    def run_audit(self, report):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            (root / "audit.json").write_text(json.dumps(report), encoding="utf-8")
            (root / "exceptions.yml").write_text("version: 1\nexceptions: []\n", encoding="utf-8")
            return subprocess.run(
                [sys.executable, str(pathlib.Path(__file__).with_name("check_pnpm_audit_exceptions.py")),
                 "--audit", str(root / "audit.json"), "--exceptions", str(root / "exceptions.yml")],
                capture_output=True, text=True, check=False,
            ).returncode

    def test_clean_report(self):
        self.assertEqual(self.run_audit({"advisories": {}}), 0)
        self.assertEqual(self.run_audit({"vulnerabilities": {}}), 0)

    def test_registry_failure_is_not_clean(self):
        for report in ({}, [], {"error": {"code": "HTTP_503"}},
                       {"advisories": {}, "error": "registry unavailable"}):
            with self.subTest(report=report):
                self.assertNotEqual(self.run_audit(report), 0)

    def test_high_vulnerability_requires_resolution(self):
        self.assertNotEqual(self.run_audit({"advisories": {"1": {
            "module_name": "example", "severity": "high", "github_advisory_id": "GHSA-test",
        }}}), 0)


if __name__ == "__main__":
    unittest.main()
