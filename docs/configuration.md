# Configure endpoints, credentials, and TLS

[Documentation index](README.md) · [Usage](usage.md) · [简体中文](zh_CN/configuration.md)

`openstor-cli` stores aliases and credentials in `config.json` inside its configuration directory.

## Configuration directory

Defaults:

- Unix: `$HOME/.openstor-cli`
- Windows: `%USERPROFILE%\openstor-cli`

Selection order is:

1. `--config-dir` / `-C`
2. `OPENSTOR_CLI_CONFIG_DIR`
3. Platform default

There are no legacy `OPENSTOR_CLI_*` or `OPENSTOR_CLI_*` environment fallbacks and no configuration migration or import command. Normal execution creates or updates the selected directory with `0700` and configuration files with `0600` on POSIX systems.

The directory also stores `certs/CAs/`, copy sessions under `session/`, saved shares under `share/`, and profiling output under `profile/` when requested. Keep the directory private. Alias list/status output redacts keys, but endpoint names and CA paths may still identify infrastructure.

## Aliases

```sh
openstor-cli alias set store https://s3.example.com --api S3v4 --path on
openstor-cli alias list store
openstor-cli alias remove store
```

Only `S3v4` is supported. `--path on` selects path-style addressing, `off` selects DNS-style addressing, and `auto` lets the client choose. Use the service root URL rather than a bucket URL or reverse-proxy path prefix. `alias set` replaces the entire saved entry; repeat the intended flags when rotating credentials or changing endpoints.

Alias `set` skips connectivity validation; run `openstor-cli --json doctor --online store` to query ServerInfo with credentials redacted. `alias list` displays saved configuration only and does not show environment-only aliases.

## Environment overrides

For an existing alias, `OPENSTOR_CLI_HOST_<alias>` supplies a URL with credentials:

```sh
OPENSTOR_CLI_HOST_store='https://ACCESS_KEY:SECRET_KEY@s3.example.com' openstor-cli ls store
```

Environment aliases use SigV4 and automatic bucket lookup; they retain the stored alias's management settings unless overridden. Credentials containing URL delimiters should be placed in a saved alias instead of an environment URL; percent-encoded keys are not decoded.

Other supported variables include:

- `OPENSTOR_CLI_REGION`
- `OPENSTOR_CLI_ENCRYPT`, `OPENSTOR_CLI_ENCRYPT_KEY`
- `OPENSTOR_CLI_PROFILER`
- `OPENSTOR_CLI_CONFIG_DIR`
- `OPENSTOR_CLI_ADMIN_URL`, `OPENSTOR_CLI_ADMIN_URL_<alias>`
- `OPENSTOR_CLI_ADMIN_CA`, `OPENSTOR_CLI_ADMIN_CA_<alias>`

Environment values are sensitive; do not print environment dumps. Explicitly empty CLI variables are not used as fallbacks to removed legacy names.

## Independent management endpoint

Persist the management root URL and optional management CA in the alias:

```sh
openstor-cli alias set store https://s3.example.com --api S3v4 --path on \
  --admin-url https://admin.example.com --admin-ca /path/to/admin-ca.pem
```

Management URL and CA precedence:

1. Explicit `--admin-url` or `--admin-ca`
2. `OPENSTOR_CLI_ADMIN_URL_<alias>` or `OPENSTOR_CLI_ADMIN_CA_<alias>`
3. Global `OPENSTOR_CLI_ADMIN_URL` or `OPENSTOR_CLI_ADMIN_CA`
4. Saved alias field

With no management URL the S3 URL is used. Management URLs must be HTTP/HTTPS root addresses with no credentials, query, fragment, or path prefix. Management redirects are refused. A relative `--admin-ca` passed to `alias set` is saved as an absolute path.

OpenStor Admin v3 routes live under `/openstor/admin/v3/`; Prometheus metrics use `/openstor/v2/metrics/cluster` and `/openstor/v2/metrics/node`.

## TLS trust

Put private S3 CA PEM files in the selected configuration directory's `certs/CAs/`:

```sh
mkdir -p /path/to/config/certs/CAs
cp /path/to/s3-ca.pem /path/to/config/certs/CAs/s3-ca.pem
openstor-cli --config-dir /path/to/config ls store
```

Without a separate management CA, management requests share the S3 trust pool including `certs/CAs/`. A nonempty management CA setting switches management requests to system roots plus the specified PEM, excluding extra S3 CA files, without changing S3 trust. `--insecure` disables certificate verification; use it only for testing.

```sh
openstor-cli --json doctor store
openstor-cli --json doctor --online store
```

`doctor` never prints credentials. Its `adminSDK` field identifies the OpenStor server/admin module; the independent S3 SDK is recorded in `docs/compatibility.json`.
