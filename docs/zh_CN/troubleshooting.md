# 故障排查

[文档目录](README.md) · [配置](configuration.md) · [English](../troubleshooting.md)

先记录版本、配置目录和失败命令，避免输出配置文件或完整环境变量。

```sh
openstor-cli --version
openstor-cli --config-dir /path/to/config alias list
openstor-cli --json doctor store
```

配置目录优先级为 `--config-dir`、`OPENSTOR_CLI_CONFIG_DIR`、平台默认目录（Unix `$HOME/.openstor-cli`，Windows `%USERPROFILE%\openstor-cli`）。不存在 `OPENSTOR_CLI_*`/`OPENSTOR_CLI_*` 回退或配置导入命令。POSIX 目录权限应为 `0700`，文件为 `0600`。

401/403 不会降级到 SigV2 或匿名重试；检查凭据、会话、IAM 策略和时钟。仅使用 SigV4。默认私有 CA 放在配置目录 `certs/CAs/`；S3 与管理入口分别支持 `--ca`/`OPENSTOR_CLI_CA*`/`caFile` 与 `--admin-ca`/`OPENSTOR_CLI_ADMIN_CA*`/`adminCAFile` 覆盖，优先级相同且 fail closed，详见[配置](configuration.md)。`--insecure` 不应用于长期使用。

使用服务根地址，不包含桶、查询、片段或路径前缀。管理路径为 `/openstor/admin/v3/...`，监控路径为 `/openstor/v2/metrics/cluster` 与 `node`。`watch` 需要服务端允许 `listen-notification`。SQL、KMS/SSE-KMS、LDAP、SUBNET/report/health、update、Admin v2、旧配置导入/迁移均不可用并显式失败；升级请下载并校验当前发布归档。
