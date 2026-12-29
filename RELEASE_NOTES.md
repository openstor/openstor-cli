# RELEASE.2026-12-28T08-34-26Z

This is the OpenStor CLI release RELEASE.2026-12-28T08-34-26Z,
shipping `openstor-cli` for the matched OpenStor Server release
RELEASE.2026-12-28T08-34-26Z.

## Highlights

- S3 data operations, bucket/object management, Admin/IAM/service-account
  workflows, replication and ILM management through `openstor-cli`.
- Signed S3 requests through the OpenStor SDK `/v8` with SigV4 only, conditional
  writes, modern checksum handling, versioning, Object Lock, and streaming
  uploads/downloads.
- Four launch targets: `linux/amd64`, `linux/arm64`, `darwin/arm64`, and
  `windows/amd64`. Release archives include `openstor-cli`, licenses, notices,
  credits, README files, and `docs/compatibility.json`.
- Required OpenStor SDK module: `github.com/openstor/openstor-sdk/v8
  v8.0.2-0.20261227005821-16355978ebdf`.
- Compatible OpenStor Server source used for integration evidence:
  `dcb89e9fe3faeeadef50566e8403f661dde6b139`.

## Compatibility

`openstor-cli` RELEASE.2026-12-28T08-34-26Z targets the matched OpenStor Server
release and uses immutable timestamp release tags
(`RELEASE.YYYY-MM-DDTHH-MM-SSZ`) for archives, checksums, release manifests,
and fixed-version OCI images. The CLI removes legacy MinIO/OC/MC
configuration import, SQL/S3 Select, SigV2, LDAP STS, external KMS commands,
SUBNET, self-update, and Admin v2 paths.

## Publication

The CLI draft is validated and published unchanged. Cross-repository triple
release acceptance for the dashboard, CLI and server drafts and their six
platform image manifests is hosted in the independent `openstor/dashboard`
repository. Publication follows the explicit dashboard -> openstor-cli ->
openstor order using the dashboard acceptance run ID and SHA-256; frozen image
digests are verified before publication and aliases are promoted separately by
digest.
