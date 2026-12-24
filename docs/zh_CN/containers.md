# 在容器中运行 OpenStor CLI

[文档目录](README.md) · [English](../containers.md)

发布镜像入口为 `openstor-cli`，同时包含 `openstor-console`，支持 Linux amd64 与 arm64。默认以 root 运行，配置目录为 `/root/.openstor-cli`。

```sh
mkdir -p "$HOME/.openstor-cli"
chmod 700 "$HOME/.openstor-cli"
docker run --rm \
  --mount "type=bind,src=$HOME/.openstor-cli,dst=/root/.openstor-cli" \
  "ghcr.io/openstor/openstor-cli:$TAG" --help
```

直接运行控制台：

```sh
docker run --rm \
  --mount "type=bind,src=$HOME/.openstor-cli,dst=/root/.openstor-cli,readonly" \
  --entrypoint openstor-console -p 127.0.0.1:9090:9090 \
  "ghcr.io/openstor/openstor-cli:$TAG" \
  --alias store --address 0.0.0.0:9090 --container-listen --public-url http://127.0.0.1:9090
```

请固定已验收的发布标签或不可变摘要，不要依赖 `latest`。Linux Docker 访问宿主服务时可按需添加 `--add-host=host.docker.internal:host-gateway`；这不会让仅监听宿主机回环地址的服务变得可达。配置与 TLS 见[配置指南](configuration.md)和[控制台指南](console.md)。
