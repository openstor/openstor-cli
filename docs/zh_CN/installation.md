# 安装与升级 OpenStor CLI

[文档目录](README.md) · [English](../installation.md)

发布归档支持四个平台：`linux-amd64`、`linux-arm64`、`darwin-arm64`、`windows-amd64`（ZIP）。每个版本包含四个归档、`checksums.txt` 和 `release-manifest.json`。归档名为 `openstor-cli-<tag>-<os>-<arch>.tar.gz`（Windows 为 `.zip`），包含 `openstor-cli`（`.exe`）、`openstor-console`、`LICENSE`、`NOTICE`、`CREDITS`、`licenses/notify-LICENSE`、`README.md`、`README_zh_CN.md` 和 `docs/compatibility.json`。

```sh
TAG=RELEASE.2026-12-24T00-00-00Z
PLATFORM=linux-amd64
ARCHIVE="openstor-cli-$TAG-$PLATFORM.tar.gz"
WORK_DIR="$(mktemp -d)"
BASE_URL="https://github.com/openstor/openstor-cli/releases/download/$TAG"
curl --fail --location "$BASE_URL/$ARCHIVE" --output "$WORK_DIR/$ARCHIVE"
curl --fail --location "$BASE_URL/checksums.txt" --output "$WORK_DIR/checksums.txt"
awk -v name="$ARCHIVE" '$2 == name { print }' "$WORK_DIR/checksums.txt" > "$WORK_DIR/selected-checksum.txt"
test "$(wc -l < "$WORK_DIR/selected-checksum.txt" | tr -d ' ')" = 1
(cd "$WORK_DIR" && sha256sum -c selected-checksum.txt)
tar -xzf "$WORK_DIR/$ARCHIVE" -C "$WORK_DIR"
mkdir -p "$HOME/.local/bin"
install -m 0755 "$WORK_DIR/openstor-cli-$TAG-$PLATFORM/openstor-cli" "$HOME/.local/bin/openstor-cli"
install -m 0755 "$WORK_DIR/openstor-cli-$TAG-$PLATFORM/openstor-console" "$HOME/.local/bin/openstor-console"
"$HOME/.local/bin/openstor-cli" --version
```

macOS 使用 `shasum -a 256 -c`，平台设为 `darwin-arm64`。Windows 使用 PowerShell 校验并解压 ZIP，复制 `openstor-cli.exe` 与 `openstor-console.exe`；默认配置目录为 `%USERPROFILE%\openstor-cli`。

源码构建需要 Go `1.27.5`、Git 和 Make：

```sh
git clone https://github.com/openstor/openstor-cli.git
cd openstor-cli
make build
make build-console
./openstor-cli --help
```

没有自动更新、配置导入或旧配置迁移命令。升级时下载并校验新归档，保留配置并手动替换程序。发布清单记录源码提交与兼容元数据。
