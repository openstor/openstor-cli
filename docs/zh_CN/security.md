# 安全说明

[文档目录](README.md) · [English](../../SECURITY.md)

请通过 `openstor/openstor-cli` 的 GitHub Security Advisories 私下报告漏洞，提供版本或提交、平台、使用模拟数据的复现和影响；不要包含生产凭据或客户数据。

`openstor-cli` 将别名与凭据保存于 `$HOME/.openstor-cli/config.json`（Unix）或 `%USERPROFILE%\openstor-cli\config.json`（Windows）；POSIX 目录权限 `0700`、文件 `0600`。该文件不是加密凭据库。`--config-dir` 或 `OPENSTOR_CLI_CONFIG_DIR` 可指定独立目录；不读取 `OPENSTOR_CLI_*`/`OPENSTOR_CLI_*` 回退。

仅支持 SigV4，401/403 不会降级协议或匿名重试；不完整凭据显式失败。`doctor` 不输出凭据。HTTPS 默认校验证书，对象与管理传输要求 TLS 1.2+；`--insecure` 仅限测试。私有 S3 CA 放在 `certs/CAs/`，管理 CA 可独立配置。

`openstor-console` 默认只读且本机模式监听回环地址；原生 IAM 与 OIDC 模式要求 HTTPS 和独立会话；写入与分享必须显式开启。Cookie 使用 `openstor` 命名，包含 CSRF、固定 OIDC 会话期限与失败关闭；失败或不确定的变更不会自动重放。外部 KMS/SSE-KMS、LDAP、OPA、Gateway、SUBNET、自更新、SigV2、SQL/Select 和旧配置导入/迁移路径均未实现并被拒绝；升级请下载校验当前发布归档。
