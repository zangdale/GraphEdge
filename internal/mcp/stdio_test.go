package mcpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log"
	"path/filepath"
	"testing"
	"time"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

func TestStdioInitialize(t *testing.T) {
	store, err := db.Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "stdio.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()

	stdio := mcpserver.NewStdioServer(NewMCPServer(store))
	stdio.SetErrorLogger(log.New(io.Discard, "", 0))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = stdio.Listen(ctx, stdinR, stdoutW)
		_ = stdoutW.Close()
	}()

	initReq := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"clientInfo": map[string]any{
				"name":    "test",
				"version": "1.0.0",
			},
		},
	}
	b, err := json.Marshal(initReq)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stdinW.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}

	lineCh := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stdoutR)
		if sc.Scan() {
			lineCh <- sc.Text()
		} else {
			lineCh <- ""
		}
	}()

	var line string
	select {
	case line = <-lineCh:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for initialize response")
	}
	if line == "" {
		t.Fatal("empty response")
	}
	var resp struct {
		Result struct {
			ServerInfo struct {
				Name string `json:"name"`
			} `json:"serverInfo"`
		} `json:"result"`
		Error any `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		t.Fatalf("parse response: %v line=%s", err, line)
	}
	if resp.Error != nil {
		t.Fatalf("rpc error: %v", resp.Error)
	}
	if resp.Result.ServerInfo.Name != "graphedge" {
		t.Fatalf("unexpected server name: %q", resp.Result.ServerInfo.Name)
	}

	cancel()
	<-done
}