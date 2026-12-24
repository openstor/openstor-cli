# Command reference

[Documentation index](README.md) · [Administration](administration.md) · [简体中文](zh_CN/commands.md)

Use `openstor-cli --help` and `openstor-cli COMMAND --help` for the exact flags of the installed build.

## Data operations

- `ls`, `cp`, `mv`, `rm`, `cat`, `find`, `stat`, `du`, `diff`, `mirror`, `watch`, `share`.
- `mb`, `rb`, `anonymous` for bucket operations and policies.
- `version`, `tag`, `retention`, `legalhold`, `ilm`, `replicate`, `event`, `encrypt` for retained object and bucket features.

SQL/S3 Select (`sql`), SigV2 selection (`--api s3v2`), and `openstor-cli`-style configuration migration commands are not available.

## Alias and diagnostics

- `alias set|list|remove` manage `config.json`; `alias add` is not available.
- `doctor` prints credential-free effective connection diagnostics; `doctor --online` queries management ServerInfo.
- `admin trace`, `admin console`, and `admin profile` assist troubleshooting.

## Administration

`admin` command families:

- `service`: restart or stop server instances.
- `info`: server information and deployment details.
- `user`, `group`, `policy`: native IAM users, groups, policies, and service accounts.
- `config`: read, set, reset, export, import, history/restore server configuration.
- `profile`, `top`, `trace`, `console`: diagnostics, locks, HTTP traces, and server console logs.
- `prometheus generate`: produce Prometheus configuration for `/openstor/v2/metrics/cluster` or `/openstor/v2/metrics/node`.
- `bucket quota` and `bucket remote`: bucket quotas and Replication/ILM remote targets.

Removed admin families such as `admin kms`, `admin subnet`, `admin health`, `admin report`, and `admin heal` are not available. Replication and ILM management remain available through the CLI and Server Admin APIs; the Console UI does not provide Replication/ILM management pages.
