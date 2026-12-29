# Repository scope and naming

OpenStor CLI is the independent `openstor/openstor-cli` repository. It contains the `openstor-cli` command-line client and Admin/IAM client code.

The browser management UI lives in the independent `openstor/dashboard` repository.

Canonical identities:

- Module: `github.com/openstor/openstor-cli`
- Binary: `openstor-cli`
- Configuration: `$HOME/.openstor-cli/config.json` (Unix), `%USERPROFILE%\openstor-cli\config.json` (Windows)
- Environment: `OPENSTOR_CLI_*` (CLI), `OPENSTOR_*` (server/SDK)
- Admin routes: `/openstor/admin/v3/...`
- Metrics routes: `/openstor/v2/metrics/cluster`, `/openstor/v2/metrics/node`
- Protocol headers: `X-OpenStor-*`

Historical copyright, attribution, LICENSE, NOTICE, and CREDITS are preserved. Removed features, old prefixes, compatibility aliases, and migration/import commands are not supported.
