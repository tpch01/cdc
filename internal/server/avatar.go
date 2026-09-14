package server

import (
	"io"
	"net/http"
	"strings"

	"cdc/internal/identicon"
)

func (s *Server) handleAvatar(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("username"), ".svg")
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	io.WriteString(w, identicon.IdenticonSVG(name))
}
