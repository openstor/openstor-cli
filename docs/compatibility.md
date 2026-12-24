# Compatibility and validation

[Documentation index](README.md) · [Development](development.md) · [简体中文](zh_CN/compatibility.md)

The machine-readable [compatibility manifest](compatibility.json) (schema version 2) records:

- Go toolchain: `1.27.5`
- OpenStor server/admin module version and source commit
- Independent OpenStor SDK `/v8` module, version, and source commit
- OpenStor kits versions
- CLI framework version
- Launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, `windows/amd64`
- Stability test budgets

## Supported scope

Retained capabilities: standard S3 with SigV4, FS/Erasure/static Server Pools, versioning, Object Lock, basic lifecycle, `<Days>` RestoreObject, Admin v3, native IAM, service accounts, OIDC, Console UI, Replication/ILM, Webhook-only persistent notifications, `listen-notification`, local SSE-S3/SSE-C, rclone-compatible data plane, and the independent OpenStor SDK `/v8`.

Removed capabilities: SQL/S3 Select, SigV2, LDAP, external KMS/SSE-KMS, OPA, Gateway, etcd/CoreDNS/federation, RDMA, Disk Cache, Elasticsearch/MySQL/PostgreSQL/Redis notification drivers, Admin v2/`/obdinfo`, SUBNET/self-update, old configuration import/migration paths, and non-launch release targets.

## Validation boundaries

Current CI builds the CLI, Console, and pinned OpenStor module and runs Go tests, Console web behavior tests, release boundary tests, and disposable real-server integration profiles. Packaged release acceptance verifies draft asset checksums and manifests, package-mounted integration profiles, and registry images by digest on Linux amd64/arm64.

Local and packaged checks do not prove every external S3 provider or deployment. Distributed topologies, external identity providers other than OIDC, TLS proxy configurations, and custom network policies require deployment-specific validation. An unexecuted scenario is not a passed scenario.
