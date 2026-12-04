#!/usr/bin/env bash

set -euxo pipefail

VERSION=$(date +%Y-%m-%dT%H.%M.%S)-$(git log -1 --pretty=format:"%h")
REVISION=$(git rev-parse HEAD)$(git diff --quiet HEAD || echo -dirty)
NAME=epoxy
IMAGE_NAME=modfin/${NAME}

BUILDER=$(docker buildx create) || exit 1

docker buildx build --builder=${BUILDER} \
    --label "org.opencontainers.image.revision=${REVISION}" \
    --label "org.opencontainers.image.source=https://github.com/modfin/epoxy" \
    --label "se.modularfinance.image.path=." \
    --no-cache \
    --push \
    --target epoxy \
    --platform linux/amd64,linux/arm64 \
    -f ./Dockerfile \
    -t ${IMAGE_NAME}:latest \
    -t ${IMAGE_NAME}:${VERSION} \
    .

docker buildx build --builder=${BUILDER} \
    --label "org.opencontainers.image.revision=${REVISION}" \
    --label "org.opencontainers.image.source=https://github.com/modfin/epoxy" \
    --label "se.modularfinance.image.path=." \
    --push \
    --target epoxy-slim \
    --platform linux/amd64,linux/arm64 \
    -f ./Dockerfile \
    -t ${IMAGE_NAME}-slim:latest \
    -t ${IMAGE_NAME}-slim:${VERSION} \
    .

docker buildx rm "${BUILDER}"
