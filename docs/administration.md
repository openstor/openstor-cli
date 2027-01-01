# OpenStor administration

[Documentation index](README.md) · [Commands](commands.md) · [简体中文](zh_CN/administration.md)

`openstor-cli admin` calls OpenStor Admin v3 routes under `/openstor/admin/v3/`. OpenStor serves Admin v3 on its native management listener (`--console-address`); set `--admin-url` or alias management settings to that management root.

## Server and identity

```sh
openstor-cli admin info store
openstor-cli admin service restart --timeout 90s store
openstor-cli admin user add store alice alice-secret-key
openstor-cli admin policy add store readonly policy.json
openstor-cli admin policy set store readonly user=alice
openstor-cli admin group add store developers alice
openstor-cli admin user svcacct add store alice
```

Only native IAM identities and standard STS/OIDC sessions are supported. LDAP STS and external identity providers outside OIDC are not supported; `AssumeRoleWithLDAPIdentity` is rejected. Native IAM changes, service accounts, groups, and policy bindings use the server's conditional relationship protocols.

## Server configuration

`admin config get|set|export|import|reset|history|restore` operate on server configuration. Exported configuration may contain secrets; review and protect backups, and follow server restart requirements. Client alias configuration is separate and edited with `alias set/list/remove`; there is no client configuration import command.

## Replication, ILM, and notifications

- `admin bucket remote add|edit|ls|rm` configure remote targets shared by Replication and ILM.
- `replicate add|ls|status|update|rm` manage bucket replication.
- `ilm rule add|ls|update|rm` and `ilm target` manage lifecycle rules and transitions.
- Bucket notifications support Webhook targets only; configure them through the S3 notification API (`event` commands) and persist them on the server.
- `watch` and `mirror --watch` use `listen-notification`.

## Diagnostics and metrics

```sh
openstor-cli admin profile start --type goroutines store
openstor-cli admin profile stop store
openstor-cli admin trace --verbose store
openstor-cli admin console --type openstor store
openstor-cli admin top locks store
openstor-cli admin prometheus generate store
```

Prometheus configuration targets `/openstor/v2/metrics/cluster` or `/openstor/v2/metrics/node`. Removed KMS, SUBNET/report/health, LDAP, Gateway, and old Admin v2 routes are not available.

See [compatibility](compatibility.md) for tested operations and limits.
