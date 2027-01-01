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

仅支持 `S3v4`。`--path on|off|auto` 选择路径风格、DNS 风格或自动判断。使用服务根地址，不填写桶 URL、查询参数或路径前缀。`alias set` 整体替换别名条目；修改地址或轮换凭据时需重新填写相关参数。

`alias set` 可通过 `--ca` 保存可选的 S3 入口 CA，通过 `--admin-ca` 保存可选的管理入口 CA。传给 `alias set` 的相对 CA 路径会保存为绝对路径，后续可在其他工作目录使用。无效、不可读或空 CA 材料会使命令失败，不会保存或替换别名。

省略 `--api` 时，`alias set` 会使用解析后的 S3 CA（命令行参数、环境变量或 CLI 全局根证书）探测 S3 入口以验证 SigV4 连通性；显式传入 `--api S3v4` 时跳过网络探测。`--admin-ca` 仅在本地校验为可读 PEM，不会探测管理入口。可运行 `openstor-cli --json doctor --online store` 以隐藏凭据的方式查询 ServerInfo。`alias list` 仅显示已保存配置，不显示仅存在于环境变量中的别名。

## 环境变量

- `OPENSTOR_CLI_HOST_<alias>`：覆盖该别名的 URL 和凭据；环境别名使用 SigV4 与自动寻址，并保留已保存的 S3 与管理 CA 设置（除非另行覆盖）。含 URL 分隔符的凭据应保存到别名中，环境 URL 不做百分号解码。
- `OPENSTOR_CLI_REGION`、`OPENSTOR_CLI_ENCRYPT`、`OPENSTOR_CLI_ENCRYPT_KEY`、`OPENSTOR_CLI_PROFILER`、`OPENSTOR_CLI_CONFIG_DIR`。
- `OPENSTOR_CLI_CA`/`_<alias>`、`OPENSTOR_CLI_ADMIN_URL`/`_<alias>`、`OPENSTOR_CLI_ADMIN_CA`/`_<alias>`。

环境变量可能包含敏感凭据，不要输出完整环境。

## 独立入口与 CA 优先级

可在别名中保存管理根地址与各入口 CA：

```sh
openstor-cli alias set store https://s3.example.com --api S3v4 --path on \
  --ca /path/to/s3-ca.pem \
  --admin-url https://admin.example.com --admin-ca /path/to/admin-ca.pem
```

也可按命令临时指定：

```sh
openstor-cli --ca /path/to/s3-ca.pem --admin-url https://admin.example.com \
  --admin-ca /path/to/admin-ca.pem admin info store
```

S3 与管理 CA 采用相同优先级，且互不继承：

1. S3 显式 `--ca` 或管理显式 `--admin-ca`
2. `OPENSTOR_CLI_CA_<alias>` 或 `OPENSTOR_CLI_ADMIN_CA_<alias>`
3. 全局 `OPENSTOR_CLI_CA` 或 `OPENSTOR_CLI_ADMIN_CA`
4. 保存的别名 `caFile` 或 `adminCAFile`
5. CLI 全局根证书（系统根证书加配置目录 `certs/CAs/` 下的 PEM）

管理地址优先级：命令行 `--admin-url`、带别名的 `OPENSTOR_CLI_ADMIN_URL_<alias>`、全局 `OPENSTOR_CLI_ADMIN_URL`、保存的 `adminURL`，最后回退到 S3 地址。管理入口必须是 HTTP/HTTPS 根地址，不得含凭据、查询、片段或路径前缀；管理重定向会被拒绝。

显式选择的 CA 仅替换该入口的默认 CLI 全局根证书，使用系统根证书加所选 PEM；另一入口继续使用自己的选择或全局根证书。所选 CA 不可读、为空或不含有效 PEM 证书时会 fail closed，绝不回退到更低优先级来源；显式传入空 CA 参数同样失败。CA 材料在客户端缓存查找前解析，其指纹参与缓存键，因此不同 CA 配置不会共享 S3 或管理客户端。所选 CA 会应用到兼容的 HTTPS 传输；若自定义传输覆盖 TLS 拨号而无法应用 CA，则显式拒绝。

OpenStor Admin v3 路径为 `/openstor/admin/v3/`；监控路径为 `/openstor/v2/metrics/cluster` 与 `/openstor/v2/metrics/node`。

## TLS 信任

默认私有 CA 放在配置目录 `certs/CAs/`：

```sh
mkdir -p /path/to/config/certs/CAs
cp /path/to/s3-ca.pem /path/to/config/certs/CAs/s3-ca.pem
openstor-cli --config-dir /path/to/config ls store
```

未显式选择入口 CA 时，S3 与管理请求均使用包含 `certs/CAs/` 的 CLI 全局根证书。显式 S3 CA（`--ca`/`OPENSTOR_CLI_CA*`/`caFile`）与显式管理 CA（`--admin-ca`/`OPENSTOR_CLI_ADMIN_CA*`/`adminCAFile`）各自只替换自己入口的默认值。`--insecure` 仅用于临时测试。

可使用 `openstor-cli --json doctor store` 或 `doctor --online store` 做无凭据诊断。
