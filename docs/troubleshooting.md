# Troubleshooting

[Documentation index](README.md) · [Configuration](configuration.md) · [简体中文](zh_CN/troubleshooting.md)

Start with the version, selected configuration directory, and exact failing command. Avoid printing configuration files or environment dumps because they can contain credentials.

## Configuration and aliases

Check the resolved directory and saved aliases:

```sh
openstor-cli --version
openstor-cli --config-dir /path/to/config alias list
openstor-cli --json doctor store
```

Directory selection is `--config-dir`, then `OPENSTOR_CLI_CONFIG_DIR`, then the platform default (`$HOME/.openstor-cli` on Unix, `%USERPROFILE%\openstor-cli` on Windows). `OPENSTOR_CLI_*`, `OPENSTOR_CLI_*`, and configuration import/migration commands do not exist and are not read as fallbacks. Ensure the configuration directory is writable with `0700` directories and `0600` files on POSIX systems.

## Authentication and TLS

401/403 responses are not retried with SigV2 or another protocol. Check the access key, secret key, session token, IAM policy, and server clock. Use SigV4 only.

For default private CAs, place PEM files under `certs/CAs/` in the selected configuration directory. S3 and management endpoints support independent `--ca`/`OPENSTOR_CLI_CA*`/`caFile` and `--admin-ca`/`OPENSTOR_CLI_ADMIN_CA*`/`adminCAFile` overrides with identical precedence and fail-closed validation; see [configuration](configuration.md). `--insecure` disables verification and should not be used permanently.

## Endpoints

Use the service root URL without a bucket, query, fragment, or prefix. With separate listeners, set `--admin-url` or the management environment variables. Management redirects are refused. Management routes are `/openstor/admin/v3/...`; metrics are `/openstor/v2/metrics/cluster` and `/openstor/v2/metrics/node`.

## Streaming and removed features

`watch` and `mirror --watch` require the server's `listen-notification` support and permitted subscription. Removed features fail explicitly: SQL/S3 Select, KMS/SSE-KMS, LDAP, SUBNET/report/health, update, Admin v2, and config import/migration. Upgrade by downloading and verifying a current release archive; do not use legacy channels or auto-update.
