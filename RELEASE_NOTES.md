# OpenStor CLI release notes

OpenStor CLI releases use immutable timestamp tags (`RELEASE.YYYY-MM-DDTHH-MM-SSZ`) and publish archives, checksums, release manifests, and fixed-version OCI images for Linux amd64/arm64.

## Current release line

- `openstor-cli` binary and module `github.com/openstor/openstor-cli`.
- `openstor-console` local Web console in the same repository and release archives/images.
- Canonical identities: `OPENSTOR_CLI_*`, `$HOME/.openstor-cli`, `/openstor/admin/v3/`, `/openstor/v2/metrics/*`, `X-OpenStor-*`.
- OpenStor SDK `/v8` with SigV4 only; SQL/S3 Select, SigV2, LDAP, external KMS/SSE-KMS, OPA, Gateway, etcd, Disk Cache, non-Webhook notifications, SUBNET, self-update, Admin v2, and old configuration import/migration paths are removed.
- Release archives contain `openstor-cli`, `openstor-console`, LICENSE/NOTICE/CREDITS/notify license, README files, and `docs/compatibility.json`.
- Packaged acceptance validates current draft artifacts and images; historical migration acceptance downloads are removed.

See [docs/releasing.md](docs/releasing.md) for publication boundaries.
