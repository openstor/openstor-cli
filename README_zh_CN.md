<div align="center">

[![OpenStor CLI — OpenStor 与 S3 命令行客户端](./.github/openstor-cli-banner.png)](https://github.com/openstor/openstor-cli)

# OpenStor CLI

**OpenStor 与 S3 命令行客户端** — _复制、同步、管理。_

[![许可证](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27.5%2B-00ADD8.svg?logo=go&logoColor=white)](./go.mod)
[![Go 检查](https://github.com/openstor/openstor-cli/actions/workflows/go.yml/badge.svg)](https://github.com/openstor/openstor-cli/actions/workflows/go.yml)
[![发布](https://github.com/openstor/openstor-cli/actions/workflows/release.yml/badge.svg)](https://github.com/openstor/openstor-cli/actions/workflows/release.yml)

[English](./README.md) · 简体中文

[文档目录](./docs/zh_CN/README.md) · [版本下载](https://github.com/openstor/openstor-cli/releases) · [参与贡献](./docs/zh_CN/CONTRIBUTING.md)

</div>

OpenStor CLI 是用于 OpenStor、标准 S3 对象存储和本地文件系统的命令行客户端，提供 `openstor-cli` 命令和本机浏览器控制台 `openstor-console`。

> [!IMPORTANT]
> OpenStor CLI 是继承 MinIO Client Apache-2.0 代码的独立项目，与 MinIO, Inc. **没有隶属或背书关系**。项目保留原始版权与归属说明，详见[许可证与归属](#许可证与归属)。

## 安装

从 [GitHub Releases](https://github.com/openstor/openstor-cli/releases) 下载发布归档，验证 SHA-256 后将 `openstor-cli`（Windows 为 `openstor-cli.exe`）加入 `PATH`。归档同时包含 `openstor-console` 与许可证文件。[安装指南](docs/zh_CN/installation.md)包含 Linux、macOS、Windows、容器和源码构建步骤。

```sh
TAG=RELEASE.2026-12-24T00-00-00Z
docker run --rm "ghcr.io/openstor/openstor-cli:$TAG" --version
```

## 连接并传输文件

将示例地址替换为实际部署的 S3 和管理根地址。以下示例仅用于本机 HTTP；跨不可信网络请使用 HTTPS。省略凭据时 `openstor-cli` 会提示输入；配置别名不会创建服务端账号。

```sh
openstor-cli --version
openstor-cli alias set store http://127.0.0.1:9000 \
  --api S3v4 --path on --admin-url http://127.0.0.1:9001
openstor-cli ls store
openstor-cli mb store/example
printf 'Hello from OpenStor\n' > hello.txt
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli admin info store
```

单端口部署可省略 `--admin-url`。对象操作仅使用 SigV4；OpenStor 管理使用 `/openstor/admin/v3/`，监控使用 `/openstor/v2/metrics/cluster` 和 `/openstor/v2/metrics/node`。

## 主要功能

- 本地与 S3 操作：`ls`、`cp`、`mv`、`rm`、`cat`、`find`、`stat`、`du`、`mirror`，以及基于 `listen-notification` 的 `watch`。
- 版本、生命周期与 ILM、标签、保留期、法律保留、复制、通知、分享及本地 SSE-S3/SSE-C。
- OpenStor 管理：服务信息、原生 IAM 用户/组/策略、服务账号、配置导入导出、配额、profile、日志、trace、监控配置、服务控制和复制/ILM 目标。
- 独立 S3 与管理入口及独立管理 CA 信任。
- `openstor-console` 本机 Web 控制台：桶和对象浏览、上传/删除、历史版本、ZIP、可选预签名分享、桶策略/版本/生命周期配置、native IAM 与 OIDC 会话及自身密钥轮换。默认关闭写入和分享。

SQL/S3 Select、SigV2、LDAP、外部 KMS/SSE-KMS、OPA、Gateway、etcd/CoreDNS、Disk Cache、非 Webhook 通知驱动、SUBNET、自更新、Admin v2 以及旧配置/CLI 迁移路径均已移除并显式拒绝。

## 配置位置

Unix 默认 `$HOME/.openstor-cli/config.json`，Windows 默认 `%USERPROFILE%\openstor-cli\config.json`。可用 `--config-dir` 或 `OPENSTOR_CLI_CONFIG_DIR` 覆盖。POSIX 系统目录权限 `0700`，文件权限 `0600`。CLI 环境变量仅使用 `OPENSTOR_CLI_*`，不存在旧前缀回退。详见[配置指南](docs/zh_CN/configuration.md)。

## 文档与源码构建

当前文档入口见[文档目录](docs/zh_CN/README.md)：安装、容器、快速开始、配置、常用操作、命令、管理、兼容范围、排错、控制台、开发和发布流程。历史 `console-*`、`oc-phase-*`、`reviews/`、`releases/` 记录仅作历史材料保留。

使用 Go `1.27.5`、Git 和 Make 构建：

```sh
git clone https://github.com/openstor/openstor-cli.git
cd openstor-cli
make build
make build-console
./openstor-cli --help
```

模块路径为 `github.com/openstor/openstor-cli`。

## 许可证与归属

OpenStor CLI 使用 [Apache-2.0](LICENSE) 许可证。再分发时保留 [NOTICE](NOTICE)、[CREDITS](CREDITS) 和[内部通知组件 MIT 许可证](internal/notify/LICENSE)。
