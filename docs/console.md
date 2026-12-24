# Local Web console

[Documentation index](README.md) · [Configuration](configuration.md) · [简体中文](zh_CN/console.md)

`openstor-console` is built from the same repository and shipped in release archives and images alongside `openstor-cli`. It is read-only by default and binds to loopback in local mode.

## Local alias mode

```sh
openstor-console --alias store --address 127.0.0.1:9090 --public-url http://127.0.0.1:9090
```

Local mode uses one selected alias from `config.json` and prints a one-time login code. It does not modify the configuration. Configure the alias first with `openstor-cli alias set`.

Optional flags:

- `--allow-writes` enables confirmed uploads, deletes, bucket settings, and protocol-protected native IAM mutations.
- `--allow-sharing --share-url https://s3.example.com` enables opt-in time-limited presigned download links.
- `--max-upload-size` and `--max-archive-size` bound uploads and ZIP archives (limit 5 GiB).
- `--config-dir` selects the configuration directory; host environment overrides are not supported by the console.

## Native IAM and OIDC modes

Native and OIDC modes require HTTPS, explicit `--s3-url`, browser `--tls-cert`/`--tls-key`, and `--public-url`. Users sign in independently; native root, service accounts, and temporary credentials are rejected for native login. OIDC uses fixed HTTPS issuer discovery and verified tokens. Session lifetime is fixed per process; cookie names use the `openstor` identity. There is no embedded legacy Web UI in the server.

## Features

- Bucket listing and object browsing/downloads, including image preview and range reads.
- Upload/delete workflows and rename with conditional copy/delete guarantees, when writes are enabled.
- ZIP preparation for selected objects or prefixes (up to 1,000 objects and 5 GiB by default) with a manifest and atomic completion.
- Bucket policy, versioning, and lifecycle settings with revision-based conditional writes; read-only fallback when server capability is absent.
- Native IAM user/group/service-account management and own-secret rotation using the server's conditional protocols.
- Diagnostics page for `admin:ServerInfo` permission.

Removed features have no menu or route: there are no Gateway, SQL/Select, KMS, LDAP, SUBNET, replication, or ILM pages. Replication/ILM management remains CLI and Server Admin API functionality.

All server-facing protocol headers use the `X-OpenStor-*` namespace. Localized strings live in `internal/console/web/i18n.js`; base `index.html` text is English. See [packaged acceptance](console-release-acceptance.md) and [compatibility](compatibility.md).
