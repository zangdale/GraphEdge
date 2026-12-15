package mcpapi

import (
	"net/http"
	"path/filepath"
	"testing"

	"gitlab-wscn.awtmt.com/aicoding/graphedge/config"
	"gitlab-wscn.awtmt.com/aicoding/graphedge/internal/db"
)

func TestMatchAccessToken(t *testing.T) {
	if matchAccessToken("", "secret", nil) {
		t.Fatal("empty should fail")
	}
	if !matchAccessToken("secret", "secret", nil) {
		t.Fatal("config token should pass")
	}
	if matchAccessToken("other", "secret", nil) {
		t.Fatal("wrong token should fail")
	}
}

func TestAuthorizeMCPRequiresAPIKeys(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer secret")
	if authorizeMCP(req, "secret", nil) {
		t.Fatal("nil store / empty keys should deny even with config token")
	}

	store, err := db.Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "mcp-empty.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	if authorizeMCP(req, "secret", store) {
		t.Fatal("empty api key list should deny mcp")
	}
	req2, _ := http.NewRequest(http.MethodPost, "/mcp", nil)
	if authorizeMCP(req2, "", store) {
		t.Fatal("empty list and no token should deny")
	}
}

func TestAuthorizeMCPHeaderAndQuery(t *testing.T) {
	store, err := db.Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "mcp-auth.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := store.CreateAPIKey("bootstrap", ""); err != nil {
		t.Fatal(err)
	}

	req, _ := http.NewRequest(http.MethodPost, "/mcp", nil)
	if authorizeMCP(req, "secret", store) {
		t.Fatal("missing token should fail when keys exist")
	}
	req.Header.Set("Authorization", "Bearer secret")
	if !authorizeMCP(req, "secret", store) {
		t.Fatal("bearer config token should pass when keys exist")
	}
	req.Header.Set("Authorization", "secret")
	if !authorizeMCP(req, "secret", store) {
		t.Fatal("raw token should pass")
	}
	req.Header.Del("Authorization")
	req, _ = http.NewRequest(http.MethodPost, "/mcp?token=secret", nil)
	if !authorizeMCP(req, "secret", store) {
		t.Fatal("query token should pass")
	}
}

func TestAuthorizeMCPDatabaseKey(t *testing.T) {
	store, err := db.Open(config.Database{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "mcp-apikey.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	key, err := store.CreateAPIKey("mcp", "")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, "/mcp", nil)
	if authorizeMCP(req, "", store) {
		t.Fatal("db keys should require token")
	}
	req.Header.Set("Authorization", "Bearer "+key.Key)
	if !authorizeMCP(req, "config-secret", store) {
		t.Fatal("db key should pass even if config token differs")
	}
	req, _ = http.NewRequest(http.MethodPost, "/mcp?token="+key.Key, nil)
	if !authorizeMCP(req, "", store) {
		t.Fatal("db key via query")
	}
}
