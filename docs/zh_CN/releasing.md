# 发布流程

[文档目录](README.md) · [开发](development.md) · [English](../releasing.md)

发布使用不可变 UTC 时间戳标签 `RELEASE.YYYY-MM-DDTHH-MM-SSZ`。

- `prepare-release-tag.py` 校验源码并创建标签，触发草稿构建。
- `release.yml` 使用 `build-release.py` 构建四个平台归档，校验校验和与许可证，使用 `release-images.py` 生成镜像上下文并推送、校验固定版本 OCI 镜像，上传稳定草稿。
- `publish-release.yml` 使用 `release-stage.py publish` 校验稳定草稿的清单、校验和与不可变镜像摘要，然后发布未改动的草稿，不重新构建。
- `promote-release.yml` 校验不可变镜像摘要后再更新 `latest` 别名和 GitHub latest。
- OpenStor 服务端、OpenStor CLI 与 OpenStor Dashboard 草稿的跨仓库三方验收由独立仓库 `openstor/dashboard` 托管；分发 CLI 发布前先审核该证据。草稿、发布与推广共享 `openstor-cli-stable-promotion` 并发锁，发布要求 main 分支和仓库权限。

归档名为 `openstor-cli-<tag>-<os>-<arch>.tar.gz`（Windows `.zip`），包含 `openstor-cli`、许可证、README 和兼容清单；`checksums.txt` 覆盖四个归档与 `release-manifest.json`。镜像仅发布到 GHCR（`ghcr.io/openstor/openstor-cli`），入口为 `openstor-cli`。未经授权不得推送标签、发布版本/镜像或公开仓库。
