# 开发与测试

[文档目录](README.md) · [兼容范围](compatibility.md) · [English](../development.md)

需要 Go `1.27.5`、Git、Python 3 和 Make。提交的 `go.mod` 不含本地 `replace`；直接 OpenStor 依赖为 `github.com/openstor/openstor-sdk/v8` 并固定 `github.com/openstor/openstor-kits`，不依赖 `github.com/openstor/openstor`。两个库均为内部库，没有独立发布标签或构建产物；更新固定版本使用 `go get <module>@<commit-sha>`，由 Go 写入伪版本和 `go.sum` 校验和。验证时使用 `GOWORK=off` 与全新的空 `GOMODCACHE` 对照公共模块代理。`docs/compatibility.json` 记录 SDK 与 kits 的固定版本及源码提交、发布目标、框架和预算，以及仅用于集成证据的兼容服务端源码提交。

```sh
make build
make crosscompile
gofmt -w .
go vet ./...
go test ./...
python3 buildscripts/test-maintenance.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_release_*.py' -v
python3 buildscripts/verify-release-boundaries.py
```

跨平台发布目标为 `linux/amd64`、`linux/arm64`、`darwin/arm64`、`windows/amd64`。真实服务集成脚本使用本地构建的 `openstor-cli` 以及由兼容服务端源码提交显式检出的 OpenStor 服务端；脚本创建临时服务与凭据，不读取用户配置，也不下载固定历史版本或应用服务端补丁。`openstor-cli-phase-*` 与 `releases/2026-10-07-release-review.md` 仅作归档记录。
