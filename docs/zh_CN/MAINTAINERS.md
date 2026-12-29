# 维护者流程

[文档目录](README.md)

维护者按 `AGENTS.md` 审查变更，执行[开发与测试](development.md)中的检查，并保留许可证、归属和历史记录。当前文档必须与保留的 CLI 和服务端能力一致；已移除功能不得残留在命令、配置、测试或发布脚本中。浏览器管理界面由独立仓库 `openstor/dashboard` 维护。

发布按[发布流程](releasing.md)执行：在三个仓库准备时间戳标签、四个平台草稿与固定版本镜像，运行并审核由 `openstor/dashboard` 托管的三方验收证据，再按 dashboard -> openstor-cli -> openstor 的明确顺序发布未改动的草稿。历史 `openstor-cli-phase-*`、`releases/2026-10-07-release-review.md` 与 `identity/revocation-ledger.md` 记录不是当前操作说明。
