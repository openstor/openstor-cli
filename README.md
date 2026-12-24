<div align="center">

[![OpenStor CLI — OpenStor & S3 Command-Line Client](./.github/openstor-cli-banner.svg)](https://github.com/openstor/openstor-cli)

# OpenStor CLI

**OpenStor & S3 Command-Line Client** — _Copy. Sync. Manage._

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27.5%2B-00ADD8.svg?logo=go&logoColor=white)](./go.mod)
[![Go checks](https://github.com/openstor/openstor-cli/actions/workflows/go.yml/badge.svg)](https://github.com/openstor/openstor-cli/actions/workflows/go.yml)
[![Release](https://github.com/openstor/openstor-cli/actions/workflows/release.yml/badge.svg)](https://github.com/openstor/openstor-cli/actions/workflows/release.yml)

English · [简体中文](./README_zh_CN.md)

[Documentation](./docs/README.md) · [Releases](https://github.com/openstor/openstor-cli/releases) · [Contributing](./CONTRIBUTING.md)

</div>

OpenStor CLI is the command-line client for OpenStor, standard S3 storage and local filesystems. It provides the `openstor-cli` executable and the `openstor-console` local browser console.

> [!IMPORTANT]
> OpenStor CLI is an independent Apache-2.0 project derived from the upstream command-line codebase. It is **not** affiliated with or endorsed by any upstream project. Original copyright and attribution notices are retained; see [License and attribution](#license-and-attribution).

## Install

Download a release archive from [GitHub Releases](https://github.com/openstor/openstor-cli/releases), verify its SHA-256 checksum, and put `openstor-cli` (`openstor-cli.exe` on Windows) on your `PATH`. Release archives also contain `openstor-console` and the project licenses. The [installation guide](docs/installation.md) covers Linux, macOS, Windows, containers and source builds.

```sh
TAG=RELEASE.2026-12-24T00-00-00Z
docker run --rm "ghcr.io/openstor/openstor-cli:$TAG" --version
```

## Connect and transfer a file

Replace the example endpoints with your OpenStor deployment's S3 and management roots. This example uses local HTTP; use HTTPS across untrusted networks. `openstor-cli` prompts for credentials when they are omitted; configuring an alias does not create a server account.

```sh
openstor-cli --version
openstor-cli alias set store http://127.0.0.1:9000 \
  --api S3v4 --path on --admin-url http://127.0.0.1:9001
openstor-cli ls store
openstor-cli mb store/example
printf 'Hello from OpenStor\n' > hello.txt
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli admin info store
```

For a single-listener OpenStor deployment, omit `--admin-url`. S3 operations use SigV4 only. OpenStor administration uses Admin v3 endpoints under `/openstor/admin/v3/`; metrics use `/openstor/v2/metrics/cluster` and `/openstor/v2/metrics/node`.

## What OpenStor CLI provides

- Local and S3 data operations: `ls`, `cp`, `mv`, `rm`, `cat`, `find`, `stat`, `du`, `mirror`, and `watch` via `listen-notification`.
- S3 features: versioning, lifecycle and ILM, tags, retention, legal hold, replication, notifications, sharing, and local SSE-S3/SSE-C.
- OpenStor administration: server information, native IAM users/groups/policies, service accounts, configuration import/export, quotas, profiles, logs, traces, metrics configuration, service control, and bucket targets.
- Independent S3 and management endpoints, with independently configured management CA trust.
- `openstor-console`: a local Web console with bucket/object browsing, uploads/deletes, history, ZIP downloads, opt-in presigned sharing, bucket policy/versioning/lifecycle settings, native IAM and OIDC sessions, and self-secret rotation. Writes and sharing are disabled by default.

Removed features are not accepted by the client or server: SQL/S3 Select, SigV2, LDAP/STS LDAP, external KMS/SSE-KMS, OPA, Gateway, etcd/CoreDNS, Disk Cache, non-Webhook notification drivers, SUBNET, self-update, Admin v2, and old configuration/CLI migration paths. Invalid configuration and unknown commands fail explicitly.

## Configuration

Configuration is stored in `$HOME/.openstor-cli/config.json` on Unix and `%USERPROFILE%\openstor-cli\config.json` on Windows. `--config-dir` and `OPENSTOR_CLI_CONFIG_DIR` override that directory. Directories are created with mode `0700` and files with mode `0600` on POSIX systems.

CLI-specific environment variables use the `OPENSTOR_CLI_*` namespace only; there are no legacy prefixes or fallbacks. See [configuration](docs/configuration.md) for aliases, environment overrides, independent management endpoints, and TLS trust.

## Find the right guide

- [Install and upgrade](docs/installation.md), or [run in a container](docs/containers.md).
- [Try OpenStor CLI with a local server](docs/quickstart.md).
- [Configure endpoints and TLS](docs/configuration.md), [transfer and synchronize](docs/usage.md), or [look up commands](docs/commands.md).
- [Administer OpenStor](docs/administration.md) and [check compatibility](docs/compatibility.md).
- [Use the local Web console](docs/console.md) and [review packaged acceptance](docs/console-release-acceptance.md).
- [Troubleshoot problems](docs/troubleshooting.md) and [report vulnerabilities privately](SECURITY.md).
- [Build and test](docs/development.md), [contribute](CONTRIBUTING.md), or [prepare a release](docs/releasing.md).

The [documentation index](docs/README.md) also identifies preserved historical records.

## Build from source

Use Go `1.27.5`, Git, and Make:

```sh
git clone https://github.com/openstor/openstor-cli.git
cd openstor-cli
make build
./openstor-cli --help
```

The module path is `github.com/openstor/openstor-cli`. [Development](docs/development.md) explains checks, tests, and the pinned server dependency.

## License and attribution

OpenStor CLI is distributed under [Apache-2.0](LICENSE). Preserve [NOTICE](NOTICE), [CREDITS](CREDITS), and the [MIT license for the internal notification fork](internal/notify/LICENSE) when redistributing it. The [notification fork notes](internal/notify/README.md) explain that component's maintenance and packaging requirements.
