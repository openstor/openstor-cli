"""Reject drift between the independent SDK, server and release baselines."""
import json
from pathlib import Path
import re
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

    def test_compatibility_manifest_must_match_the_pinned_sdk(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        result = self.check(self.manifest_change('openstorSDK', 'v8.0.0'))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('compatibility manifest differs from the pinned dependencies', result.stderr)
        sdk = dict(support['storageSDK'], version='v8.0.0')
        result = self.check(self.manifest_change('storageSDK', sdk))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('storage SDK differs', result.stderr)

    def test_server_module_requirement_is_rejected(self):
        def modify(root):
            path = root / 'go.mod'
            text = path.read_text()
            path.write_text(text.replace('require (', 'require (\n\tgithub.com/openstor/openstor v0.0.0-20261228075553-dcb89e9fe3fa', 1))
        result = self.check(modify)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('must not depend on the OpenStor server module', result.stderr)

    def test_missing_sdk_requirement_is_rejected(self):
        def modify(root):
            path = root / 'go.mod'
            lines = [line for line in path.read_text().splitlines() if 'github.com/openstor/openstor-sdk/v8' not in line]
            path.write_text('\n'.join(lines) + '\n')
        result = self.check(modify)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('compatibility manifest differs from the pinned dependencies', result.stderr)

    def test_full_sdk_source_must_match_the_pinned_pseudo_version(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        sdk = dict(support['storageSDK'], source='a' * 40)
        result = self.check(self.manifest_change('storageSDK', sdk))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('storage SDK source commit does not match the pinned pseudo-version', result.stderr)

    def test_missing_sources_and_drifted_kits_are_rejected(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        cases = (
            ('storageSDK', dict(support['storageSDK'], source='c11549d'), 'full storage SDK source SHA'),
            ('openstorKits', dict(support['openstorKits'], version='v1.1.2'), 'OpenStor kits differ'),
            ('openstorKits', dict(support['openstorKits'], source='c11549d'), 'full OpenStor kits source SHA'),
        )
        for field, value, message in cases:
            with self.subTest(field=field, value=value):
                result = self.check(self.manifest_change(field, value))
                self.assertNotEqual(result.returncode, 0)
                self.assertIn(message, result.stderr)

    def test_pseudo_version_library_pins_and_matching_commits_are_accepted(self):
        support = json.loads((ROOT / 'docs/compatibility.json').read_text())
        kits_version = 'v0.0.0-20261228162543-6270e7a604de'
        kits_source = '6270e7a604de8bdf4ddcb8797cd127f567e57220'
        def modify(root):
            path = root / 'go.mod'
            updated, count = re.subn(r'(github\.com/openstor/openstor-kits\s+)\S+', r'\g<1>' + kits_version, path.read_text())
            self.assertEqual(count, 1)
            path.write_text(updated)
            path = root / 'docs/compatibility.json'
            changed = json.loads(path.read_text())
            changed['openstorKits'] = dict(changed['openstorKits'], version=kits_version, source=kits_source)
            path.write_text(json.dumps(changed))
        result = self.check(modify)
        self.assertEqual(result.returncode, 0, result.stderr)
        def mismatch(root):
            modify(root)
            path = root / 'docs/compatibility.json'
            changed = json.loads(path.read_text())
            changed['openstorKits']['source'] = 'a' * 40
            path.write_text(json.dumps(changed))
        result = self.check(mismatch)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('OpenStor kits source commit does not match the pinned pseudo-version', result.stderr)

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
