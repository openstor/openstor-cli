"""Reject drift between the independent SDK, server and release baselines."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
FILES = (
    'cmd/main.go', 'Makefile', 'Dockerfile', 'Dockerfile.dev',
    'Dockerfile.release', 'docker-buildx.sh', 'go.mod',
    'docs/compatibility.json', 'buildscripts/cross-compile.sh',
    'buildscripts/check_budgets.py', 'buildscripts/verify-release-boundaries.py',
)


class ReleaseBoundaryTests(unittest.TestCase):
    def check(self, modify=None):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            for name in FILES:
                target = root / name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(ROOT / name, target)
            if modify:
                modify(root)
            return subprocess.run(
                [sys.executable, str(root / 'buildscripts/verify-release-boundaries.py')],
                capture_output=True, text=True, check=False,
            )

    def manifest_change(self, field, value):
        def modify(root):
            path = root / 'docs/compatibility.json'
            support = json.loads(path.read_text())
            support[field] = value
            path.write_text(json.dumps(support))
        return modify

    def test_canonical_manifest_and_go_mod_pass(self):
        result = self.check()
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_server_version_cannot_label_the_independent_sdk(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        sdk = dict(support['storageSDK'], version=support['openstorSDK'])
        result = self.check(self.manifest_change('storageSDK', sdk))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('storage SDK differs', result.stderr)

    def test_full_sdk_source_must_match_the_reviewed_release(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        sdk = dict(support['storageSDK'], source='a' * 40)
        result = self.check(self.manifest_change('storageSDK', sdk))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('storage SDK source does not match the reviewed release', result.stderr)

    def test_missing_sdk_source_and_drifted_kit_are_rejected(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        cases = (
            ('storageSDK', dict(support['storageSDK'], source='c11549d'), 'full storage SDK source SHA'),
            ('openstorKits', dict(support['openstorKits'], **{'github.com/openstor/openstor-kits/md5-simd': 'v1.1.2'}), 'OpenStor kits differ'),
        )
        for field, value, message in cases:
            with self.subTest(field=field):
                result = self.check(self.manifest_change(field, value))
                self.assertNotEqual(result.returncode, 0)
                self.assertIn(message, result.stderr)

    def test_retired_storage_import_is_rejected(self):
        def modify(root):
            (root / 'legacy.go').write_text('package fixture\nimport _ "github.com/minio/minio-go/v7/pkg/credentials"\n')
        result = self.check(modify)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('imports a retired module', result.stderr)

    def test_legacy_identity_and_manifest_keys_are_rejected(self):
        result = self.check(lambda root: (root / 'legacy.go').write_text('package fixture\nconst bad = "X-Otterio-Test"\n'))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('retains a legacy runtime identity', result.stderr)
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        result = self.check(self.manifest_change('otterioSDK', 'legacy'))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('legacy otterio keys', result.stderr)


if __name__ == '__main__':
    unittest.main()
