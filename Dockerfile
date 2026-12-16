# syntax=docker/dockerfile:1

FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/golang:1.25.7-bookworm AS build

ENV GOPROXY=https://goproxy.cn,direct \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    GOFLAGS=-buildvcs=false \
    GOMODCACHE=/go/pkg/mod \
    GOCACHE=/root/.cache/go-build

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod,sharing=locked \
    --mount=type=cache,target=/root/.cache/go-build,sharing=locked \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod,sharing=locked \
    --mount=type=cache,target=/root/.cache/go-build,sharing=locked \
    go build -trimpath -ldflags="-s -w" -o /out/graphedge ./cmd/graphedge

FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/debian:bookworm-slim

# 运行镜像仅需 CA；从构建阶段 bookworm 复制，避免 apt update（国内仍常需数分钟）
COPY --from=build /etc/ssl/certs/ /etc/ssl/certs/

RUN useradd -r -u 10001 -g nogroup -d /app -s /usr/sbin/nologin app

WORKDIR /app

COPY --from=build /out/graphedge /app/graphedge
COPY config.docker.json /app/config.json

RUN mkdir -p /app/data && chown -R app:nogroup /app

USER app

EXPOSE 7788

ENTRYPOINT ["/app/graphedge"]
CMD ["-config", "/app/config.json"]