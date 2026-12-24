"""Packaged-input boundaries, local candidate evidence, and owned runtime cleanup."""
import hashlib
import io
import json
import os
from pathlib import Path
import tempfile
import tarfile
import unittest
from unittest.mock import patch
import zipfile
import sys

import console_release_acceptance as acceptance

TAG_CLI = 'RELEASE.2026-12-24T00-00-01Z'
TAG_SERVER = 'RELEASE.2026-12-24T00-00-02Z'
CLI_SOURCE = 'a' * 40
SERVER_SOURCE = 'b' * 40


def archive(directory, tag, target='linux-amd64', members=None):
    stem = f'openstor-cli-{tag}-{target}'
    path = Path(directory) / (stem + '.tar.gz')
    members = members if members is not None else [
        (stem + '/openstor-cli', b'CLI'), (stem + '/openstor-console', b'Console')]
    with tarfile.open(path, 'w:gz') as output:
        for name, data in members:
            row = tarfile.TarInfo(name)
            if isinstance(data, bytes):
                row.size, row.mode = len(data), 0o755
                output.addfile(row, io.BytesIO(data))
            else:
                row.type, row.linkname = tarfile.SYMTYPE, data
                output.addfile(row)
    return path


def write_cli_release(directory, tag, source):
    directory.mkdir(parents=True, exist_ok=True)
    assets = []
    for target in acceptance.STAGE.CLI_TARGETS:
        os_name, arch = target.split('-')
        stem = f'openstor-cli-{tag}-{target}'
        if os_name == 'windows':
            path = directory / (stem + '.zip')
            with zipfile.ZipFile(path, 'w') as data:
                data.writestr(stem + '/openstor-cli.exe', b'CLI')
                data.writestr(stem + '/openstor-console.exe', b'Console')
        else:
            path = archive(directory, tag, target)
        assets.append({'name': path.name, 'target': target.replace('-', '/', 1),
                       'sha256': hashlib.sha256(path.read_bytes()).hexdigest()})
    manifest = {'schema_version': 1, 'release_tag': tag, 'source_commit': source,
                'go_toolchain': '1.27.5', 'openstor_sdk': 'v0.0.0-test',
                'openstor_source': SERVER_SOURCE,
                'storage_sdk': {'module': 'github.com/openstor/openstor-sdk/v8', 'version': 'v8.0.0', 'source': 'c' * 40},
                'openstor_kits': {'github.com/openstor/openstor-kits/crc64nvme': 'v1.1.7'},
                'cli_framework': {'module': 'github.com/urfave/cli/v3', 'version': 'v3.14.0'},
                'assets': assets, 'images': []}
    (directory / 'release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    files = sorted(directory.iterdir())
    (directory / 'checksums.txt').write_text(''.join(
        f'{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n' for path in files))


def write_server_release(directory, tag, source):
    directory.mkdir(parents=True, exist_ok=True)
    assets = []
    for target in acceptance.STAGE.OT_TARGETS:
        os_name, arch = target.split('-')
        name = f'openstor-{os_name}-{arch}' + ('.exe' if os_name == 'windows' else '')
        path = directory / name
        path.write_bytes(b'SERVER')
        assets.append(path)
    manifest = {'schema_version': 1, 'tag': tag, 'source_sha': source, 'images': []}
    (directory / 'release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    assets.append(directory / 'release-manifest.json')
    (directory / f'openstor-{tag}-checksums.txt').write_text(''.join(
        f'{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n' for path in sorted(assets)))


def immutable_inventory(directory):
    return {str(path.relative_to(directory)): (hashlib.sha256(path.read_bytes()).hexdigest(), path.stat().st_mode)
            for path in Path(directory).rglob('*') if path.is_file()}


class PackageSelectionTests(unittest.TestCase):
    def test_extracts_only_exact_regular_programs_without_changing_archive(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            stem = 'openstor-cli-tag-linux-amd64'
            source = archive(root, 'tag', members=[
                (stem + '/openstor-cli', b'CLI'), (stem + '/openstor-console', b'Console'),
                ('../../escaped', b'unsafe extra'), (stem + '/extra-link', '../../escaped')])
            before = source.read_bytes(), source.stat().st_mode
            result = acceptance.unpack_oc(root, 'tag', 'linux-amd64', root)
            self.assertEqual(result['oc'].read_bytes(), b'CLI')
            self.assertEqual(result['console'].read_bytes(), b'Console')
            self.assertEqual(source.read_bytes(), before[0])
            self.assertEqual(source.stat().st_mode, before[1])
            self.assertFalse((root.parent / 'escaped').exists())

    def test_wrong_target_or_missing_program_fails_before_writing(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            destination = root / 'programs'
            destination.mkdir()
            archive(root, 'tag', members=[('openstor-cli-tag-linux-amd64/openstor-cli', b'CLI'),
                                          ('openstor-cli-tag-linux-arm64/openstor-console', b'wrong')])
            with self.assertRaisesRegex(ValueError, 'missing or unsafe'):
                acceptance.unpack_oc(root, 'tag', 'linux-amd64', destination)
            self.assertEqual(list(destination.iterdir()), [])

    def test_rejects_duplicate_names_symlinks_empty_and_excess_members(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            stem = 'openstor-cli-tag-linux-amd64'
            archive(root, 'tag', members=[(stem + '/openstor-cli', b'CLI'),
                                         (stem + '/openstor-console', b'Console'),
                                         (stem + '/README', b'first'), (stem + '/README', b'second')])
            with self.assertRaisesRegex(ValueError, 'duplicate'):
                acceptance.unpack_oc(root, 'tag', 'linux-amd64', root)
            for value in ('../../external', b''):
                archive(root, 'tag', members=[(stem + '/openstor-cli', b'CLI'),
                                              (stem + '/openstor-console', value)])
                with self.assertRaisesRegex(ValueError, 'missing or unsafe'):
                    acceptance.unpack_oc(root, 'tag', 'linux-amd64', root)
            archive(root, 'tag', members=[(f'extra-{index}', b'x') for index in range(257)])
            with self.assertRaisesRegex(ValueError, 'excessive'):
                acceptance.unpack_oc(root, 'tag', 'linux-amd64', root)


class LocalEvidenceTests(unittest.TestCase):
    def prepare(self, root):
        cli = root / 'cli-assets'
        server = root / 'server-assets'
        write_cli_release(cli, TAG_CLI, CLI_SOURCE)
        write_server_release(server, TAG_SERVER, SERVER_SOURCE)
        arguments = ['console_release_acceptance.py', '--oc-tag', TAG_CLI, '--openstor-tag', TAG_SERVER,
                     '--oc-assets', str(cli), '--openstor-assets', str(server),
                     '--output', str(root / 'result')]
        return cli, server, arguments

    def identity(self, binary, source, sdk_pin=None):
        result = {'source': source, 'binarySHA256': hashlib.sha256(Path(binary).read_bytes()).hexdigest(),
                  'binaryVCSRevision': source, 'binaryVCSModified': False, 'platform': 'linux/amd64'}
        if sdk_pin is not None:
            result['sdkPin'] = sdk_pin
        return result

    def profile(self, command, report):
        Path(report).write_text(json.dumps({'status': 'passed'}))
        return True

    def test_local_inputs_remain_immutable_and_never_publishable(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            cli, server, arguments = self.prepare(root)
            before = {path: immutable_inventory(path) for path in (cli, server)}
            with patch.object(sys, 'argv', arguments), patch.object(acceptance, 'host_target', return_value='linux-amd64'), \
                 patch.object(acceptance, 'program_identity', side_effect=self.identity), \
                 patch.object(acceptance, 'run_profile', side_effect=self.profile) as profile, \
                 patch.object(acceptance.STAGE, 'validate_evidence') as publish_validator, \
                 patch('sys.stdout', new_callable=io.StringIO):
                self.assertEqual(acceptance.main(), 0)
            document = json.loads((root / 'result/acceptance.json').read_text())
            self.assertTrue(document['passed'])
            self.assertFalse(document['publishable'])
            self.assertEqual(document['evidenceKind'], 'local-packaged-candidate-pair')
            self.assertEqual([row['name'] for row in document['checks']], acceptance.PROFILES)
            self.assertEqual(profile.call_count, len(acceptance.PROFILES))
            publish_validator.assert_not_called()
            for path, snapshot in before.items():
                self.assertEqual(immutable_inventory(path), snapshot)
            images = json.loads((root / 'result/images.json').read_text())
            self.assertFalse(images['passed'])
            self.assertEqual(images['mode'], 'not-certified')

    def test_changed_local_assets_fail_after_profiles(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            cli, server, arguments = self.prepare(root)
            def change(command, report):
                self.profile(command, report)
                (server / 'openstor-linux-amd64').write_bytes(b'replaced server')
                return True
            with patch.object(sys, 'argv', arguments), patch.object(acceptance, 'host_target', return_value='linux-amd64'), \
                 patch.object(acceptance, 'program_identity', side_effect=self.identity), \
                 patch.object(acceptance, 'run_profile', side_effect=change), \
                 patch('sys.stdout', new_callable=io.StringIO):
                self.assertEqual(acceptance.main(), 1)
            document = json.loads((root / 'result/acceptance.json').read_text())
            self.assertFalse(document['passed'])
            self.assertFalse(document['publishable'])

    def test_mixed_local_and_draft_selection_fails_before_profiles(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            cli, server, arguments = self.prepare(root)
            arguments.insert(-2, '--download-drafts')
            with patch.object(sys, 'argv', arguments), patch.object(acceptance, 'run_profile') as profile, \
                 patch('sys.stdout', new_callable=io.StringIO):
                self.assertEqual(acceptance.main(), 1)
            profile.assert_not_called()
            document = json.loads((root / 'result/acceptance.json').read_text())
            self.assertFalse(document['passed'])


class CleanupTests(unittest.TestCase):
    def test_cleanup_reports_absence_and_errors(self):
        with patch.object(acceptance, 'docker_command', return_value='') as docker:
            result = acceptance.cleanup_containers(['one'])
            self.assertEqual(result, {'status': 'passed', 'containers': 1, 'errors': []})
            docker.assert_called_once()
        calls = []
        present = {'one'}
        def fake(arguments, timeout=300):
            calls.append(arguments)
            if arguments[:2] == ['container', 'ls']:
                return 'one\n' if 'one' in present else ''
            if arguments[:2] == ['rm', '-f']:
                present.discard('one')
            return ''
        with patch.object(acceptance, 'docker_command', side_effect=fake):
            result = acceptance.cleanup_containers(['one'])
            self.assertEqual(result['status'], 'passed')
            self.assertIn(['rm', '-f', 'one'], calls)
        with patch.object(acceptance, 'docker_command', side_effect=ValueError('daemon failed')):
            result = acceptance.cleanup_containers(['one'])
            self.assertEqual(result['status'], 'failed')
            self.assertEqual(result['errors'], ['ValueError'])


if __name__ == '__main__':
    unittest.main()
