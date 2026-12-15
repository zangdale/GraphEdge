package auth

import (
	"net/http"
	"testing"
)

func TestRequestToken(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/x?token=fromquery", nil)
	if RequestToken(req) != "fromquery" {
		t.Fatal("query")
	}
	req.Header.Set("Authorization", "Bearer fromhdr")
	if RequestToken(req) != "fromhdr" {
		t.Fatal("bearer wins")
	}
	req.Header.Set("Authorization", "rawtok")
	if RequestToken(req) != "rawtok" {
		t.Fatal("raw")
	}
}
