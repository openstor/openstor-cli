"""Draft inventory and publication boundaries for OpenStor CLI."""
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
TAG_CLI = 'RELEASE.2026-12-24T00-00-01Z'
CLI_SOURCE = 'a' * 40
DIGEST = 'sha256:' + 'c' * 64
SUPPORT = json.loads((ROOT / 'docs' / 'compatibility.json').read_text())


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
        else:
            path = directory / (stem + '.tar.gz')
            with tarfile.open(path, 'w:gz') as data:
                row = tarfile.TarInfo(stem + '/openstor-cli')
                row.size, row.mode = len(b'CLI'), 0o755
                data.addfile(row, io.BytesIO(b'CLI'))
        assets.append({'name': path.name, 'target': target.replace('-', '/', 1), 'sha256': sha(path.read_bytes())})
    manifest = {'schema_version': 1, 'release_tag': tag, 'source_commit': source,
                'go_toolchain': SUPPORT['goToolchain'], 'openstor_sdk': SUPPORT['openstorSDK'],
                'openstor_source': SUPPORT['openstorSource'],
                'storage_sdk': dict(SUPPORT['storageSDK']), 'openstor_kits': dict(SUPPORT['openstorKits']),
                'assets': assets,
                'images': images if images is not None else [{'repository': 'ghcr.io/' + CLI, 'digest': DIGEST}]}
    (directory / 'release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    refresh_cli_checksums(directory)


class InventoryTests(unittest.TestCase):
    def test_asset_names_use_openstor_cli_archives_and_launch_targets(self):
        names = stage.asset_names(CLI, TAG_CLI)
        self.assertIn(f'openstor-cli-{TAG_CLI}-linux-amd64.tar.gz', names)
        self.assertIn(f'openstor-cli-{TAG_CLI}-windows-amd64.zip', names)
        self.assertEqual(len([name for name in names if name.endswith(('.tar.gz', '.zip'))]), 4)
        self.assertEqual({'checksums.txt', 'release-manifest.json'} - names, set())
        with self.assertRaisesRegex(ValueError, 'unsupported repository'):
            stage.asset_names('openstor/openstor', TAG_CLI)

    def test_cli_inventory_accepts_valid_assets(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            write_cli_release(root / 'cli')
            cli = stage.inventory(root / 'cli', CLI, TAG_CLI)
            self.assertEqual(cli['sourceSHA'], CLI_SOURCE)
            self.assertEqual(set(cli['assets']), stage.asset_names(CLI, TAG_CLI))
            write_cli_release(root / 'no-images', images=[])
            with self.assertRaisesRegex(ValueError, 'image identity'):
                stage.inventory(root / 'no-images', CLI, TAG_CLI)

    def test_inventory_rejects_missing_malformed_and_mismatched_dependency_evidence(self):
        cases = []
        for field in ('go_toolchain', 'openstor_sdk', 'openstor_source', 'storage_sdk', 'openstor_kits'):
            cases.append(('missing ' + field, field, None))
        cases.extend([
            ('malformed OpenStor source', 'openstor_source', 'short'),
            ('wrong SDK module', 'storage_sdk', dict(SUPPORT['storageSDK'], module='example.invalid/sdk')),
            ('short SDK commit', 'storage_sdk', dict(SUPPORT['storageSDK'], source='a' * 39)),
            ('mismatched SDK pseudo-version', 'storage_sdk',
             dict(SUPPORT['storageSDK'], source='a' * 40)),
            ('mismatched openstor_sdk version', 'openstor_sdk', 'v8.0.0'),
            ('wrong kits module', 'openstor_kits', dict(SUPPORT['openstorKits'], module='example.invalid/kits')),
            ('mismatched kits pseudo-version', 'openstor_kits',
             dict(SUPPORT['openstorKits'], source='a' * 40)),
        ])
        for name, field, value in cases:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as temporary:
                root = Path(temporary)
                write_cli_release(root / 'cli')
                manifest_path = root / 'cli' / 'release-manifest.json'
                manifest = json.loads(manifest_path.read_text())
                if value is None:
                    del manifest[field]
                else:
                    manifest[field] = value
                manifest_path.write_text(json.dumps(manifest))
                refresh_cli_checksums(root / 'cli')
                with self.assertRaises(ValueError):
                    stage.inventory(root / 'cli', CLI, TAG_CLI)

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
            self.assertEqual(hashes, {'cli': sha(b'CLI')})
            with self.assertRaisesRegex(ValueError, 'unsupported repository'):
                stage.packaged_hashes(root / 'cli', 'openstor/openstor', TAG_CLI)

    def test_command_token_isolation_for_non_gh_commands(self):
        captured = {}
        def run(args, **kwargs):
            captured['env'] = kwargs['env']
            return unittest.mock.Mock(returncode=0, stdout='{}')
        env = {'GH_TOKEN': 'original', 'PATH': os.environ.get('PATH', '')}
        with patch.dict(os.environ, env, clear=True), patch.object(stage.subprocess, 'run', side_effect=run):
            stage.command(['gh', 'api', 'repos/openstor/openstor-cli/releases/1'])
            self.assertEqual(captured['env']['GH_TOKEN'], 'original')
            stage.command(['python3', '-c', 'pass'])
            self.assertNotIn('GH_TOKEN', captured['env'])
            self.assertNotIn('GITHUB_TOKEN', captured['env'])


class PublicationTests(unittest.TestCase):
    def test_publish_verifies_exact_bytes_and_publishes_once_without_rebuilding(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            cli_dir = root / 'cli-fixture'
            write_cli_release(cli_dir)
            def snapshot(repository, tag, destination, draft=True):
                destination.mkdir(parents=True, exist_ok=True)
                for path in cli_dir.iterdir():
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
                 patch.object(stage, 'snapshot', side_effect=snapshot), \
                 patch.object(stage, 'command', side_effect=command):
                stage.publish(CLI, TAG_CLI)
            writes = [args for args, write in commands if write]
            self.assertEqual(writes, [['gh', 'release', 'edit', TAG_CLI, '--repo', CLI, '--draft=false', '--latest=false']])
            with patch.dict(os.environ, {'GITHUB_REF': 'refs/heads/pull', 'GITHUB_REPOSITORY': CLI}):
                with self.assertRaisesRegex(ValueError, 'main workflow'):
                    stage.publish(CLI, TAG_CLI)

    def test_verify_images_rejects_changed_digest(self):
        release = {'tag': TAG_CLI, 'images': [{'repository': 'ghcr.io/' + CLI, 'digest': DIGEST}]}
        with patch.object(stage, 'command', return_value='{"digest": "' + DIGEST + '"}'):
            stage.verify_images(release)
        with patch.object(stage, 'command', return_value='{"digest": "sha256:' + '0' * 64 + '"}'):
            with self.assertRaisesRegex(ValueError, 'image version tag changed'):
                stage.verify_images(release)


if __name__ == '__main__':
    unittest.main()
