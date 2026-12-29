"""Guard the draft, publication and manual promotion boundaries.

These checks use the repository's block mapping style and only the standard
library, so the release boundary suite also runs without a YAML dependency.
"""
from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[1]


def section(text, key, indent=0):
    lines = text.splitlines()
    start = next((index for index, line in enumerate(lines)
                  if re.fullmatch(' ' * indent + re.escape(key) + r':\s*(?:#.*)?', line)), None)
    if start is None:
        return ''
    end = start + 1
    while end < len(lines):
        line = lines[end]
        if line.strip() and not line.lstrip().startswith('#') and len(line) - len(line.lstrip()) <= indent:
            break
        end += 1
    return '\n'.join(lines[start + 1:end])


def mapping_keys(text, indent):
    return re.findall(r'^' + ' ' * indent + r'([A-Za-z_][A-Za-z0-9_-]*):', text, re.MULTILINE)


def steps(text, job):
    body = section(section(section(text, 'jobs'), job, 2), 'steps', 4)
    return ['        ' + part for part in re.split(r'^      - ', body, flags=re.MULTILINE)[1:]]


def step_field(step, name):
    match = re.search(r'^        ' + re.escape(name) + r':\s*(.*)$', step, re.MULTILINE)
    return match.group(1).strip() if match else ''


def step_run(step):
    value = step_field(step, 'run')
    if value not in ('|', '>'):
        return value
    lines = step.splitlines()
    start = next(index for index, line in enumerate(lines) if re.match(r'^        run:', line))
    command = []
    for line in lines[start + 1:]:
        if line.strip() and len(line) - len(line.lstrip()) <= 8:
            break
        command.append(line[10:])
    return '\n'.join(command)


def boundary_errors(workflows):
    errors = []
    draft, publish, promote = [workflows[name] for name in ('release.yml', 'publish-release.yml', 'promote-release.yml')]
    if set(mapping_keys(section(draft, 'on'), 2)) != {'push', 'workflow_dispatch'}:
        errors.append('draft build must retain tag push and manual dispatch')
    if "tags: ['RELEASE.*']" not in section(section(draft, 'on'), 'push', 2):
        errors.append('draft build must restrict pushes to timestamp tags')
    for name, text in (('publication', publish), ('promotion', promote)):
        if mapping_keys(section(text, 'on'), 2) != ['workflow_dispatch']:
            errors.append(name + ' must be manual only')
    for name, text in workflows.items():
        if re.search(r'^\s*uses:\s*.*promote-release\.yml', text, re.MULTILINE):
            errors.append('automatic promotion caller: ' + name)
    for pattern in (r'gh\s+release\s+edit', r'release-stage\.py\s+publish', r'promote_latest',
                    r'--draft=false', r'(?<![A-Za-z]):latest\b'):
        if re.search(pattern, draft):
            errors.append('draft build may not publish or promote')
            break
    if not re.search(r'gh\s+release\s+create[^\n]*--draft\b[^\n]*--latest=false', draft):
        errors.append('draft creation must remain stable draft without latest')
    if '.draft == true and .[0].prerelease == false' not in draft:
        errors.append('existing upload target must be a stable draft')
    if 'gh release download "$RELEASE_TAG"' not in draft or 'for asset in "$RUNNER_TEMP/cli-release/"*; do cmp' not in draft:
        errors.append('draft bytes must be downloaded and verified')
    if set(mapping_keys(section(draft, 'jobs'), 2)) != {'release'}:
        errors.append('draft build may not have a second publication job')
    inputs = section(section(section(publish, 'on'), 'workflow_dispatch', 2), 'inputs', 4)
    if set(mapping_keys(inputs, 6)) != {'tag', 'acceptance_run_id', 'attestation_sha256'}:
        errors.append('publication must require tag and triple acceptance identity inputs')
    for name in ('tag', 'acceptance_run_id', 'attestation_sha256'):
        field = section(inputs, name, 6)
        if not re.search(r'^\s+required:\s*true$', field, re.MULTILINE) or not re.search(r'^\s+type:\s*string$', field, re.MULTILINE):
            errors.append('publication input must be a required string: ' + name)
    gate = 'run: test "$GITHUB_REF" = refs/heads/main'
    if gate not in publish or publish.index(gate) > publish.index('uses: actions/checkout@'):
        errors.append('publication must refuse non-main before checkout')
    checkouts = [step for step in steps(publish, 'publish')
                 if step_field(step, 'uses').startswith('actions/checkout@')]
    if len(checkouts) != 1:
        errors.append('publication helper must use one exact dispatched main commit checkout')
    else:
        checkout = section(checkouts[0], 'with', 8)
        if (not re.search(r'^          ref: \$\{\{ github\.sha \}\}$', checkout, re.MULTILINE) or
                re.search(r'^          repository:', checkout, re.MULTILINE)):
            errors.append('publication helper must use the exact dispatched main commit')
    command = ('python3 buildscripts/release-stage.py publish',
               '--repository "$GITHUB_REPOSITORY" --tag "$RELEASE_TAG"',
               '--acceptance-run-id "$ACCEPTANCE_RUN_ID"',
               '--attestation-sha256 "$ATTESTATION_SHA256"')
    if not all(part in publish for part in command):
        errors.append('publication must delegate the tag and acceptance identity to the verifier')
    if 'RELEASE_ACCEPTANCE_TOKEN: ${{ secrets.RELEASE_ACCEPTANCE_TOKEN }}' not in publish:
        errors.append('publication must use the cross-repository acceptance token')
    if 'CONSOLE_RELEASE_TOKEN' in publish or 'console-release-acceptance' in publish:
        errors.append('publication must not require the deleted console pair gate')
    if set(mapping_keys(section(publish, 'jobs'), 2)) != {'publish'}:
        errors.append('publication must have only the draft publication job')
    for pattern in (r'go\s+build', r'build-release\.py', r'build-push-action', r'gh\s+release\s+(?:create|upload|edit)',
                    r'git\s+(?:tag|push)', r'imagetools\s+create', r'--latest\b', r'promote_latest'):
        if re.search(pattern, publish):
            errors.append('publication may not rebuild, upload or change latest')
            break
    publish_job = section(section(publish, 'jobs'), 'publish', 2)
    permission = section(publish_job, 'permissions', 4)
    for name, value in (('contents', 'write'), ('actions', 'read'), ('packages', 'read')):
        if not re.search(r'^\s+' + name + r':\s*' + value + '$', permission, re.MULTILINE):
            errors.append('publication permission mismatch: ' + name)
    if re.search(r'^\s+packages:\s*write$', publish, re.MULTILINE):
        errors.append('publication must not write registry packages')
    for name, text in (('draft', draft), ('publication', publish), ('promotion', promote)):
        if 'group: openstor-cli-stable-promotion' not in text or 'queue: max' not in text:
            errors.append(name + ' must share the publication and promotion lock')
    verify = 'Verify all immutable version tags before changing any aliases'
    aliases = 'Promote the recorded digests and then the GitHub latest release'
    if verify not in promote or aliases not in promote or promote.index(verify) > promote.index(aliases):
        errors.append('promotion must verify all version digests before aliases')
    return errors


class ReleaseWorkflowBoundaryTests(unittest.TestCase):
    def setUp(self):
        self.workflows = {path.name: path.read_text() for path in (ROOT / '.github/workflows').glob('*.yml')}

    def reject_change(self, name, before, after, message):
        self.assertIn(before, self.workflows[name])
        self.workflows[name] = self.workflows[name].replace(before, after, 1)
        self.assertTrue(any(message in error for error in boundary_errors(self.workflows)), boundary_errors(self.workflows))

    def test_repository_keeps_three_distinct_release_boundaries(self):
        self.assertEqual(boundary_errors(self.workflows), [])

    def test_workflow_set_is_minimal(self):
        self.assertEqual(set(self.workflows), {
            'canary.yml', 'codeql.yml', 'go.yml', 'prepare-release.yml',
            'promote-release.yml', 'publish-release.yml', 'release.yml',
        })

    def test_draft_cannot_automatically_become_public(self):
        original = self.workflows['release.yml']
        self.reject_change('release.yml', '--verify-tag --draft', '--verify-tag --draft=false', 'draft')
        self.workflows['release.yml'] = original
        self.workflows['release.yml'] += '\n          gh release edit "$RELEASE_TAG" --draft=false\n'
        self.assertIn('draft build may not publish or promote', boundary_errors(self.workflows))

    def test_draft_cannot_hide_a_second_publication_job(self):
        self.workflows['release.yml'] += '\n  publish:\n    runs-on: ubuntu-latest\n'
        self.assertIn('draft build may not have a second publication job', boundary_errors(self.workflows))

    def test_draft_requires_downloaded_bytes_before_acceptance(self):
        self.reject_change('release.yml', 'for asset in "$RUNNER_TEMP/cli-release/"*; do cmp',
                           'for asset in "$RUNNER_TEMP/cli-release/"*; do echo', 'downloaded and verified')

    def test_publication_and_promotion_reject_automatic_triggers(self):
        for name in ('publish-release.yml', 'promote-release.yml'):
            with self.subTest(name=name):
                original = self.workflows[name]
                self.reject_change(name, 'on:\n', 'on:\n  push:\n    branches: [main]\n', 'manual only')
                self.workflows[name] = original

    def test_reusable_promotion_caller_is_rejected_anywhere(self):
        self.workflows['unexpected.yml'] = 'jobs:\n  promote:\n    uses: ./.github/workflows/promote-release.yml\n'
        self.assertIn('automatic promotion caller: unexpected.yml', boundary_errors(self.workflows))

    def test_publication_rejects_missing_or_optional_tag_input(self):
        original = self.workflows['publish-release.yml']
        block = section(original, 'tag', 6)
        self.reject_change('publish-release.yml', block, block.replace('required: true', 'required: false'),
                           'required string: tag')
        self.workflows['publish-release.yml'] = original

    def test_non_main_publication_is_rejected_before_loading_helpers(self):
        self.reject_change('publish-release.yml', 'run: test "$GITHUB_REF" = refs/heads/main',
                           'run: true', 'refuse non-main')

    def test_publication_cannot_load_a_tag_controlled_helper(self):
        self.reject_change('publish-release.yml', 'ref: ${{ github.sha }}',
                           'ref: ${{ inputs.tag }}', 'exact dispatched main commit')

    def test_publication_cannot_follow_main_while_waiting_in_the_queue(self):
        self.reject_change('publish-release.yml', 'ref: ${{ github.sha }}',
                           'ref: main', 'exact dispatched main commit')

    def test_publication_cannot_replace_the_dispatch_source_with_another_checkout(self):
        self.workflows['publish-release.yml'] += ('\n      - uses: actions/checkout@v7.0.1\n'
                                                  '        with:\n          ref: main\n')
        self.assertIn('publication helper must use one exact dispatched main commit checkout',
                      boundary_errors(self.workflows))

    def test_publication_cannot_use_another_repositorys_helper(self):
        self.reject_change('publish-release.yml', '          ref: ${{ github.sha }}',
                           '          repository: untrusted/other\n          ref: ${{ github.sha }}',
                           'exact dispatched main commit')

    def test_publication_rejects_rebuild_asset_mutation_and_latest_updates(self):
        for command in ('go build .', 'python3 buildscripts/build-release.py TAG', 'git tag TAG',
                        'gh release upload TAG rebuilt.tar.gz', 'gh release edit TAG --latest',
                        'docker buildx imagetools create --tag repo:latest repo@sha256:hash'):
            with self.subTest(command=command):
                original = self.workflows['publish-release.yml']
                self.workflows['publish-release.yml'] += '\n          ' + command + '\n'
                self.assertIn('publication may not rebuild, upload or change latest', boundary_errors(self.workflows))
                self.workflows['publish-release.yml'] = original

    def test_publication_cannot_gain_registry_write_permission(self):
        self.reject_change('publish-release.yml', 'packages: read', 'packages: write', 'registry packages')

    def test_shared_lock_cannot_be_removed_from_any_stage(self):
        for name in ('release.yml', 'publish-release.yml', 'promote-release.yml'):
            with self.subTest(name=name):
                original = self.workflows[name]
                self.reject_change(name, 'group: openstor-cli-stable-promotion', 'group: unrelated', 'share the publication')
                self.workflows[name] = original


if __name__ == '__main__':
    unittest.main()
