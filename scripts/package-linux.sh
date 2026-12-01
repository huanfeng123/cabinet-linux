#!/bin/sh
# 本地或 CI 打包，目标服务器只需解压运行。
set -eu
CABINET_BUILD_GO="${CABINET_BUILD_GO:-go}"
CABINET_BUILD_ARCH="${GOARCH:-amd64}"
CABINET_PACKAGE_DIR="dist/linux-${CABINET_BUILD_ARCH}"
mkdir -p "$CABINET_PACKAGE_DIR"
CABINET_BUILD_VERSION="$(cat VERSION)"
CGO_ENABLED=0 GOOS=linux GOARCH="$CABINET_BUILD_ARCH" "$CABINET_BUILD_GO" build -trimpath -ldflags="-s -w -X cabinet/internal/server.Version=$CABINET_BUILD_VERSION" -o "$CABINET_PACKAGE_DIR/cabinet-server" ./cmd/cabinet-server
CGO_ENABLED=0 GOOS=linux GOARCH="$CABINET_BUILD_ARCH" "$CABINET_BUILD_GO" build -trimpath -ldflags="-s -w -X cabinet/internal/server.Version=$CABINET_BUILD_VERSION" -o "$CABINET_PACKAGE_DIR/cabinet-smoke" ./cmd/cabinet-smoke
cp scripts/start-linux.sh "$CABINET_PACKAGE_DIR/start.sh"
cp deploy/Dockerfile.prebuilt "$CABINET_PACKAGE_DIR/Dockerfile"
cp docs/linux-server.md "$CABINET_PACKAGE_DIR/README.md"
cp deploy/compose.prebuilt.yaml "$CABINET_PACKAGE_DIR/compose.yaml"
cp deploy/cabinet-linux.service.example "$CABINET_PACKAGE_DIR/cabinet-linux.service.example"
cp VERSION "$CABINET_PACKAGE_DIR/VERSION"
cp LICENSE "$CABINET_PACKAGE_DIR/LICENSE"
printf "*\n!cabinet-server\n!Dockerfile\n" > "$CABINET_PACKAGE_DIR/.dockerignore"
chmod 755 "$CABINET_PACKAGE_DIR/start.sh"
tar -czf "dist/cabinet-server-linux-${CABINET_BUILD_ARCH}.tar.gz" -C "$CABINET_PACKAGE_DIR" .
