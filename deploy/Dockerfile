FROM golang:1.26.10-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /cabinet-server ./cmd/cabinet-server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libatomic1 && rm -rf /var/lib/apt/lists/*
COPY --from=build /cabinet-server /usr/local/bin/cabinet-server
WORKDIR /data
EXPOSE 9527 9528
ENTRYPOINT ["cabinet-server", "-data-dir", "/data"]
