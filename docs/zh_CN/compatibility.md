# 兼容与验证范围

[文档目录](README.md) · [开发](development.md) · [English](../compatibility.md)

机器可读的[兼容清单](../compatibility.json)（schemaVersion 2）记录 Go `1.27.5`、OpenStor 服务端/管理模块版本与源码提交、独立 OpenStor SDK `/v8` 模块/版本/源码、kits 版本、CLI 框架版本、四个发布目标（`linux/amd64`、`linux/arm64`、`darwin/arm64`、`windows/amd64`）以及稳定性测试预算。

保留能力：标准 S3 + 仅 SigV4、FS/Erasure/静态 Server Pools、版本管理、Object Lock、基础 lifecycle、`<Days>` RestoreObject、Admin v3、原生 IAM、服务账号、OIDC、Console UI、Replication/ILM、Webhook-only 持久通知、`listen-notification`、本地 SSE-S3/SSE-C、rclone 数据面和独立 OpenStor SDK `/v8`。

已移除：S3 Select/SQL、SigV2、LDAP、外部 KMS/SSE-KMS、OPA、Gateway、etcd/CoreDNS/federation、RDMA、Disk Cache、非 Webhook 通知驱动、Admin v2/`/obdinfo`、SUBNET/自更新、旧配置导入/迁移路径以及非发布平台目标。

当前 CI 构建 CLI、Console 和固定 OpenStor 模块并运行 Go 测试、Console Web 行为测试、发布边界测试与一次性真实服务集成 profile；打包验收校验草稿资产校验和与清单、当前 profile 和按摘要校验的镜像。未执行场景不视为通过。
