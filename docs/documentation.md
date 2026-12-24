# Documentation maintenance

[Documentation index](README.md)

English is canonical for current guides, AGENTS files, architecture notes, comments, identifiers, tests, commits, and release documentation. Localized files under `docs/zh_CN/` are reading aids; they must not introduce behavior that differs from the English guides.

Keep current documentation task-oriented:

- `README.md` explains installation, first connection, features, configuration location, and guide links.
- `docs/installation.md`, `containers.md`, `configuration.md`, `usage.md`, `commands.md`, `administration.md`, `compatibility.md`, `troubleshooting.md`, `console.md`, `console-release-acceptance.md`, `development.md`, and `releasing.md` describe current behavior.
- Historical records under `console-*`, `reviews/`, `releases/`, `evidence/`, `openstor-cli-phase-*`, `lifecycle-transition*`, and `console-parallel-plans/` retain original identifiers and results. Do not rewrite them to claim current status.
- Update CLI help, Console UI text/i18n, tests, and these guides together when behavior, flags, defaults, or capabilities change.
- Never document removed features as supported, and do not link to deleted migration guides or legacy configuration paths.
- Example commands use `openstor-cli`, `openstor-console`, `OPENSTOR_CLI_*`, `/openstor/admin/v3/`, `/openstor/v2/metrics/*`, and `X-OpenStor-*` identities.
