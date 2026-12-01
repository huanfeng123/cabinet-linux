FROM golang:1.26.10-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X cabinet/internal/server.Version=$(cat VERSION)" -o /cabinet-server ./cmd/cabinet-server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libatomic1 p7zip-full && rm -rf /var/lib/apt/lists/*
COPY --from=build /cabinet-server /usr/local/bin/cabinet-server
WORKDIR /data
EXPOSE 9527 9528
ENTRYPOINT ["cabinet-server", "-data-dir", "/data"]
