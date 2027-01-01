# Release process

[Documentation index](README.md) · [Development](development.md)

Releases use immutable UTC timestamp tags: `RELEASE.YYYY-MM-DDTHH-MM-SSZ`.

GitHub release titles and release-note version references use the exact timestamp tag; do not use SemVer or product version labels such as `v1.0.0`. Generate the tag at release time instead of asking for a version number. SDK and kits are internal libraries without independent release tags or artifacts; at release time update their `go.mod` pins to the selected validated commits with `go get <module>@<commit-sha>`, run the suite, commit `go.mod`/`go.sum`, and record both tested commits in `release-manifest.json` and release evidence.

## Boundaries

- Update `github.com/openstor/openstor-sdk/v8` and `github.com/openstor/openstor-kits` pins to the selected validated commits with `go get <module>@<commit-sha>`, verify `go.mod`/`go.sum` with `GOWORK=off` and a fresh empty `GOMODCACHE`, run the suite, and commit the pin update with the recorded tested commits in `docs/compatibility.json` and release evidence.
- `prepare-release-tag.py` validates source and creates a tag, then dispatches the draft workflow.
- `.github/workflows/release.yml` builds launch-target archives with `build-release.py`, verifies checksums and licenses, prepares an image context with `release-images.py`, builds and verifies fixed-version OCI images for `linux/amd64` and `linux/arm64`, and uploads a stable draft release.
- `.github/workflows/publish-release.yml` validates the stable draft's manifest, checksums, and immutable image digest with `release-stage.py publish`, then publishes the unchanged CLI draft without rebuilding.
- `.github/workflows/promote-release.yml` verifies immutable version image digests before updating `latest` aliases and the GitHub latest release.
- The OpenStor CLI release flow covers only the CLI application archives and images. Draft, publish, and promotion share the `openstor-cli-stable-promotion` lock; publication requires main and repository permissions.

## Artifacts

`build-release.py` builds four launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, and `windows/amd64`. Archives are named `openstor-cli-<tag>-<os>-<arch>.tar.gz` (`.zip` for Windows) and contain `openstor-cli`, `LICENSE`, `NOTICE`, `CREDITS`, `licenses/notify-LICENSE`, `README.md`, `README_zh_CN.md`, and `docs/compatibility.json`. `checksums.txt` covers the four archives and `release-manifest.json`.

Container images use entrypoint `openstor-cli` and carry OCI labels for OpenStor CLI, source, version, revision, and `Apache-2.0 AND MIT` licenses. Images are published only to GHCR (`ghcr.io/openstor/openstor-cli`).

## Manual publication

Choose a tag that passed `go.yml` and `codeql.yml` on the exact source commit. Review the prepared CLI draft and dispatch `publish-release.yml` with the tag. Publishing is an explicit human action; do not publish, push tags, or make repositories public without authorization.
