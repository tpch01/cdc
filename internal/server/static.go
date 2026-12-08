package server

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"strings"

	"cdc/web"
)

type embeddedStatic struct {
	content []byte
	etag    string
	ct      string
}

// staticMIME mapea cada asset embebido a su content-type; un test verifica
// que no falte ninguno.
var staticMIME = map[string]string{
	"css/style.css":       "text/css; charset=utf-8",
	"js/htmx.min.js":      "text/javascript; charset=utf-8",
	"js/htmx-errors.js":   "text/javascript; charset=utf-8",
	"js/comment-links.js": "text/javascript; charset=utf-8",
	"js/header.js":        "text/javascript; charset=utf-8",
	"js/theme.js":         "text/javascript; charset=utf-8",
}

// staticHandler sirve los assets embebidos con ETag: el navegador revalida
// con If-None-Match (304) en cada recarga, así los cambios de CSS/JS
// aparecen siempre sin hard-refresh y sin re-descargar el archivo.
func (s *Server) staticHandler() http.Handler {
	sub, err := fs.Sub(web.Static, "static")
	if err != nil {
		panic(err)
	}
	files := map[string]*embeddedStatic{}
	for name, ct := range staticMIME {
		b, err := fs.ReadFile(sub, name)
		if err != nil {
			panic(err)
		}
		h := sha256.Sum256(b)
		files[name] = &embeddedStatic{content: b, etag: `"` + hex.EncodeToString(h[:8]) + `"`, ct: ct}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := files[strings.TrimPrefix(r.URL.Path, "/static/")]
		if !ok {
			s.notFound(w, r)
			return
		}
		if r.Header.Get("If-None-Match") == f.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
		w.Header().Set("ETag", f.etag)
		w.Header().Set("Content-Type", f.ct)
		if r.Method != http.MethodHead {
			w.Write(f.content)
		}
	})
}
