# Contributing to OpenStor CLI

[Documentation index](docs/README.md) · [Development](docs/development.md)

English is the canonical language for code, comments, tests, documentation, and commits. Preserve copyright headers, LICENSE, NOTICE, CREDITS, and historical attribution.

Before opening a change:

1. Build and test with Go `1.27.5`: `go build ./...`, `go test ./...`, `go vet ./...`, and `node buildscripts/test-console-web.js`.
2. Run Python checks: `python3 buildscripts/test-maintenance.py`, `test_console_*.py`, and `test_release_*.py` discovery, plus `python3 buildscripts/verify-release-boundaries.py`.
3. Run formatting (`gofmt`) and `git diff --check`.
4. Do not add deprecated features, compatibility aliases, legacy prefixes, migration/import paths, or wrappers. Keep removed features absent from CLI, Console UI, i18n, tests, docs, CI, and release scripts.
5. Keep direct OpenStor dependencies on `github.com/openstor/...`; do not add local `replace` directives or retired module imports.

Report security issues privately through [SECURITY.md](SECURITY.md). Maintainers coordinate releases under [docs/releasing.md](docs/releasing.md); do not push tags, publish releases/containers, or make repositories public without explicit approval.
