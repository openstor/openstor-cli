"""Draft inventory, attestation schema, and publication boundaries for OpenStor CLI."""
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch
import zipfile

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location('stage', ROOT / 'buildscripts/release-stage.py')
stage = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(stage)

CLI = 'openstor/openstor-cli'
SERVER = 'openstor/openstor'
TAG_CLI = 'RELEASE.2026-12-24T00-00-01Z'
TAG_SERVER = 'RELEASE.2026-12-24T00-00-02Z'
CLI_SOURCE = 'a' * 40
SERVER_SOURCE = 'b' * 40
DIGEST = 'sha256:' + 'c' * 64


def sha(data):
    return hashlib.sha256(data).hexdigest()


def refresh_cli_checksums(directory):
    files = sorted(directory.iterdir())
    (directory / 'checksums.txt').write_text(''.join(
        f'{sha(path.read_bytes())}  {path.name}\n' for path in files if path.name != 'checksums.txt'))


def write_cli_release(directory, tag=TAG_CLI, source=CLI_SOURCE, images=None):
    directory.mkdir(parents=True, exist_ok=True)
    assets = []
    for target in stage.CLI_TARGETS:
        os_name, arch = target.split('-')
        stem = f'openstor-cli-{tag}-{target}'
        if os_name == 'windows':
            path = directory / (stem + '.zip')
            with zipfile.ZipFile(path, 'w') as data:
                data.writestr(stem + '/openstor-cli.exe', b'CLI')
                data.writestr(stem + '/openstor-console.exe', b'Console')
        else:
            path = directory / (stem + '.tar.gz')
            with tarfile.open(path, 'w:gz') as data:
                for name, payload in (('openstor-cli', b'CLI'), ('openstor-console', b'Console')):
                    row = tarfile.TarInfo(stem + '/' + name)
                    row.size, row.mode = len(payload), 0o755
                    data.addfile(row, io.BytesIO(payload))
        assets.append({'name': path.name, 'target': target.replace('-', '/', 1), 'sha256': sha(path.read_bytes())})
    manifest = {'schema_version': 1, 'release_tag': tag, 'source_commit': source, 'assets': assets,
                'images': images if images is not None else [{'repository': 'ghcr.io/' + CLI, 'digest': DIGEST}]}
    (directory / 'release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    refresh_cli_checksums(directory)


def write_server_release(directory, tag=TAG_SERVER, source=SERVER_SOURCE, images=None):
    directory.mkdir(parents=True, exist_ok=True)
    files = []
    for target in stage.OT_TARGETS:
        os_name, arch = target.split('-')
        name = f'openstor-{os_name}-{arch}' + ('.exe' if os_name == 'windows' else '')
        path = directory / name
        path.write_bytes(b'SERVER')
        files.append(path)
    manifest = {'schema_version': 1, 'tag': tag, 'source_sha': source,
                'images': images if images is not None else [{'repository': 'ghcr.io/' + SERVER, 'digest': DIGEST}]}
    (directory / 'release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    files.append(directory / 'release-manifest.json')
    (directory / f'openstor-{tag}-checksums.txt').write_text(''.join(
        f'{sha(path.read_bytes())}  {path.name}\n' for path in sorted(files)))


class InventoryTests(unittest.TestCase):
    def test_asset_names_use_openstor_cli_archives_and_launch_targets(self):
        names = stage.asset_names(CLI, TAG_CLI)
        self.assertIn(f'openstor-cli-{TAG_CLI}-linux-amd64.tar.gz', names)
        self.assertIn(f'openstor-cli-{TAG_CLI}-windows-amd64.zip', names)
        self.assertEqual(len([name for name in names if name.endswith(('.tar.gz', '.zip'))]), 4)
        self.assertEqual({'checksums.txt', 'release-manifest.json'} - names, set())
        self.assertIn('openstor-linux-amd64', stage.asset_names(SERVER, TAG_SERVER))

    def test_cli_and_server_inventory_accept_valid_assets(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            write_server_release(root / 'server')
            cli = stage.inventory(root / 'cli', CLI, TAG_CLI)
            server = stage.inventory(root / 'server', SERVER, TAG_SERVER)
            self.assertEqual(cli['sourceSHA'], CLI_SOURCE)
            self.assertEqual(server['sourceSHA'], SERVER_SOURCE)
            self.assertEqual(set(cli['assets']), stage.asset_names(CLI, TAG_CLI))
            self.assertEqual(set(server['assets']), stage.asset_names(SERVER, TAG_SERVER))
            write_cli_release(root / 'no-images', images=[])
            with self.assertRaisesRegex(ValueError, 'image identity'):
                stage.inventory(root / 'no-images', CLI, TAG_CLI)

    def test_inventory_rejects_tampering_extra_files_symlinks_and_manifest_drift(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            (root / 'cli' / 'extra.txt').write_text('unexpected')
            with self.assertRaisesRegex(ValueError, 'incomplete or unexpected'):
                stage.inventory(root / 'cli', CLI, TAG_CLI, require_images=False)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            os.symlink('checksums.txt', root / 'cli' / 'link')
            with self.assertRaisesRegex(ValueError, 'incomplete or unexpected'):
                stage.inventory(root / 'cli', CLI, TAG_CLI, require_images=False)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            archive = next(root.joinpath('cli').glob('*.tar.gz'))
            archive.write_bytes(archive.read_bytes() + b'tampered')
            with self.assertRaisesRegex(ValueError, 'checksum mismatch'):
                stage.inventory(root / 'cli', CLI, TAG_CLI, require_images=False)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            manifest_path = root / 'cli' / 'release-manifest.json'
            manifest = json.loads(manifest_path.read_text())
            manifest['assets'][0]['name'] = 'wrong.tar.gz'
            manifest_path.write_text(json.dumps(manifest))
            refresh_cli_checksums(root / 'cli')
            with self.assertRaisesRegex(ValueError, 'archive manifest mismatch'):
                stage.inventory(root / 'cli', CLI, TAG_CLI, require_images=False)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            manifest_path = root / 'cli' / 'release-manifest.json'
            manifest = json.loads(manifest_path.read_text())
            manifest['schema_version'] = True
            manifest_path.write_text(json.dumps(manifest))
            refresh_cli_checksums(root / 'cli')
            with self.assertRaisesRegex(ValueError, 'identity mismatch'):
                stage.inventory(root / 'cli', CLI, TAG_CLI, require_images=False)

    def test_extra_or_hostless_image_is_rejected(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli', images=[
                {'repository': 'ghcr.io/' + CLI, 'digest': DIGEST},
                {'repository': 'openstor/openstor-cli', 'digest': 'sha256:' + 'd' * 64}])
            with self.assertRaisesRegex(ValueError, 'exactly one GHCR image'):
                stage.inventory(root / 'cli', CLI, TAG_CLI)
            write_cli_release(root / 'cli', images=[
                {'repository': 'openstor/openstor-cli', 'digest': DIGEST}])
            with self.assertRaisesRegex(ValueError, 'invalid candidate image'):
                stage.inventory(root / 'cli', CLI, TAG_CLI)


class ReleaseLookupTests(unittest.TestCase):
    def test_tag_validation_rejects_non_timestamp_tags(self):
        for tag in ('main', 'RELEASE.2026-02-29T00-00-00Z', 'RELEASE.2026-10-10T11-42-18Z\n'):
            with self.assertRaises(ValueError):
                stage.tag_valid(tag)

    def test_draft_lookup_finds_second_page_and_rejects_duplicates(self):
        first = [{'id': 1, 'tag_name': 'RELEASE.2026-01-01T00-00-00Z', 'draft': True, 'prerelease': False}] * 100
        second = [{'id': 2, 'tag_name': TAG_CLI, 'draft': True, 'prerelease': False}]
        pages = {'repos/openstor/openstor-cli/releases?per_page=100&page=1': first,
                 'repos/openstor/openstor-cli/releases?per_page=100&page=2': second,
                 'repos/openstor/openstor-cli/releases/2': dict(second[0])}
        with patch.object(stage, 'api', side_effect=lambda path: pages[path]):
            result = stage.release_metadata(CLI, TAG_CLI)
        self.assertEqual(result['id'], 2)
        pages['repos/openstor/openstor-cli/releases?per_page=100&page=2'] = second + second
        with patch.object(stage, 'api', side_effect=lambda path: pages[path]):
            with self.assertRaisesRegex(ValueError, 'one official release'):
                stage.release_metadata(CLI, TAG_CLI)

    def test_snapshot_verifies_asset_digests_and_tag_commit(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source = root / 'source'
            write_cli_release(source)
            asset_bytes = {path.name: path.read_bytes() for path in source.iterdir()}
            release = {'id': 9, 'tag_name': TAG_CLI, 'draft': True, 'prerelease': False, 'body': 'notes',
                       'assets': [{'name': name, 'state': 'uploaded', 'digest': 'sha256:' + sha(data)}
                                  for name, data in asset_bytes.items()]}
            def command(args, binary=False, write=False):
                if args[:3] == ['gh', 'release', 'download']:
                    destination = Path(args[args.index('--dir') + 1])
                    destination.mkdir(parents=True, exist_ok=True)
                    for name, data in asset_bytes.items():
                        (destination / name).write_bytes(data)
                    return ''
                raise AssertionError(args)
            def api(path):
                if path.startswith('repos/openstor/openstor-cli/git/ref/tags/'):
                    return {'object': {'type': 'commit', 'sha': CLI_SOURCE}}
                raise AssertionError(path)
            with patch.object(stage, 'release_metadata', return_value=release), \
                 patch.object(stage, 'command', side_effect=command), patch.object(stage, 'api', side_effect=api):
                result = stage.snapshot(CLI, TAG_CLI, root / 'snapshot')
            self.assertEqual(result['sourceSHA'], CLI_SOURCE)
            self.assertEqual(result['releaseID'], 9)
            release['assets'][0]['digest'] = 'sha256:' + '0' * 64
            with patch.object(stage, 'release_metadata', return_value=release), \
                 patch.object(stage, 'command', side_effect=command), patch.object(stage, 'api', side_effect=api):
                with self.assertRaisesRegex(ValueError, 'asset digest mismatch'):
                    stage.snapshot(CLI, TAG_CLI, root / 'bad')

    def test_packaged_hashes_use_openstor_cli_archive_members(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            hashes = stage.packaged_hashes(root / 'cli', CLI, TAG_CLI)
            self.assertEqual(hashes, {'oc': sha(b'CLI'), 'console': sha(b'Console')})
            write_server_release(root / 'server')
            self.assertEqual(stage.packaged_hashes(root / 'server', SERVER, TAG_SERVER),
                             {'server': sha(b'SERVER')})

    def test_command_token_isolation_for_reader_and_non_gh_commands(self):
        captured = {}
        def run(args, **kwargs):
            captured['env'] = kwargs['env']
            return unittest.mock.Mock(returncode=0, stdout='{}')
        env = {'CONSOLE_RELEASE_TOKEN': 'reader', 'GH_TOKEN': 'original', 'PATH': os.environ.get('PATH', '')}
        with patch.dict(os.environ, env, clear=True), patch.object(stage.subprocess, 'run', side_effect=run):
            stage.command(['gh', 'api', 'repos/openstor/openstor-cli/releases/1'])
            self.assertEqual(captured['env']['GH_TOKEN'], 'reader')
            self.assertNotIn('CONSOLE_RELEASE_TOKEN', captured['env'])
            stage.command(['python3', '-c', 'pass'])
            self.assertNotIn('GH_TOKEN', captured['env'])
            self.assertNotIn('GITHUB_TOKEN', captured['env'])
            stage.command(['gh', 'release', 'edit'], write=True)
            self.assertEqual(captured['env']['GH_TOKEN'], 'original')
            self.assertNotIn('CONSOLE_RELEASE_TOKEN', captured['env'])


class FakeValidator:
    def __init__(self):
        self.calls = []

    def validate_integration(self, report, profile, programs):
        self.calls.append(('integration', profile))
        if report.get('status') != 'passed':
            raise ValueError('fixture-not-passed')

    def validate_protocol(self, report, programs):
        self.calls.append(('protocol',))
        if report.get('passed') is not True:
            raise ValueError('protocol-not-passed')


def make_evidence(directory):
    directory.mkdir(parents=True, exist_ok=True)
    reports = {}
    for profile in stage.PROFILES:
        payload = {'status': 'passed', 'passed': True}
        name = profile + '.json'
        (directory / name).write_text(json.dumps(payload))
        reports[name] = sha((directory / name).read_bytes())
    images = {'schemaVersion': 1, 'mode': 'registry-digest', 'passed': True, 'checks': [
        {'repository': repo, 'platform': 'linux/' + arch, 'digest': DIGEST, 'passed': True,
         'binaryBytesMatched': True, 'runtimePassed': True,
         'cleanup': {'status': 'passed', 'errors': [], 'containers': 1}}
        for repo in (CLI, SERVER) for arch in ('amd64', 'arm64')]}
    (directory / 'images.json').write_text(json.dumps(images))
    reports['images.json'] = sha((directory / 'images.json').read_bytes())
    programs = {
        'oc': {'source': CLI_SOURCE, 'binarySHA256': '1' * 64, 'binaryVCSRevision': CLI_SOURCE,
               'binaryVCSModified': False, 'platform': 'linux/amd64', 'sdkPin': 'v0.0.0-test'},
        'console': {'source': CLI_SOURCE, 'binarySHA256': '2' * 64, 'binaryVCSRevision': CLI_SOURCE,
                    'binaryVCSModified': False, 'platform': 'linux/amd64'},
        'server': {'source': SERVER_SOURCE, 'binarySHA256': '3' * 64, 'binaryVCSRevision': SERVER_SOURCE,
                   'binaryVCSModified': False, 'platform': 'linux/amd64'},
    }
    document = {
        'schemaVersion': 1, 'evidenceKind': 'draft-release-pair', 'passed': True, 'publishable': True,
        'releases': {
            CLI: {'repository': CLI, 'tag': TAG_CLI, 'sourceSHA': CLI_SOURCE, 'assets': {},
                  'images': [{'repository': 'ghcr.io/' + CLI, 'digest': DIGEST}]},
            SERVER: {'repository': SERVER, 'tag': TAG_SERVER, 'sourceSHA': SERVER_SOURCE, 'assets': {},
                     'images': [{'repository': 'ghcr.io/' + SERVER, 'digest': DIGEST}]},
        },
        'packagedPrograms': {key: row['binarySHA256'] for key, row in programs.items()},
        'programs': programs,
        'checks': [{'name': name, 'status': 'passed', 'exitCode': 0, 'report': name + '.json',
                    'reportSHA256': reports[name + '.json']} for name in stage.PROFILES],
        'reportFiles': reports,
    }
    (directory / 'acceptance.json').write_text(json.dumps(document))
    return document


class EvidenceTests(unittest.TestCase):
    def test_validate_evidence_requires_exact_profiles_reports_programs_and_images(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            document = make_evidence(root)
            validator = FakeValidator()
            stage.validate_evidence(document, root, validator)
            self.assertEqual(validator.calls, [('integration', 'storage'), ('integration', 'settings'),
                                               ('integration', 'features-version-copy'), ('integration', 'native'),
                                               ('integration', 'relationship-iam'), ('protocol',)])
            mutations = [
                lambda d: d.update(schemaVersion=True),
                lambda d: d.update(passed=False),
                lambda d: d['checks'].pop(),
                lambda d: d['checks'][0].update(status='failed'),
                lambda d: d['programs']['oc'].update(binarySHA256='9' * 64),
                lambda d: d['reportFiles'].pop('storage.json'),
                lambda d: d['reports'].update(extra='value'),
            ]
            for index, mutate in enumerate(mutations):
                candidate = json.loads(json.dumps(document))
                if index == 6:
                    (root / 'extra.json').write_text('{}')
                    with self.assertRaisesRegex(ValueError, 'unexpected evidence report'):
                        stage.validate_evidence(candidate, root, FakeValidator())
                    (root / 'extra.json').unlink()
                    continue
                mutate(candidate)
                with self.subTest(index=index), self.assertRaises(ValueError):
                    stage.validate_evidence(candidate, root, FakeValidator())
            candidate = json.loads(json.dumps(document))
            images = json.loads((root / 'images.json').read_text())
            images['checks'][0]['cleanup']['status'] = 'failed'
            (root / 'images.json').write_text(json.dumps(images))
            candidate['reportFiles']['images.json'] = sha((root / 'images.json').read_bytes())
            with self.assertRaisesRegex(ValueError, 'image architecture'):
                stage.validate_evidence(candidate, root, FakeValidator())

    def test_verified_attestation_binds_archive_digest_provenance_and_harnesses(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source = root / 'content'
            document = make_evidence(source)
            document['provenance'] = {'repository': CLI, 'workflowPath': stage.ACCEPTANCE_WORKFLOW,
                                      'runID': 55, 'runAttempt': 1, 'headSHA': 'd' * 40,
                                      'event': 'workflow_dispatch', 'ref': 'refs/heads/main'}
            harness = {'buildscripts/console_release_acceptance.py': b'acceptance-source',
                       'buildscripts/console_pair_evidence.py': (ROOT / 'buildscripts/console_pair_evidence.py').read_bytes()}
            document['harnesses'] = {name: sha(data) for name, data in harness.items()}
            (source / 'acceptance.json').write_text(json.dumps(document))
            zip_path = root / 'artifact.zip'
            with zipfile.ZipFile(zip_path, 'w') as data:
                for path in source.iterdir():
                    data.writestr(path.name, path.read_bytes())
            archive_bytes = zip_path.read_bytes()
            artifact_digest = 'sha256:' + sha(archive_bytes)
            run = {'status': 'completed', 'conclusion': 'success', 'event': 'workflow_dispatch',
                   'head_branch': 'main', 'path': stage.ACCEPTANCE_WORKFLOW,
                   'repository': {'full_name': CLI}, 'run_attempt': 1, 'head_sha': 'd' * 40}
            def api(path):
                if path == f'repos/{CLI}/actions/runs/55':
                    return run
                if path == f'repos/{CLI}/actions/runs/55/artifacts?per_page=100':
                    return {'artifacts': [{'name': 'console-release-acceptance', 'expired': False,
                                           'id': 7, 'digest': artifact_digest}]}
                if path.startswith(f'repos/{CLI}/contents/buildscripts/console_'):
                    name = path.split('/')[5].split('?')[0]
                    return {'encoding': 'base64', 'content': __import__('base64').b64encode(harness['buildscripts/' + name]).decode()}
                raise AssertionError(path)
            def command(args, binary=False, write=False):
                if args[:3] == ['gh', 'api', f'repos/{CLI}/actions/artifacts/7/zip']:
                    return archive_bytes
                raise AssertionError(args)
            with patch.object(stage, 'api', side_effect=api), patch.object(stage, 'command', side_effect=command), \
                 patch.object(stage, 'load_pair_validator', return_value=FakeValidator()):
                (root / 'work').mkdir()
                result = stage.verified_attestation(55, sha((source / 'acceptance.json').read_bytes()), root / 'work')
            self.assertTrue(result['passed'])
            expected = sha((source / 'acceptance.json').read_bytes())
            (root / 'bad').mkdir()
            with patch.object(stage, 'api', side_effect=api), patch.object(stage, 'command', side_effect=command), \
                 patch.object(stage, 'load_pair_validator', return_value=FakeValidator()):
                with self.assertRaisesRegex(ValueError, 'acceptance expectation mismatch'):
                    stage.verified_attestation(55, '0' * 64, root / 'bad')
            document['provenance']['runAttempt'] = 2
            (source / 'acceptance.json').write_text(json.dumps(document))
            with zipfile.ZipFile(zip_path, 'w') as data:
                for path in source.iterdir():
                    data.writestr(path.name, path.read_bytes())
            archive_bytes = zip_path.read_bytes()
            artifact_digest = 'sha256:' + sha(archive_bytes)
            (root / 'bad2').mkdir()
            with patch.object(stage, 'api', side_effect=api), patch.object(stage, 'command', side_effect=command), \
                 patch.object(stage, 'load_pair_validator', return_value=FakeValidator()):
                with self.assertRaises(ValueError):
                    stage.verified_attestation(55, sha(archive_bytes), root / 'bad2')


class PublicationTests(unittest.TestCase):
    def test_publish_verifies_exact_bytes_and_publishes_once_without_rebuilding(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            cli_dir = root / 'cli-fixture'
            server_dir = root / 'server-fixture'
            write_cli_release(cli_dir)
            write_server_release(server_dir)
            evidence_dir = root / 'evidence'
            document = make_evidence(evidence_dir)
            cli_record = stage.inventory(cli_dir, CLI, TAG_CLI)
            server_record = stage.inventory(server_dir, SERVER, TAG_SERVER)
            document['releases'][CLI] = cli_record
            document['releases'][SERVER] = server_record
            document['packagedPrograms'] = {
                'oc': stage.packaged_hashes(cli_dir, CLI, TAG_CLI)['oc'],
                'console': stage.packaged_hashes(cli_dir, CLI, TAG_CLI)['console'],
                'server': stage.packaged_hashes(server_dir, SERVER, TAG_SERVER)['server'],
            }
            document['programs']['oc']['binarySHA256'] = document['packagedPrograms']['oc']
            document['programs']['console']['binarySHA256'] = document['packagedPrograms']['console']
            document['programs']['server']['binarySHA256'] = document['packagedPrograms']['server']
            (evidence_dir / 'acceptance.json').write_text(json.dumps(document))
            stage.validate_evidence(document, evidence_dir, FakeValidator())
            def snapshot(repository, tag, destination, draft=True):
                source = cli_dir if repository == CLI else server_dir
                destination.mkdir(parents=True, exist_ok=True)
                for path in source.iterdir():
                    (destination / path.name).write_bytes(path.read_bytes())
                return stage.inventory(destination, repository, tag)
            commands = []
            def command(args, binary=False, write=False):
                commands.append((args, write))
                if args[:2] == ['docker', 'buildx']:
                    return '{"digest": "' + DIGEST + '"}'
                if args[:2] == ['gh', 'release']:
                    return ''
                raise AssertionError(args)
            with patch.dict(os.environ, {'GITHUB_REF': 'refs/heads/main', 'GITHUB_REPOSITORY': CLI}), \
                 patch.object(stage, 'verified_attestation', return_value=document), \
                 patch.object(stage, 'snapshot', side_effect=snapshot), \
                 patch.object(stage, 'command', side_effect=command):
                stage.publish(CLI, TAG_CLI, 55, 'a' * 64)
            writes = [args for args, write in commands if write]
            self.assertEqual(writes, [['gh', 'release', 'edit', TAG_CLI, '--repo', CLI, '--draft=false', '--latest=false']])
            with patch.dict(os.environ, {'GITHUB_REF': 'refs/heads/pull', 'GITHUB_REPOSITORY': CLI}):
                with self.assertRaisesRegex(ValueError, 'main workflow'):
                    stage.publish(CLI, TAG_CLI, 55, 'a' * 64)

    def test_verify_images_rejects_changed_digest(self):
        release = {'tag': TAG_CLI, 'images': [{'repository': 'ghcr.io/' + CLI, 'digest': DIGEST}]}
        with patch.object(stage, 'command', return_value='{"digest": "' + DIGEST + '"}'):
            stage.verify_images(release)
        with patch.object(stage, 'command', return_value='{"digest": "sha256:' + '0' * 64 + '"}'):
            with self.assertRaisesRegex(ValueError, 'image version tag changed'):
                stage.verify_images(release)


if __name__ == '__main__':
    unittest.main()
