package mcpapi

import (
	"path/filepath"
	"testing"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

func TestListToolCatalog(t *testing.T) {
	store, err := db.Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "mcp-catalog.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	tools := ListToolCatalog(store)
	if len(tools) < 5 {
		t.Fatalf("expected graph edge tools, got %d", len(tools))
	}
	for i := 1; i < len(tools); i++ {
		if tools[i-1].Name > tools[i].Name {
			t.Fatalf("not sorted: %s > %s", tools[i-1].Name, tools[i].Name)
		}
	}
	names := map[string]bool{}
	for _, tool := range tools {
		if tool.Name == "" || tool.Description == "" {
			t.Fatalf("incomplete tool: %+v", tool)
		}
		names[tool.Name] = true
	}
	for _, want := range []string{
		"list_graph_edges", "get_graph_edge", "add_graph_edge", "update_graph_edge", "remove_graph_edge",
	} {
		if !names[want] {
			t.Fatalf("missing tool %s", want)
		}
	}
}