# 开发与测试

[文档目录](README.md) · [兼容范围](compatibility.md) · [English](../development.md)

需要 Go `1.27.5`、Git、Python 3、Node.js 和 Make。提交的 `go.mod` 不含本地 `replace`；直接 OpenStor 依赖使用 `github.com/openstor/openstor` 与 `github.com/openstor/openstor-sdk/v8`。

```sh
make build
make build-console
make crosscompile
gofmt -w .
go vet ./...
go test ./...
node buildscripts/test-console-web.js
python3 buildscripts/test-maintenance.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_console_*.py' -v
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s buildscripts -p 'test_release_*.py' -v
python3 buildscripts/verify-release-boundaries.py
```

跨平台发布目标为 `linux/amd64`、`linux/arm64`、`darwin/arm64`、`windows/amd64`。真实服务集成脚本使用本地构建的 `openstor-cli`、`openstor-console` 以及由 `go.mod` 固定模块构建的 OpenStor 服务端；脚本创建临时服务与凭据，不读取用户配置，也不下载固定历史版本或应用服务端补丁。历史 `console-*`、`openstor-cli-phase-*`、`reviews/` 仅作归档记录。
