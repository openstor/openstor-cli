# Security policy

[Documentation index](docs/README.md)

## Reporting

Report suspected vulnerabilities privately through GitHub Security Advisories for `openstor/openstor-cli`. Include the affected version/tag or commit, platform, reproduction with synthetic data, and impact. Do not include production credentials, private keys, or customer data.

## Credentials and configuration

`openstor-cli` stores aliases and credentials in `config.json` inside `$HOME/.openstor-cli` (Unix) or `%USERPROFILE%\openstor-cli` (Windows). Directories use mode `0700` and files mode `0600` on POSIX systems. The file is not an encrypted vault. `--config-dir` or `OPENSTOR_CLI_CONFIG_DIR` can select an isolated directory; legacy prefixes and fallbacks are not read.

Only SigV4 is supported. 401/403 responses do not trigger protocol downgrade or anonymous retry. Incomplete credentials fail rather than becoming anonymous. `doctor` output is credential-free.

## TLS

HTTPS certificates are verified by default; TLS 1.2 or newer is required for object and management transports. `--insecure` disables verification for that invocation and should not be used permanently. Put private S3 CA files in `certs/CAs/`; independent management CA configuration excludes extra S3 CA files from management trust as documented in [configuration](docs/configuration.md).

## Console

`openstor-console` is read-only by default and binds loopback in local mode. Native IAM and OIDC modes require HTTPS and independent user sessions. Writes require explicit `--allow-writes`; sharing requires `--allow-sharing` and `--share-url`. Browser cookies use `openstor` names, CSRF checks, fixed session expiry for OIDC, and fail-closed credential/session handling. Failed or uncertain mutations are never replayed automatically.

## Removed features

External KMS/SSE-KMS, LDAP, OPA, Gateway, SUBNET, self-update, SigV2, SQL/Select, and legacy configuration import/migration paths are not implemented and are rejected. Upgrade by downloading a verified current release; do not use legacy channels.
