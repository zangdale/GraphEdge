package mcpapi

import (
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/version"
)

func NewMCPServer(store *db.Store) *mcpserver.MCPServer {
	s := mcpserver.NewMCPServer(version.Name, "1.0.0",
		mcpserver.WithToolCapabilities(true),
	)
	addGraphEdgeTools(s, store)
	return s
}

func toolResult(result any, err error) (*mcp.CallToolResult, error) {
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultStructured(result, string(raw)), nil
}