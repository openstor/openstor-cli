# Compatibility and validation

[Documentation index](README.md) · [Development](development.md) · [简体中文](zh_CN/compatibility.md)

The machine-readable [compatibility manifest](compatibility.json) (schema version 2) records:

- Go toolchain: `1.27.5`
- Required OpenStor SDK `/v8` module Go commit pseudo-version and source commit
- Compatible OpenStor server source commit used only for integration evidence
- OpenStor kits module pin and source commit
- CLI framework version
- Launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, `windows/amd64`
- Stability test budgets

`openstor-sdk` and `openstor-kits` are internal libraries: they have no independent release tags, artifacts, images, or release workflow, and CI on `main` is their quality gate. Applications pin both libraries by Go commit pseudo-version in `go.mod` and record the tested SDK and kits commits in release manifests and evidence. Verify pins and `go.sum` with `GOWORK=off` and a fresh empty `GOMODCACHE` against the public module proxy.

## Supported scope

Retained capabilities: standard S3 with SigV4, FS/Erasure/static Server Pools, versioning, Object Lock, basic lifecycle, `<Days>` RestoreObject, Admin v3, native IAM, service accounts, OIDC, Replication/ILM, Webhook-only persistent notifications, `listen-notification`, local SSE-S3/SSE-C, rclone-compatible data plane, independent S3 and management endpoint CA configuration with identical precedence and fail-closed validation, and the independent OpenStor SDK `/v8`.

Removed capabilities: SQL/S3 Select, SigV2, LDAP, external KMS/SSE-KMS, OPA, Gateway, etcd/CoreDNS/federation, RDMA, Disk Cache, Elasticsearch/MySQL/PostgreSQL/Redis notification drivers, Admin v2/`/obdinfo`, SUBNET/self-update, old configuration import/migration paths, and non-launch release targets.

## Validation boundaries

Current CI builds `openstor-cli` and an OpenStor server from an explicit checkout of the recorded compatible source commit, then runs Go tests, release boundary tests, and disposable real-server CLI integration profiles. The CLI release flow validates and publishes only the OpenStor CLI application draft and images; the independent Console frontend and server applications retain their own release flows.

Local and packaged checks do not prove every external S3 provider or deployment. Distributed topologies, external identity providers other than OIDC, TLS proxy configurations, and custom network policies require deployment-specific validation. An unexecuted scenario is not a passed scenario.
