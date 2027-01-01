#!/usr/bin/env python3
"""Validate the OpenStor CLI draft release and publish it unchanged."""
import argparse
import datetime
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile
import zipfile

CLI_REPOSITORY = 'openstor/openstor-cli'
CLI_TARGETS = ['linux-amd64', 'linux-arm64', 'darwin-arm64', 'windows-amd64']

PROMOTION_SPEC = importlib.util.spec_from_file_location(
    'cli_release_promotion', Path(__file__).with_name('release-promotion.py'))
promotion = importlib.util.module_from_spec(PROMOTION_SPEC)
PROMOTION_SPEC.loader.exec_module(promotion)


def require(ok, message):
    if not ok:
        raise ValueError(message)


def sha256(path):
    with Path(path).open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def tag_valid(tag):
    require(isinstance(tag, str) and re.fullmatch(
        r'RELEASE\.[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}-[0-9]{2}-[0-9]{2}Z', tag), 'invalid timestamp tag')
    datetime.datetime.strptime(tag, 'RELEASE.%Y-%m-%dT%H-%M-%SZ')


def hash_valid(value):
    return isinstance(value, str) and re.fullmatch(r'[0-9a-f]{64}', value) is not None


def asset_names(repository, tag):
    tag_valid(tag)
    require(repository == CLI_REPOSITORY, 'unsupported repository')
    return {f'openstor-cli-{tag}-{target}.' + ('zip' if target.startswith('windows') else 'tar.gz')
            for target in CLI_TARGETS} | {'checksums.txt', 'release-manifest.json'}


def inventory(directory, repository, tag, require_images=True):
    """No symlinks, extra files, duplicate checksums, or partially checked assets."""
    directory = Path(directory)
    expected = asset_names(repository, tag)
    files = list(directory.iterdir())
    require({p.name for p in files} == expected and
            all(p.is_file() and not p.is_symlink() for p in files), 'incomplete or unexpected candidate assets')
    values = {}
    for line in (directory / 'checksums.txt').read_text().splitlines():
        parts = line.split(maxsplit=1)
        require(len(parts) == 2 and hash_valid(parts[0]), 'invalid checksum line')
        name = parts[1].lstrip('*')
        require(name in expected and name != 'checksums.txt' and name not in values, 'unsafe or duplicate checksum name')
        values[name] = parts[0]
    require(set(values) == expected - {'checksums.txt'}, 'checksum does not cover every candidate asset')
    actual = {name: sha256(directory / name) for name in sorted(expected)}
    require(all(actual[name] == value for name, value in values.items()), 'candidate checksum mismatch')
    manifest = json.loads((directory / 'release-manifest.json').read_text())
    source = manifest.get('source_commit')
    require(type(manifest.get('schema_version')) is int and manifest['schema_version'] == 1 and
            manifest.get('release_tag') == tag and
            isinstance(source, str) and re.fullmatch('[0-9a-f]{40}', source), 'candidate manifest identity mismatch')
    promotion.validate_archive_manifest(tag, manifest, source)
    rows = manifest.get('assets', [])
    require(len(rows) == len(CLI_TARGETS) and {r.get('name') for r in rows} == expected - {'checksums.txt', 'release-manifest.json'} and
            {r.get('target') for r in rows} == {t.replace('-', '/', 1) for t in CLI_TARGETS} and
            all(r.get('sha256') == actual.get(r.get('name')) and r.get('name') ==
                f'openstor-cli-{tag}-' + r['target'].replace('/', '-') + ('.zip' if r['target'].startswith('windows/') else '.tar.gz')
                for r in rows), 'archive manifest mismatch')
    images = manifest.get('images', [])
    require(isinstance(images, list) and (len(images) == 1 or (not require_images and not images)),
            'candidate image identity must contain exactly one GHCR image')
    if images:
        row = images[0]
        require(isinstance(row, dict), 'invalid candidate image')
        name, digest = row.get('repository'), row.get('digest')
        require(name == 'ghcr.io/' + repository and isinstance(digest, str) and re.fullmatch(r'sha256:[0-9a-f]{64}', digest), 'invalid candidate image')
    return {'repository': repository, 'tag': tag, 'sourceSHA': source, 'assets': actual, 'images': images}


def command(args, binary=False, write=False):
    env = dict(os.environ)
    if args[0] != 'gh':
        env.pop('GH_TOKEN', None)
        env.pop('GITHUB_TOKEN', None)
    result = subprocess.run(args, capture_output=True, text=not binary, check=False, env=env)
    require(result.returncode == 0, 'external verification command failed: ' + args[0])
    return result.stdout


def api(path):
    return json.loads(command(['gh', 'api', path]))


def release_metadata(repository, tag, draft=True):
    """Find a unique draft by collection/ID; GitHub's tag endpoint is published-only."""
    tag_valid(tag)
    require(repository == CLI_REPOSITORY, 'unsupported repository')
    if draft is False:
        release = api(f'repos/{repository}/releases/tags/{tag}')
    else:
        matches = []
        page = 1
        while True:
            rows = api(f'repos/{repository}/releases?per_page=100&page={page}')
            require(isinstance(rows, list) and len(rows) <= 100 and
                    all(isinstance(row, dict) for row in rows), 'invalid release listing')
            matches.extend(row for row in rows if row.get('tag_name') == tag)
            require(len(matches) <= 1, 'expected one official release for tag')
            if len(rows) < 100:
                break
            page += 1
        require(len(matches) == 1, 'expected one official release for tag; verify that the stable draft exists')
        selected = matches[0]
        release_id = selected.get('id')
        require(type(release_id) is int and release_id > 0, 'invalid official release ID')
        require(selected.get('prerelease') is False and type(selected.get('draft')) is bool and
                (draft is None or selected['draft'] is draft), 'unexpected release publication state')
        release = api(f'repos/{repository}/releases/{release_id}')
        require(isinstance(release, dict) and type(release.get('id')) is int and
                all(release.get(field) == selected.get(field) for field in
                    ('id', 'tag_name', 'draft', 'prerelease')), 'release identity changed during lookup')
    require(isinstance(release, dict) and release.get('tag_name') == tag and
            release.get('prerelease') is False and type(release.get('draft')) is bool and
            (draft is None or release.get('draft') is draft), 'unexpected release publication state')
    return release


def snapshot(repository, tag, destination, draft=True):
    """Download every official asset and verify metadata digests independently."""
    release = release_metadata(repository, tag, draft)
    names = asset_names(repository, tag)
    assets = release.get('assets', [])
    require(len(assets) == len(names) and {r.get('name') for r in assets} == names, 'unexpected official release assets')
    destination = Path(destination)
    destination.mkdir(parents=True, exist_ok=False)
    command(['gh', 'release', 'download', tag, '--repo', repository, '--dir', str(destination)])
    result = inventory(destination, repository, tag)
    for row in assets:
        require(row.get('state') == 'uploaded' and row.get('digest') == 'sha256:' + result['assets'][row['name']],
                'official asset digest mismatch')
    # Resolve annotated as well as lightweight tags independently of the manifest.
    ref = api(f'repos/{repository}/git/ref/tags/{tag}')['object']
    seen = set()
    while ref.get('type') == 'tag':
        require(ref['sha'] not in seen, 'tag cycle')
        seen.add(ref['sha'])
        ref = api(f'repos/{repository}/git/tags/{ref["sha"]}')['object']
    require(ref.get('type') == 'commit' and ref.get('sha') == result['sourceSHA'], 'remote tag differs from candidate source')
    result.update(releaseID=release['id'], releaseNotesSHA256=hashlib.sha256((release.get('body') or '').encode()).hexdigest())
    return result


def verify_images(release):
    images = release.get('images', [])
    require(len(images) == 1, 'candidate must contain exactly one GHCR image')
    for row in images:
        actual = json.loads(command(['docker', 'buildx', 'imagetools', 'inspect',
                                    row['repository'] + ':' + release['tag'], '--format', '{{json .Manifest}}']))
        require(actual.get('digest') == row['digest'], 'candidate image version tag changed')


def packaged_hashes(directory, repository, tag):
    """Publication checks actual archived program bytes, not report labels."""
    directory = Path(directory)
    require(repository == CLI_REPOSITORY, 'unsupported repository')
    stem = f'openstor-cli-{tag}-linux-amd64'
    with tarfile.open(directory / (stem + '.tar.gz'), 'r:gz') as data:
        rows = data.getmembers()
        found = [r for r in rows if r.name == stem + '/openstor-cli']
        require(len(found) == 1 and found[0].isfile() and 0 < found[0].size < 256_000_000, 'unsafe or missing packaged program')
        with data.extractfile(found[0]) as stream:
            return {'cli': hashlib.file_digest(stream, 'sha256').hexdigest()}


def publish(repository, tag):
    require(os.environ.get('GITHUB_REF') == 'refs/heads/main' and
            os.environ.get('GITHUB_REPOSITORY') == repository and repository == CLI_REPOSITORY,
            'publication requires the repository main workflow')
    tag_valid(tag)
    with tempfile.TemporaryDirectory(prefix='verified-release-publication-') as temp:
        root = Path(temp)
        current = snapshot(repository, tag, root / 'current')
        require(current.get('tag') == tag, 'requested tag differs from the accepted draft')
        verify_images(current)
        packaged_hashes(root / 'current', repository, tag)
        # Fail closed if the tag/body/assets changed while image checks ran.
        final = snapshot(repository, tag, root / 'rechecked')
        require(final == current, 'draft changed during publication verification')
        command(['gh', 'release', 'edit', tag, '--repo', repository, '--draft=false', '--latest=false'], write=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='operation', required=True)
    publication = sub.add_parser('publish')
    publication.add_argument('--repository', choices=[CLI_REPOSITORY], required=True)
    publication.add_argument('--tag', required=True)
    args = parser.parse_args()
    try:
        publish(args.repository, args.tag)
    except (ValueError, KeyError, TypeError, OSError, subprocess.SubprocessError) as error:
        print('Publication refused: ' + str(error), file=__import__('sys').stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
