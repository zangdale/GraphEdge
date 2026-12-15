BIN_DIR   := bin
BIN       := $(BIN_DIR)/graphedge
PKG       := ./cmd/graphedge
CONFIG    := $(BIN_DIR)/config.json
GO        ?= go
export GOTOOLCHAIN ?= auto

.PHONY: all build run seed-demo mcp-stdio test tidy clean help

all: build

help:
	@echo "make build   编译到 $(BIN)"
	@echo "make run       启动服务（-config $(CONFIG)）"
	@echo "make seed-demo   写入 10 条演示图边"
	@echo "make mcp-stdio   MCP stdio 模式（供 Cursor 等本地启动）"
	@echo "make test    单元测试"
	@echo "make tidy    go mod tidy"
	@echo "make clean   删除编译产物"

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