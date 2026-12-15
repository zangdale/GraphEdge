package mcpapi

import (
	"log"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

// RunStdio 在 stdin/stdout 上提供 MCP 协议（JSON-RPC）；日志与错误写入 stderr。
func RunStdio(store *db.Store) error {
	core := NewMCPServer(store)
	return mcpserver.ServeStdio(core,
		mcpserver.WithErrorLogger(log.New(os.Stderr, "graphedge-mcp ", log.LstdFlags)),
	)
}