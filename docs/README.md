# OpenStor CLI documentation

[简体中文](zh_CN/README.md) · [Project overview](../README.md)

English is the canonical language for current engineering and user documentation.

## Getting started

1. [Install or upgrade OpenStor CLI](installation.md): release archives, checksums, containers, platform builds, and source builds.
2. [Try OpenStor CLI with a local server](quickstart.md): start an OpenStor server, configure an alias, and verify S3 and management operations.
3. [Run in a container](containers.md): configuration mounts, endpoints, and digest pinning.
4. [Configure endpoints and TLS](configuration.md): aliases, environment variables, independent management endpoints, and trust.
5. [Transfer and synchronize data](usage.md): local files, S3 objects, mirroring, watching, and automation.

## Operation and support

- [Command reference](commands.md): retained command families and flags.
- [OpenStor administration](administration.md): identities, policies, service accounts, replication/ILM, and diagnostics.
- [Local Web console](console.md): local, native IAM, and OIDC sessions; explicit write/share enablement; settings and ZIP tasks.
- [Packaged release acceptance](console-release-acceptance.md): current candidate profiles, registry image verification, and publication evidence.
- [Compatibility and validation](compatibility.md): pinned modules, launch targets, validation scope, and removed features.
- [Troubleshooting](troubleshooting.md): configuration, authentication, TLS, endpoints, and streaming.
- [Security](../SECURITY.md): credentials, trust, and private vulnerability reporting.
- [Release notes](../RELEASE_NOTES.md) and [published releases](https://github.com/openstor/openstor-cli/releases).

## Development and maintenance

- [Contributing](../CONTRIBUTING.md), [development and testing](development.md), and the [code of conduct](../code_of_conduct.md).
- [Maintainer workflow](MAINTAINERS.md) and [release publication](releasing.md).
- [Documentation maintenance](documentation.md).
- [Terminology and repository scope](../CONFLICT.md).
- [Internal notification fork](../internal/notify/README.md).
- Machine-readable [compatibility manifest](compatibility.json).

## Related projects

- [OpenStor](https://github.com/openstor/openstor): storage server, deployment, and server documentation.
- [OpenStor SDK](https://github.com/openstor/openstor-sdk): independent Go S3 SDK (`/v8`).

## Historical records

These files retain their original source ranges, limitations, and results. They are not current installation or operation instructions.

- `console-*`, `console-parallel-plans/`, `console-features-evidence/`, `reviews/`, `releases/`, `evidence/`, `openstor-cli-phase-*`, `lifecycle-transition*`, and `console-keycloak-*` records.
