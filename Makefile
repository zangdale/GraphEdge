BIN_DIR   := bin
BIN       := $(BIN_DIR)/graphedge
PKG       := ./cmd/graphedge
CONFIG    := $(BIN_DIR)/config.json
GO        ?= go
export GOTOOLCHAIN ?= auto

.PHONY: all build run seed-demo mcp-stdio test tidy clean help docker-build docker-up docker-down docker-seed-demo docker-linux-bin docker-up-fast

DOCKER_COMPOSE ?= docker compose
export DOCKER_BUILDKIT ?= 1
# 与 Docker 运行平台一致：Apple Silicon 多为 arm64，Intel/部分虚拟机为 amd64
LINUX_GOARCH ?= amd64
DIST_LINUX_BIN := dist/graphedge-linux-$(LINUX_GOARCH)

all: build

help:
	@echo "make build   编译到 $(BIN)"
	@echo "make run       启动服务（-config $(CONFIG)）"
	@echo "make seed-demo   写入 10 条演示图边"
	@echo "make mcp-stdio   MCP stdio 模式（供 Cursor 等本地启动）"
	@echo "make test    单元测试"
	@echo "make tidy    go mod tidy"
	@echo "make clean   删除编译产物"
	@echo "make docker-build / docker-up / docker-down   本地 Docker 部署"
	@echo "make docker-up-fast   本机交叉编译后仅打运行镜像（跳过容器内 go build）"

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN) $(PKG)

run: build
	$(BIN) -config $(CONFIG)

seed-demo: build
	$(BIN) -config $(CONFIG) -seed-demo

mcp-stdio: build
	$(BIN) -config $(CONFIG) -mcp-stdio

test:
	$(GO) test ./internal/... ./config/... ./cmd/...

tidy:
	$(GO) mod tidy

clean:
	rm -f $(BIN)

docker-build:
	$(DOCKER_COMPOSE) build

docker-up:
	$(DOCKER_COMPOSE) up -d --build

docker-down:
	$(DOCKER_COMPOSE) down

docker-seed-demo:
	$(DOCKER_COMPOSE) run --rm --entrypoint /app/graphedge graphedge -config /app/config.json -seed-demo

docker-linux-bin:
	@mkdir -p dist
	GOOS=linux GOARCH=$(LINUX_GOARCH) CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_LINUX_BIN) $(PKG)

docker-up-fast: docker-linux-bin
	$(DOCKER_COMPOSE) -f docker-compose.yml -f docker-compose.fast.yml up -d --build