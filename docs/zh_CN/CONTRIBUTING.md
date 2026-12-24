# 参与 OpenStor CLI

[文档目录](README.md) · [开发](development.md)

代码、注释、测试、文档和提交信息以英文为规范语言。保留版权声明、LICENSE、NOTICE、CREDITS 与历史归属。提交前执行构建、`go test ./...`、`go vet ./...`、Console Web 测试、Python 检查和发布边界校验，并运行 `gofmt` 与 `git diff --check`。

不要新增 deprecated 功能、兼容别名、旧前缀、迁移/导入路径或包装层；已移除功能必须在 CLI、Console UI、i18n、测试、文档、CI 和发布脚本中保持缺失。直接 OpenStor 依赖使用 `github.com/openstor/...`，不要添加本地 `replace` 或旧模块导入。安全问题按[安全说明](security.md)私下报告。未经明确授权不要推送标签、发布版本/镜像或公开仓库。
