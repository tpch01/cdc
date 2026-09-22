package server

import (
	"net/http"
	"strings"

	"cdc/internal/cover"
)

func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("id"), ".svg")
	writeSVG(w, r, cover.SVG(name))
}
