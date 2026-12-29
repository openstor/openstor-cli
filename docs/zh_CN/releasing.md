# 发布流程

[文档目录](README.md) · [开发](development.md) · [English](../releasing.md)

发布使用不可变 UTC 时间戳标签 `RELEASE.YYYY-MM-DDTHH-MM-SSZ`。SDK 与 kits 是没有独立发布标签或构建产物的内部库；发布时使用 `go get <module>@<commit-sha>` 将 `go.mod` 固定版本更新到选定的已验证提交，运行测试，提交 `go.mod`/`go.sum`，并在 `release-manifest.json` 与三方验收证据中记录经过测试的 SDK 与 kits 提交。

- 使用 `go get <module>@<commit-sha>` 将 `github.com/openstor/openstor-sdk/v8` 与 `github.com/openstor/openstor-kits` 更新到选定的已验证提交，使用 `GOWORK=off` 与全新的空 `GOMODCACHE` 验证 `go.mod`/`go.sum`，运行测试并提交更新以及记录在 `docs/compatibility.json` 和发布证据中的提交。
- `prepare-release-tag.py` 校验源码并创建标签，触发草稿构建。
- `release.yml` 使用 `build-release.py` 构建四个平台归档，校验校验和与许可证，使用 `release-images.py` 生成镜像上下文并推送、校验固定版本 OCI 镜像，上传稳定草稿。
- `publish-release.yml` 要求 dashboard 托管的三方验收运行 ID 与验收摘要，使用 `release-stage.py publish` 校验三个仓库未改动草稿的清单、校验和、打包程序哈希与不可变镜像摘要，然后发布未改动的 CLI 草稿，不重新构建。
- `promote-release.yml` 校验不可变镜像摘要后再更新 `latest` 别名和 GitHub latest。
- OpenStor Dashboard、OpenStor CLI 与 OpenStor 服务端草稿的跨仓库三方验收由独立仓库 `openstor/dashboard` 托管。三个草稿必须先全部存在，发布顺序固定为 `dashboard -> openstor-cli -> openstor`；草稿、发布与推广共享 `openstor-cli-stable-promotion` 并发锁，发布要求 main 分支、`RELEASE_ACCEPTANCE_TOKEN` 跨仓库读取令牌和仓库权限。

归档名为 `openstor-cli-<tag>-<os>-<arch>.tar.gz`（Windows `.zip`），包含 `openstor-cli`、许可证、README 和兼容清单；`checksums.txt` 覆盖四个归档与 `release-manifest.json`。镜像仅发布到 GHCR（`ghcr.io/openstor/openstor-cli`），入口为 `openstor-cli`。确认三个仓库的稳定草稿并运行 `openstor/dashboard` 三方验收后，在 dashboard 已发布且服务端尚未发布时，以标签、验收运行 ID 与验收 SHA-256 手动触发 `publish-release.yml`。未经授权不得推送标签、发布版本/镜像或公开仓库。
