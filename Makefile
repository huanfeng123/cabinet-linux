# Linux 服务端：无需桌面、CGO、MinGW 或 Android SDK。
GO ?= go
VERSION := $(shell cat VERSION)
.PHONY: build test vet package
build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w -X cabinet/internal/server.Version=$(VERSION)" -o dist/cabinet-server ./cmd/cabinet-server
test:
	$(GO) test -race -timeout 60s ./...
vet:
	$(GO) vet ./...
package:
	CABINET_BUILD_GO=$(GO) sh scripts/package-linux.sh
