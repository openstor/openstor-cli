#!/usr/bin/env python3
"""Verify the OpenStor CLI release identity, dependencies and launch targets."""
import json
from pathlib import Path
import re
import sys

from check_budgets import budgets

PSEUDO_VERSION = re.compile(r'^v[0-9]+\.[0-9]+\.[0-9]+-(?:[0-9A-Za-z.-]+\.)?[0-9]{14}-[0-9a-f]{12}$')
FULL_COMMIT = re.compile(r'^[0-9a-f]{40}$')
FORBIDDEN_IDENTITIES = (
    r'OTTERIO_', r'/otterio/', r'X-Otterio', r'ar[n]?:otterio:', r'\.otterio\.sys',
    r'"OC_[A-Z0-9_]+"', r'"MC_[A-Z0-9_]+"', r'github\.com/soulteary/',
)

root = Path(__file__).resolve().parents[1]
files = [
    root / path for path in (
        'cmd/main.go', 'Makefile', 'Dockerfile', 'Dockerfile.dev',
        'Dockerfile.release', 'docker-buildx.sh', 'buildscripts/cross-compile.sh',
    ) if (root / path).is_file()
]
failures = []
for path in files:
    text = path.read_text(encoding='utf-8')
    if re.search(r'dl\.min(?:io)?\.io|subnet\.min\.io|minio/mc|inconshreveable/go-update', text):
        failures.append(f'{path.relative_to(root)} references a retired external channel')
for name in ('Dockerfile', 'Dockerfile.dev', 'Dockerfile.release'):
    path = root / name
    if not path.is_file() or 'ENTRYPOINT ["openstor-cli"]' not in path.read_text(encoding='utf-8'):
        failures.append(f'{name} does not run openstor-cli')
mod = (root / 'go.mod').read_text(encoding='utf-8')
if re.search(r'^replace\b', mod, re.M):
    failures.append('go.mod must not depend on development replacements')
support = json.loads((root / 'docs/compatibility.json').read_text(encoding='utf-8'))
if support.get('schemaVersion') != 2:
    failures.append('compatibility manifest schemaVersion must be 2')
if set(support.get('launchTargets', [])) != {'linux/amd64', 'linux/arm64', 'darwin/arm64', 'windows/amd64'}:
    failures.append('compatibility manifest must list only the four launch targets')
if any(key.startswith('otterio') or 'otterio' in key for key in support):
    failures.append('compatibility manifest retains legacy otterio keys')


def required_version(module):
    matches = re.findall(r'^\s*' + re.escape(module) + r'\s+(\S+)\s*(?://.*)?$', mod, re.M)
    return matches[0] if len(matches) == 1 else None


toolchain = re.search(r'^go\s+(\S+)\s*$', mod, re.M)
server_module = required_version('github.com/openstor/openstor')
if server_module is not None:
    failures.append('go.mod must not depend on the OpenStor server module')
sdk_module = 'github.com/openstor/openstor-sdk/v8'
if required_version(sdk_module) != support.get('openstorSDK') or not toolchain or toolchain.group(1) != support.get('goToolchain'):
    failures.append('compatibility manifest differs from the pinned dependencies')
storage_sdk = support.get('storageSDK', {})
if (storage_sdk.get('module') != sdk_module
        or required_version(storage_sdk.get('module', '')) != storage_sdk.get('version')
        or storage_sdk.get('version') != support.get('openstorSDK')):
    failures.append('storage SDK differs from the reviewed compatibility manifest')
if not PSEUDO_VERSION.fullmatch(str(storage_sdk.get('version', ''))):
    failures.append('storage SDK pin must be a Go commit pseudo-version')
if not FULL_COMMIT.fullmatch(str(storage_sdk.get('source', ''))):
    failures.append('compatibility manifest requires the full storage SDK source SHA')
elif PSEUDO_VERSION.fullmatch(str(storage_sdk.get('version', ''))) and not storage_sdk['source'].startswith(storage_sdk['version'][-12:]):
    failures.append('storage SDK source commit does not match the pinned pseudo-version')
kits = support.get('openstorKits', {})
if (not isinstance(kits, dict)
        or kits.get('module') != 'github.com/openstor/openstor-kits'
        or required_version(kits.get('module', '')) != kits.get('version')):
    failures.append('OpenStor kits differ from the reviewed compatibility manifest')
if not isinstance(kits, dict) or not FULL_COMMIT.fullmatch(str(kits.get('source', ''))):
    failures.append('compatibility manifest requires the full OpenStor kits source SHA')
elif PSEUDO_VERSION.fullmatch(str(kits.get('version', ''))) and not kits['source'].startswith(kits['version'][-12:]):
    failures.append('OpenStor kits source commit does not match the pinned pseudo-version')
framework = support.get('cliFramework', {})
if framework.get('module') != 'github.com/urfave/cli/v3' or required_version(framework.get('module', '')) != framework.get('version'):
    failures.append('CLI framework differs from the reviewed compatibility manifest')
if re.search(r'github\.com/(?:minio|soulteary)/', mod):
    failures.append('go.mod retains a retired direct module')
for path in root.rglob('*.go'):
    if '.git' in path.parts or path.name.endswith('_test.go'):
        continue
    text = path.read_text(encoding='utf-8')
    if re.search(r'"github\.com/(?:minio|soulteary)/(?:cli|minio-go|mc)[^"\s]*"', text):
        failures.append(f'{path.relative_to(root)} imports a retired module')
    for pattern in FORBIDDEN_IDENTITIES:
        if re.search(pattern, text):
            failures.append(f'{path.relative_to(root)} retains a legacy runtime identity')
            break
source = support.get('openstorSource', '')
if not re.fullmatch(r'[0-9a-f]{40}', source):
    failures.append('compatibility manifest requires the full OpenStor source SHA')
try:
    budgets()
except (ValueError, TypeError, KeyError) as error:
    failures.append('invalid compatibility budgets: ' + str(error))
script = (root / 'buildscripts/cross-compile.sh').read_text(encoding='utf-8')
targets = re.search(r'SUPPORTED_OSARCH="([^"]+)"', script).group(1).split()
if sorted(targets) != sorted(support['launchTargets']):
    failures.append('cross-compilation targets differ from the compatibility manifest')
if failures:
    print('\n'.join(failures), file=sys.stderr)
    sys.exit(1)
print('OpenStor CLI release boundaries verified')
