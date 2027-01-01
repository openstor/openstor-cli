# 发布流程

[文档目录](README.md) · [开发与测试](development.md) · [English](../releasing.md)

发布使用不可变的 UTC 时间戳标签：`RELEASE.YYYY-MM-DDTHH-MM-SSZ`。

GitHub 发布标题与发布说明中的版本引用使用完全相同的时间戳标签，不使用 `v1.0.0` 之类的 SemVer 或产品版本号。请勿在发布时询问版本号。SDK 与 kits 是没有独立发布标签或构建产物的内部库；发布时使用 `go get <module>@<commit-sha>` 将 `go.mod` 中的固定版本更新为选定的已验证提交，运行测试，提交 `go.mod`/`go.sum`，并在 `release-manifest.json` 与发布证据中记录测试过的两个提交。

## 发布边界

- 使用 `go get <module>@<commit-sha>` 将 `github.com/openstor/openstor-sdk/v8` 与 `github.com/openstor/openstor-kits` 更新为选定的已验证提交，使用 `GOWORK=off` 和全新的空 `GOMODCACHE` 校验 `go.mod`/`go.sum`，运行测试，并提交固定版本更新；在 `docs/compatibility.json` 与发布证据中记录测试过的提交。
- `prepare-release-tag.py` 校验源码并创建标签，触发草稿构建。
- `release.yml` 使用 `build-release.py` 构建四个平台归档，校验校验和与许可证，使用 `release-images.py` 生成镜像上下文并推送、校验固定版本 OCI 镜像，上传稳定草稿。
- `publish-release.yml` 使用 `release-stage.py publish` 校验稳定草稿的清单、校验和与不可变镜像摘要，然后发布未改动的 CLI 草稿，不重新构建。
- `promote-release.yml` 校验不可变镜像摘要后再更新 `latest` 别名和 GitHub latest。
- OpenStor CLI 发布流程只覆盖 CLI 应用归档与镜像。草稿、发布与推广共享 `openstor-cli-stable-promotion` 并发锁，发布要求 main 分支和仓库权限。

## 发布产物

`build-release.py` 构建四个平台目标：`linux/amd64`、`linux/arm64`、`darwin/arm64` 与 `windows/amd64`。归档名为 `openstor-cli-<tag>-<os>-<arch>.tar.gz`（Windows `.zip`），包含 `openstor-cli`、`LICENSE`、`NOTICE`、`CREDITS`、`licenses/notify-LICENSE`、`README.md`、`README_zh_CN.md` 与 `docs/compatibility.json`。`checksums.txt` 覆盖四个归档与 `release-manifest.json`。

容器镜像入口为 `openstor-cli`，并带有 OpenStor CLI、源码、版本、修订与 `Apache-2.0 AND MIT` 许可证的 OCI 标签。镜像仅发布到 GHCR（`ghcr.io/openstor/openstor-cli`）。

## 手动发布

选择在准确源码提交上通过 `go.yml` 与 `codeql.yml` 的标签。审核准备好的 CLI 草稿，并以该标签手动触发 `publish-release.yml`。发布是显式的人工操作；未经授权不得推送标签、发布版本/镜像或公开仓库。
