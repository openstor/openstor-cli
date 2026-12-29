# Release process

[Documentation index](README.md) · [Development](development.md) · [Console acceptance](console-release-acceptance.md)

Releases use immutable UTC timestamp tags: `RELEASE.YYYY-MM-DDTHH-MM-SSZ`.

GitHub release titles and release-note version references use the exact timestamp tag; do not use SemVer or product version labels such as `v1.0.0`. Generate the tag at release time instead of asking for a version number.

## Boundaries

- `prepare-release-tag.py` validates source and creates a tag, then dispatches the draft workflow.
- `.github/workflows/release.yml` builds launch-target archives with `build-release.py`, verifies checksums and licenses, prepares an image context with `release-images.py`, builds and verifies fixed-version OCI images for `linux/amd64` and `linux/arm64`, and uploads a stable draft release.
- `.github/workflows/publish-release.yml` requires a successful manual `console-release-acceptance.yml` run and independently reviewed acceptance attestation SHA-256; `release-stage.py publish` validates and publishes the unchanged draft without rebuilding.
- `.github/workflows/promote-release.yml` verifies immutable version image digests before updating `latest` aliases and the GitHub latest release.
- No workflow may silently rebuild, edit assets, or publish without the explicit acceptance inputs. Draft, publish, and promotion share the `openstor-cli-stable-promotion` lock; publication requires main and repository permissions.

## Artifacts

`build-release.py` builds four launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, and `windows/amd64`. Archives are named `openstor-cli-<tag>-<os>-<arch>.tar.gz` (`.zip` for Windows) and contain `openstor-cli`, `openstor-console`, `LICENSE`, `NOTICE`, `CREDITS`, `licenses/notify-LICENSE`, `README.md`, `README_zh_CN.md`, and `docs/compatibility.json`. `checksums.txt` covers the four archives and `release-manifest.json`.

Container images use entrypoint `openstor-cli`, include `/usr/bin/openstor-console`, and carry OCI labels for OpenStor CLI, source, version, revision, and `Apache-2.0 AND MIT` licenses. The Docker Hub repository name is `openstor-cli` when configured; GHCR remains primary.

## Manual publication

Choose a tag that passed `go.yml` and `codeql.yml` on the exact source commit. Run `console-release-acceptance.yml` for the prepared CLI and OpenStor server drafts, review its acceptance evidence, then dispatch `publish-release.yml` with the run ID and acceptance SHA-256. Publishing is an explicit human action; do not publish, push tags, or make repositories public without authorization.

See [packaged acceptance](console-release-acceptance.md) for profiles and validation limits.
