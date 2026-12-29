#!/usr/bin/env bash
set -euo pipefail

# Build locally by default. Publishing requires an explicit --push argument.
image=${OPENSTOR_CLI_IMAGE:-ghcr.io/openstor/openstor-cli}
release=${OPENSTOR_CLI_TAG:-$(git describe --tags --always)}
docker buildx build --platform="${OPENSTOR_CLI_PLATFORMS:-linux/amd64,linux/arm64}" \
  -t "${image}:${release}" -f Dockerfile "$@" .
