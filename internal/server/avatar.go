package server

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"

	"cdc/internal/identicon"
)

func (s *Server) handleAvatar(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("username"), ".svg")
	writeSVG(w, r, identicon.IdenticonSVG(name))
}

// writeSVG sirve un SVG generado con ETag: el navegador revalida con
// If-None-Match y un 304 evita regenerar y transferir la imagen.
func writeSVG(w http.ResponseWriter, r *http.Request, svg string) {
	sum := sha256.Sum256([]byte(svg))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml")
	h.Set("Cache-Control", "public, max-age=86400")
	h.Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	io.WriteString(w, svg)
}
