package auth

import (
	"net/http"
	"strings"
)

// RequestToken 从 Authorization Bearer / 原始 Authorization / ?token= 读取访问密钥。
func RequestToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(authz, "Bearer ") {
		if v := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer ")); v != "" {
			return v
		}
	} else if authz != "" {
		return authz
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}
