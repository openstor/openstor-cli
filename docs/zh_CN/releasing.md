# 发布流程

[文档目录](README.md) · [开发](development.md) · [English](../releasing.md)

发布使用不可变 UTC 时间戳标签 `RELEASE.YYYY-MM-DDTHH-MM-SSZ`。

- `prepare-release-tag.py` 校验源码并创建标签，触发草稿构建。
- `release.yml` 使用 `build-release.py` 构建四个平台归档，校验校验和与许可证，使用 `release-images.py` 生成镜像上下文并推送、校验固定版本 OCI 镜像，上传稳定草稿。
- `publish-release.yml` 要求成功的 `console-release-acceptance.yml` 手动验收运行和审核过的验收摘要，由 `release-stage.py publish` 校验后发布原草稿，不重新构建。
- `promote-release.yml` 校验不可变镜像摘要后再更新 `latest` 别名和 GitHub latest。

草稿、发布与推广共享 `openstor-cli-stable-promotion` 并发锁，发布要求 main 分支和显式人工审批。归档名为 `openstor-cli-<tag>-<os>-<arch>.tar.gz`（Windows `.zip`），包含两个程序、许可证、README 和兼容清单；`checksums.txt` 覆盖四个归档与 `release-manifest.json`。镜像入口为 `openstor-cli`，包含 `openstor-console`，GHCR 为主仓库，配置凭据时 Docker Hub 仓库名为 `openstor-cli`。未经授权不得推送标签、发布版本/镜像或公开仓库。
