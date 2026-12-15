package web

import "net/http"

func (s *Server) withAuth(next http.Handler) http.Handler {
	return next
}