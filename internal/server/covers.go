package server

import (
	"io"
	"net/http"
	"strings"

	"cdc/internal/cover"
)

func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("id"), ".svg")
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.WriteString(w, cover.SVG(name))
}
