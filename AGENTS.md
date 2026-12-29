# OpenStor CLI & Console Engineering Guide

This file governs `openstor/openstor-cli`, including the CLI, Admin client, and `cmd/openstor-console`, and provides durable rules for future contributors.

## 1. Language

English is canonical for AGENTS files, architecture, design, code comments, identifiers, tests, commits, and normative documentation. Localized README files are optional reading aids only. Preserve historical documents in their original language.

## 2. Repository responsibility

- `openstor-cli`: S3 data operations, Admin, IAM, service accounts, and Replication/ILM management.
- `openstor-console`: the browser management UI in the same repository, with native IAM, OIDC, read-only defaults, explicit writes, ZIP, sharing, and permission isolation.

Console does not have a separate repository. Excluded commands and features: `sql`, external KMS commands, LDAP STS, the legacy `config`/`config host`/`config import` command group (`configCmd`/`configHost*`/`config-import.go`), legacy config migration/fix/old files, SUBNET commands, `update-main.go`, legacy OC/MC configuration import or startup migration hooks, `s3v2` (SigV2), and UI for removed features. Server configuration import/export (`admin config import`/`export`) is retained.

## 3. One capability model across client and server

1. CLI commands, Console UI, UI APIs, help documentation, and capability discovery must match the current server.
2. Removed features must not leave menus, buttons, forms, status text, hidden routes, placeholder CLI commands, or entries that fail only when selected.
3. Do not use deprecation periods, legacy configuration fallbacks, protocol downgrades, or mutation replay.
4. Removal includes the Go backend, JS/HTML/CSS, i18n, contract snapshots, browser tests, current documentation, and release assets.
5. Preserve policy/versioning/lifecycle settings, native/OIDC and IAM flows, and precise direct-backend capability checks. Replication/ILM management remains in the CLI and Server Admin APIs. Never replace capability checks with "allow everything".

## 4. Removal and extraction

- Inspect command registration, frontend calls, UI APIs, storage clients, snapshots, and tests before removal. Do not delete only a command file.
- Retain shared transport, IAM, Replication/ILM targets, and conditional-write logic when retained features need them. Do not delete shared code with an unrelated feature.
- Extract shared code into real client domain modules, never `common/util/misc` or a new god object.

## 5. Identity and security

- Use `OPENSTOR_CLI_*` for CLI-specific variables and `OPENSTOR_*` for server/SDK variables.
- Default configuration is `$HOME/.openstor-cli/config.json` on Unix and `%USERPROFILE%\openstor-cli\config.json` on Windows, overridden by `OPENSTOR_CLI_CONFIG_DIR` or `--config-dir`. POSIX permissions are `0700` on directories and `0600` on files; Windows uses equivalent per-user ACLs.
- Do not copy legacy configuration, secrets, sessions, or CAs or run startup migration hooks. Incomplete credentials must not become anonymous, and 401/403 must not trigger a protocol downgrade.
- Native/OIDC users retain their own permissions and sessions. A shared startup alias is not a substitute for independent users.
- Writes require explicit enablement and confirmation. Failed or uncertain mutations are not replayed automatically.

## 6. UI and verification

Verify all of the following:

- CLI `--version`, commands, and contract snapshots
- Console native/OIDC login, account, buckets, objects, tasks, settings, and error presentation
- No visible entry for removed features and no broken entry for retained features; base HTML source text is English and translations live in `i18n.js`
- All retained `X-OpenStor-*` headers (including IAM relationship/binding headers, settings, versions, conditional operations, and lifecycle transition) match the server contract
- Direct-backend conditional writes according to the topology matrix, version reads, ZIP, and sharing; Replication/ILM management via CLI and Server Admin APIs, without inventing new Console pages
- `node buildscripts/test-console-web.js`, existing/new browser acceptance, Go unit tests, and applicable race tests
- Go dependency checksums (`go.sum`) regenerated or verified against the public module proxy with a fresh empty `GOMODCACHE`; never derive or hand-edit checksums from a warm local cache, workspace checkout, or another repository. Module proxies omit symlinks and other non-module files, so local cache archives can disagree with proxy output.

## 7. Licensing and completion

Preserve LICENSE, NOTICE, CREDITS, `internal/notify/LICENSE`, and all historical attribution. Direct OpenStor dependencies must not point to soulteary/minio; third-party transitive dependencies remain unchanged. Completion requires CLI, Console UI, UI API, and server capabilities to agree, no removed-feature residue, and executed native and browser evidence.

### Release identity

OpenStor CLI and Console releases use immutable UTC timestamp tags (`RELEASE.YYYY-MM-DDTHH-MM-SSZ`) for tags, GitHub release titles, and release-note version references. The GitHub release title is exactly the tag. Do not use SemVer or product version labels such as `v1.0.0` for CLI releases; generate the tag at release time instead of asking for a version number.

Container image references must use the explicit `ghcr.io/` host (for example `ghcr.io/openstor/openstor-cli:<tag>`). Never use hostless Docker Hub-style names, and publish OpenStor CLI/Console images only to GHCR.
