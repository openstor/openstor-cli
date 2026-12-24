# 配置地址、凭据与 TLS

[文档目录](README.md) · [常用操作](usage.md) · [English](../configuration.md)

`openstor-cli` 在配置目录的 `config.json` 中保存别名和凭据。Unix 默认 `$HOME/.openstor-cli`，Windows 默认 `%USERPROFILE%\openstor-cli`。优先级为 `--config-dir`/`-C`、`OPENSTOR_CLI_CONFIG_DIR`、平台默认目录。不存在 `OPENSTOR_CLI_*`/`OPENSTOR_CLI_*` 回退，也不提供配置导入或迁移命令。POSIX 系统创建目录权限 `0700`、文件 `0600`。

配置目录还保存 `certs/CAs/`、`session/`、`share/` 及按需生成的 `profile/`。请保护目录；别名输出会隐藏密钥，但地址和 CA 路径仍可能暴露基础设施信息。

## 别名

```sh
openstor-cli alias set store https://s3.example.com --api S3v4 --path on
openstor-cli alias list store
openstor-cli alias remove store
```

仅支持 `S3v4`。`--path on|off|auto` 选择路径风格、DNS 风格或自动判断。使用服务根地址，不填写桶 URL、查询参数或路径前缀。`alias set` 整体替换别名条目；修改地址或轮换凭据时需重新填写管理参数。`alias add` 不存在。

## 环境变量

- `OPENSTOR_CLI_HOST_<alias>`：覆盖该别名的 URL 和凭据；环境别名使用 SigV4 与自动寻址，并保留已保存的管理设置（除非另行覆盖）。含 URL 分隔符的凭据应保存到别名中，环境 URL 不做百分号解码。
- `OPENSTOR_CLI_REGION`、`OPENSTOR_CLI_ENCRYPT`、`OPENSTOR_CLI_ENCRYPT_KEY`、`OPENSTOR_CLI_PROFILER`、`OPENSTOR_CLI_CONFIG_DIR`。
- `OPENSTOR_CLI_ADMIN_URL`/`_<alias>`、`OPENSTOR_CLI_ADMIN_CA`/`_<alias>`。

环境变量可能包含敏感凭据，不要输出完整环境。

## 独立管理入口与 TLS

管理地址和 CA 的优先级：命令行 `--admin-url`/`--admin-ca`、带别名的环境变量、全局环境变量、保存的别名字段。未设置管理地址时使用 S3 地址。管理入口必须是 HTTP/HTTPS 根地址，不得含凭据、查询、片段或路径前缀；管理重定向会被拒绝。

私有 S3 CA 放在配置目录 `certs/CAs/`。未设置独立管理 CA 时，管理请求共享 S3 信任池；设置管理 CA 后，管理请求使用系统根证书加指定 PEM，并排除额外 S3 CA，不影响 S3 信任。`--insecure` 仅用于临时测试。

OpenStor Admin v3 路径为 `/openstor/admin/v3/`；监控路径为 `/openstor/v2/metrics/cluster` 与 `/openstor/v2/metrics/node`。可使用 `openstor-cli --json doctor store` 或 `doctor --online store` 做无凭据诊断。
