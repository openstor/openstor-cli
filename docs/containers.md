# Run OpenStor CLI in a container

[Documentation index](README.md) · [简体中文](zh_CN/containers.md)

The release image entrypoint is `openstor-cli`. Linux amd64 and arm64 images are published for each release with immutable release tags and digests in the release manifest.

Create a private host directory for aliases, certificates, and saved client state:

```sh
mkdir -p "$HOME/.openstor-cli"
chmod 700 "$HOME/.openstor-cli"
docker run --rm \
  --mount "type=bind,src=$HOME/.openstor-cli,dst=/root/.openstor-cli" \
  "ghcr.io/openstor/openstor-cli:$TAG" --help
```

The container runs as root by default, so its default configuration directory is `/root/.openstor-cli`. Set the same `OPENSTOR_CLI_CONFIG_DIR=/root/.openstor-cli` in orchestrated deployments for clarity. Pin a tested release tag or immutable digest rather than `latest`. See [container configuration](configuration.md) for TLS requirements.
