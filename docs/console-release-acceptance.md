# Packaged release acceptance

[Documentation index](README.md) · [Console](console.md) · [Release process](releasing.md)

The manual `.github/workflows/console-release-acceptance.yml` workflow validates prepared stable drafts before either repository is published.

Inputs are `openstor_cli_tag` and `openstor_tag`. The workflow checks out the trusted main workflow commit, requires the explicit `CONSOLE_RELEASE_TOKEN` reader for cross-repository drafts, and runs `buildscripts/console_release_acceptance.py --download-drafts`.

The acceptance script:

1. Verifies both draft release inventories, checksums, manifests, source commits, and primary/mirror image identities using `release-stage.py`.
2. Extracts Linux amd64 `openstor-cli` and `openstor-console` plus the OpenStor server from release assets and verifies embedded VCS metadata, platform, and declared server dependency.
3. Runs current packaged profiles: `storage`, `settings`, `features-version-copy`, `native`, `relationship-iam`, and `real-protocol` against disposable real servers.
4. Verifies OCI registry images for both repositories on Linux amd64/arm64 by digest, including package byte equality and real S3/filesystem startup checks.
5. Re-fetches drafts to prove assets did not change, records report hashes and harness hashes, and writes `acceptance.json`.

Acceptance workflow permissions remain read-only. The workflow never publishes, edits releases, mutates tags, or downloads fixed historical releases. Publication uses `buildscripts/release-stage.py publish`, which independently verifies the successful main workflow run, artifact digest, trusted harness source at the workflow commit, evidence schema, draft bytes, tags, and registry digests before editing a draft to published state.
