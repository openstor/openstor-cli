# 本机 Web 控制台

[文档目录](README.md) · [配置](configuration.md) · [English](../console.md)

`openstor-console` 与 `openstor-cli` 同仓库构建，并随发布归档和镜像分发。默认只读；本机模式仅监听回环地址并打印一次性登录码。

```sh
openstor-console --alias store --address 127.0.0.1:9090 --public-url http://127.0.0.1:9090
```

`--allow-writes` 显式开启需确认的上传、删除、桶配置及受协议保护的原生 IAM 变更；`--allow-sharing --share-url` 开启需确认的限时预签名分享；`--max-upload-size`/`--max-archive-size` 限制上传与 ZIP（上限 5 GiB）。本机模式使用一个保存的别名，不修改配置，也不支持 host 环境覆盖。

原生 IAM 与 OIDC 模式需要 HTTPS、`--s3-url`、浏览器 TLS 证书与密钥、`--public-url`。用户独立登录；原生登录不接受 root、服务账号或临时凭据。OIDC 使用固定 HTTPS issuer 与令牌校验，会话期限按进程固定。Cookie 使用 `openstor` 命名。服务端不再提供旧内置 Web UI。

功能包括桶/对象浏览下载、图片预览、显式写入/删除与条件重命名、对象或前缀 ZIP（默认最多 1,000 个对象和 5 GiB）、桶策略/版本/生命周期条件配置、原生 IAM 与服务账号管理、自身密钥轮换和 `admin:ServerInfo` 诊断。控制台不提供 Gateway、SQL、KMS、LDAP、SUBNET、Replication 或 ILM 页面；Replication/ILM 通过 CLI 与 Server Admin API 管理。协议头统一使用 `X-OpenStor-*`；基础 `index.html` 为英文，本地化文本位于 `i18n.js`。
