# RELEASE.2026-12-28T08-34-26Z

This is the OpenStor CLI & Console release RELEASE.2026-12-28T08-34-26Z,
shipping `openstor-cli` and the bundled `openstor-console` web UI for the
matched OpenStor Server release RELEASE.2026-12-28T08-34-26Z.

## Highlights

- S3 data operations, bucket/object management, Admin/IAM/service-account
  workflows, replication and ILM management through `openstor-cli`.
- Local Console backend and browser UI with native IAM/OIDC login, explicit
  writes, bucket/object and sharing workflows, ZIP downloads, and capability
  checks aligned with the server.
- Signed S3 requests through the OpenStor SDK `/v8` with SigV4 only, conditional
  writes, modern checksum handling, versioning, Object Lock, and streaming
  uploads/downloads.
- Four launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, and
  `windows/amd64`. Release archives include `openstor-cli`, `openstor-console`,
  licenses, notices, credits, README files, and `docs/compatibility.json`.
- Pinned server module: `github.com/openstor/openstor
  v0.0.0-20261228075553-dcb89e9fe3fa` (OpenStor Server source
  `dcb89e9fe3faeeadef50566e8403f661dde6b139`).

## Compatibility

`openstor-cli` RELEASE.2026-12-28T08-34-26Z targets the matched OpenStor Server
release and uses immutable timestamp release tags
(`RELEASE.YYYY-MM-DDTHH-MM-SSZ`) for archives, checksums, release manifests,
and fixed-version OCI images. The CLI and Console remove legacy MinIO/OC/MC
configuration import, SQL/S3 Select, SigV2, LDAP STS, external KMS commands,
SUBNET, self-update, and Admin v2 paths.

## Publication

Archive publication is bound to the official packaged-pair acceptance workflow
for the OpenStor CLI/Console and OpenStor server drafts. Frozen image digests
are verified before publication and aliases are promoted separately by digest.
