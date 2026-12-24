# Development and testing

[Documentation index](README.md) · [Compatibility](compatibility.md) · [简体中文](zh_CN/development.md)

Use the Go version in `go.mod` (`1.27.5`), Git, Python 3, Node.js, and Make. CI and Make use `GOTOOLCHAIN=local`.

## Build

```sh
make build                 # ./openstor-cli
make build-console         # ./openstor-console
make crosscompile          # linux/amd64, linux/arm64, darwin/arm64, windows/amd64
```

Without Make:

```sh
GOTOOLCHAIN=local go build -trimpath -o openstor-cli .
GOTOOLCHAIN=local go build -trimpath -o openstor-console ./cmd/openstor-console
```

Committed `go.mod` files contain no local `replace` directives. Direct OpenStor dependencies use `github.com/openstor/openstor` and `github.com/openstor/openstor-sdk/v8`; the server module version is pinned in `go.mod` and `docs/compatibility.json` (schema version 2, launch targets, kits, framework, budgets).

## Checks

```sh
gofmt -w .
go vet ./...
go test ./...
node buildscripts/test-console-web.js
python3 buildscripts/test-maintenance.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_console_*.py' -v
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_release_*.py' -v
python3 buildscripts/verify-release-boundaries.py
```

Apply `gofmt` only to changed Go files; do not leave generated artifacts in the tree. Release boundary verification rejects removed identities, legacy runtime headers/env prefixes, direct retired modules, non-launch targets, and missing Docker entrypoints.

## Real-server integration

`buildscripts/test-core-integration.py` and the Console integration scripts require built `openstor-cli`, `openstor-console`, and an OpenStor server binary built from the module pinned in `go.mod`. They create disposable temporary servers and credentials; never point them at a user configuration.

```sh
python3 buildscripts/test-console-integration.py \
  --cli ./openstor-cli --console ./openstor-console --server ./openstor \
  --server-source "$(python3 -c 'import json; print(json.load(open("docs/compatibility.json"))["openstorSource"])')" \
  --writes --settings --features --version-copy --output /tmp/console.json

python3 buildscripts/test-real-protocol-ci.py \
  --cli ./openstor-cli --console ./openstor-console --server ./openstor \
  --server-source "$(python3 -c 'import json; print(json.load(open("docs/compatibility.json"))["openstorSource"])')" \
  --source-kind module-build --source-state clean --output /tmp/protocol.json
```

Historical `console-*`, `openstor-cli-phase-*`, and `reviews/` records are preserved but are not current setup steps. Current tests never download fixed historical releases or apply server compatibility patches.
