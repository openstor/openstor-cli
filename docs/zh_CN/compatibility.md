# 兼容与验证范围

[文档目录](README.md) · [开发](development.md) · [English](../compatibility.md)

机器可读的[兼容清单](../compatibility.json)（schemaVersion 2）记录 Go `1.27.5`、必需的 OpenStor SDK `/v8` 模块 Go 提交伪版本与源码提交、仅用于集成证据的兼容 OpenStor 服务端源码提交、OpenStor kits 模块固定版本与源码提交、CLI 框架版本、四个发布目标（`linux/amd64`、`linux/arm64`、`darwin/arm64`、`windows/amd64`）以及稳定性测试预算。

`openstor-sdk` 与 `openstor-kits` 是内部库：没有独立发布标签、构建产物、镜像或发布流程，其 `main` 分支 CI 是质量门禁。应用在 `go.mod` 中通过 Go 提交伪版本固定两个库，并在发布清单与证据中记录经过测试的 SDK 与 kits 提交。固定版本与 `go.sum` 必须使用 `GOWORK=off` 和全新的空 `GOMODCACHE` 对照公共模块代理验证。

保留能力：标准 S3 + 仅 SigV4、FS/Erasure/静态 Server Pools、版本管理、Object Lock、基础 lifecycle、`<Days>` RestoreObject、Admin v3、原生 IAM、服务账号、OIDC、Replication/ILM、Webhook-only 持久通知、`listen-notification`、本地 SSE-S3/SSE-C、rclone 数据面、具有相同优先级与 fail-closed 校验的独立 S3/管理入口 CA 配置，以及独立 OpenStor SDK `/v8`。

已移除：S3 Select/SQL、SigV2、LDAP、外部 KMS/SSE-KMS、OPA、Gateway、etcd/CoreDNS/federation、RDMA、Disk Cache、非 Webhook 通知驱动、Admin v2/`/obdinfo`、SUBNET/自更新、旧配置导入/迁移路径以及非发布平台目标。

当前 CI 构建 `openstor-cli` 以及由记录的服务端源码提交显式检出的 OpenStor 服务端，并运行 Go 测试、发布边界测试与一次性真实服务 CLI 集成 profile；CLI 发布流程只校验并发布 OpenStor CLI 应用草稿与镜像，独立 Console 前端与服务端各自保留发布流程。未执行场景不视为通过。
