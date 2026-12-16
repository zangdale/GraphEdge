package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
	mcpapi "gitlab-wscn.awtmt.com/aicoding/graphedge/internal/mcp"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/version"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/web"
)

func main() {
	configPath := flag.String("config", "", "config json path")
	seedDemo := flag.Bool("seed-demo", false, "insert 10 demo graph edges then exit")
	mcpStdio := flag.Bool("mcp-stdio", false, "run MCP on stdin/stdout (no HTTP server)")
	flag.Parse()

	if *mcpStdio {
		log.SetOutput(os.Stderr)
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))
	}

	cfg := config.InitConfig(*configPath)
	if cfg == nil {
		os.Exit(1)
	}
	slog.Info(version.Name+" starting", "slug", version.Slug, "version", version.Display())

	store, err := db.Open(cfg.Database)
	if err != nil {
		slog.Error("open db", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	if *seedDemo {
		created, skipped, err := store.SeedDemoGraphEdges()
		if err != nil {
			slog.Error("seed demo", "error", err)
			os.Exit(1)
		}
		slog.Info("seed demo done", "created", created, "skipped", skipped)
		return
	}

	if *mcpStdio {
		slog.Info("mcp stdio listening")
		if err := mcpapi.RunStdio(store); err != nil {
			slog.Error("mcp stdio", "error", err)
			os.Exit(1)
		}
		return
	}

	srv, err := web.New(store, cfg)
	if err != nil {
		slog.Error("init web", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	httpSrv := &http.Server{Addr: cfg.Listen, Handler: srv.Handler()}
	go func() {
		slog.Info("http listen", "addr", cfg.Listen)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}