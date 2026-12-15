package mcpapi

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/mark3labs/mcp-go/server"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/auth"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

const StreamableHTTPPath = "/mcp"

func Mount(mux *http.ServeMux, store *db.Store, cfg *config.McpServerConfig) {
	if cfg == nil || !cfg.Active() {
		return
	}
	core := NewMCPServer(store)
	stream := server.NewStreamableHTTPServer(core, server.WithStateLess(true))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !authorizeMCP(r, cfg.Token, store) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
			return
		}
		stream.ServeHTTP(w, r)
	})
	mux.Handle(StreamableHTTPPath, handler)
	mux.Handle(StreamableHTTPPath+"/", handler)
	if !hasEnabledAPIKeys(store) {
		slog.Warn("MCP 已启用，但系统无可用 API Key，/mcp 将拒绝所有请求；请在 /apikeys 创建后使用")
	}
	slog.Info("MCP 已启用", "path", StreamableHTTPPath, "auth", true)
}

func hasEnabledAPIKeys(store *db.Store) bool {
	if store == nil {
		return false
	}
	n, err := store.CountEnabledAPIKeys()
	return err == nil && n > 0
}

func authorizeMCP(r *http.Request, cfgToken string, store *db.Store) bool {
	if !hasEnabledAPIKeys(store) {
		return false
	}
	return matchAccessToken(auth.RequestToken(r), cfgToken, store)
}

func matchAccessToken(got, cfgToken string, store *db.Store) bool {
	got = strings.TrimSpace(got)
	if got == "" {
		return false
	}
	if want := strings.TrimSpace(cfgToken); want != "" && got == want {
		return true
	}
	if store == nil {
		return false
	}
	ok, err := store.ValidAPIKey(got)
	return err == nil && ok
}