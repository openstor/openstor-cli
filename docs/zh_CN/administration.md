# OpenStor 管理

[文档目录](README.md) · [命令](commands.md) · [English](../administration.md)

`openstor-cli admin` 调用 `/openstor/admin/v3/`。OpenStor 通过原生管理监听（`--console-address`）提供 Admin v3；使用 `--admin-url` 或别名管理设置指向该管理根地址。

```sh
openstor-cli admin info store
openstor-cli admin service restart --timeout 90s store
openstor-cli admin user add store alice alice-secret-key
openstor-cli admin policy add store readonly policy.json
openstor-cli admin policy set store readonly user=alice
openstor-cli admin group add store developers alice
openstor-cli admin user svcacct add store alice
```

仅支持原生 IAM 与标准 STS/OIDC 会话；不支持 LDAP STS，`AssumeRoleWithLDAPIdentity` 会被拒绝。IAM、服务账号和策略关系写入使用服务端条件协议。

`admin config get|set|export|import|reset|history|restore` 管理服务端配置；导出内容可能包含密钥，请审核并保护备份。客户端别名配置使用 `alias set/list/remove`，不存在客户端配置导入命令。

复制与 ILM 使用 `admin bucket remote`、`replicate` 和 `ilm`；通知目标仅支持 Webhook；`watch`/`mirror --watch` 使用 `listen-notification`。诊断使用 `admin profile`、`admin trace`、`admin console --type openstor`、`admin top`；监控配置经 `admin prometheus generate` 指向 `/openstor/v2/metrics/cluster` 或 `/openstor/v2/metrics/node`。KMS、SUBNET/report/health、LDAP、Gateway、Admin v2 等旧入口不存在。
