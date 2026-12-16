package web

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	mcpapi "gitlab-wscn.awtmt.com/aicoding/graphedge/internal/mcp"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/version"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static
var staticRoot embed.FS

type Server struct {
	store *db.Store
	mcp   *config.McpServerConfig
	tpl   *template.Template
}

func New(store *db.Store, cfg *config.Config) (*Server, error) {
	tpl, err := template.ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	var mcpCfg *config.McpServerConfig
	if cfg != nil {
		mcpCfg = cfg.Mcp
	}
	return &Server{store: store, mcp: mcpCfg, tpl: tpl}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	if sub, err := fs.Sub(staticRoot, "static"); err == nil {
		mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	}
	mux.HandleFunc("GET /{$}", s.graphEdgesPage)
	mux.HandleFunc("GET /graph-edges/entity", s.graphEntityPage)
	mux.HandleFunc("GET /graph-edges", s.graphEdgesPage)
	mux.HandleFunc("GET /apikeys", s.apiKeysPage)
	mux.HandleFunc("GET /mcp-docs", s.mcpDocsPage)
	mux.HandleFunc("GET /api/apikeys", s.listAPIKeys)
	mux.HandleFunc("POST /api/apikeys", s.createAPIKey)
	mux.HandleFunc("PUT /api/apikeys/{id}", s.updateAPIKey)
	mux.HandleFunc("DELETE /api/apikeys/{id}", s.deleteAPIKey)
	mux.HandleFunc("GET /api/graph-edges/subgraph", s.getGraphSubgraph)
	mux.HandleFunc("GET /api/graph-edges", s.listGraphEdges)
	mux.HandleFunc("POST /api/graph-edges", s.createGraphEdge)
	mux.HandleFunc("GET /api/graph-edges/{id}", s.getGraphEdge)
	mux.HandleFunc("PUT /api/graph-edges/{id}", s.updateGraphEdge)
	mux.HandleFunc("DELETE /api/graph-edges/{id}", s.deleteGraphEdge)
	mcpapi.Mount(mux, s.store, s.mcp)
	return withAccessLog(s.withAuth(mux))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		slog.Info("http",
			"method", r.Method,
			"url", r.URL.RequestURI(),
			"status", sw.status,
			"ms", time.Since(start).Milliseconds(),
			"remote", r.RemoteAddr,
		)
	})
}

func (s *Server) pageData(r *http.Request) map[string]any {
	return map[string]any{
		"AppName": version.Name,
		"Slug":    version.Slug,
		"Version": version.Display(),
		"Nav":     requestNav(r),
	}
}

func requestNav(r *http.Request) string {
	if r == nil {
		return "graph-edges"
	}
	p := r.URL.Path
	switch {
	case p == "/apikeys" || strings.HasPrefix(p, "/apikeys/"):
		return "apikeys"
	case p == "/mcp-docs" || strings.HasPrefix(p, "/mcp-docs/"):
		return "mcp"
	case p == "/" || p == "/graph-edges" || strings.HasPrefix(p, "/graph-edges/"):
		return "graph-edges"
	default:
		return ""
	}
}

func (s *Server) renderPage(w http.ResponseWriter, r *http.Request, name string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.tpl.ExecuteTemplate(w, name, s.pageData(r))
}

func (s *Server) apiKeysPage(w http.ResponseWriter, r *http.Request) {
	s.renderPage(w, r, "apikeys.html")
}

func (s *Server) mcpDocsPage(w http.ResponseWriter, r *http.Request) {
	data := s.pageData(r)
	data["MCPEnabled"] = s.mcp != nil && s.mcp.Active()
	data["MCPPath"] = mcpapi.StreamableHTTPPath
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "127.0.0.1:7788"
	}
	data["MCPURL"] = scheme + "://" + host + mcpapi.StreamableHTTPPath
	data["Tools"] = mcpapi.ListToolCatalog(s.store)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, "mcp.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}