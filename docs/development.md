# Development and testing

[Documentation index](README.md) · [Compatibility](compatibility.md) · [简体中文](zh_CN/development.md)

Use the Go version in `go.mod` (`1.27.5`), Git, Python 3, and Make. CI and Make use `GOTOOLCHAIN=local`.

## Build

```sh
make build                 # ./openstor-cli
make crosscompile          # linux/amd64, linux/arm64, darwin/arm64, windows/amd64
```

Without Make:

```sh
GOTOOLCHAIN=local go build -trimpath -o openstor-cli .
```

Committed `go.mod` files contain no local `replace` directives. The CLI's direct OpenStor dependency is `github.com/openstor/openstor-sdk/v8` with `github.com/openstor/openstor-kits` pinned; it does not require `github.com/openstor/openstor`. Both libraries are internal and have no independent release tags or artifacts; pin updates use `go get <module>@<commit-sha>` so Go writes the pseudo-version and `go.sum` checksums. Verify pins with `GOWORK=off` and a fresh empty `GOMODCACHE` against the public module proxy. `docs/compatibility.json` (schema version 2) records the SDK and kits pinned versions and source commits, launch targets, framework, and budgets, plus the compatible OpenStor server source commit used only for integration evidence.

## Checks

```sh
gofmt -w .
go vet ./...
go test ./...
python3 buildscripts/test-maintenance.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_release_*.py' -v
python3 buildscripts/verify-release-boundaries.py
```

Apply `gofmt` only to changed Go files; do not leave generated artifacts in the tree. Release boundary verification rejects removed identities, legacy runtime headers/env prefixes, direct retired modules, server-module requirements, non-launch targets, and missing Docker entrypoints.

## Real-server integration

`buildscripts/test-core-integration.py` requires built `openstor-cli` and an OpenStor server binary built from an explicit checkout of the compatible server source commit in `docs/compatibility.json`. It creates disposable temporary servers and credentials; never point it at a user configuration.

```sh
python3 buildscripts/test-core-integration.py \
  --oc ./openstor-cli --openstor ./openstor \
  --extended --stability --report /tmp/core-integration.json
```

Historical `openstor-cli-phase-*` and `releases/2026-10-07-release-review.md` records are preserved but are not current setup steps. Current tests never download fixed historical releases or apply server compatibility patches.
