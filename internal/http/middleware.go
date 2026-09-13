package http

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"cdc/internal/auth"
	"cdc/internal/models"
	"cdc/web"
)

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return s.withSession(s.withCSRF(s.withGzip(s.withRecover(logger(next)))))
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				http.Error(w, "error interno", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user *models.User
		if c, err := r.Cookie(auth.CookieName); err == nil {
			if sess, ok := auth.VerifySession(s.secret, c.Value); ok {
				var u models.User
				if err := s.db.First(&u, sess.UserID).Error; err == nil {
					user = &u
				}
			}
		}
		ctx := context.WithValue(r.Context(), ctxKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) withCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if user := ctxUser(r); user != nil {
				token := r.FormValue("csrf")
				if token == "" {
					token = r.Header.Get("X-CSRF-Token")
				}
				if !auth.ValidCSRF(s.secret, user.ID, token) {
					http.Error(w, "csrf inválido", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	zw *gzip.Writer
}

func (g *gzipWriter) Write(b []byte) (int, error) { return g.zw.Write(b) }

func (g *gzipWriter) WriteHeader(code int) {
	g.Header().Del("Content-Length")
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Flush() {
	g.zw.Flush()
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *Server) withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		zw := gzip.NewWriter(w)
		defer zw.Close()
		gw := &gzipWriter{ResponseWriter: w, zw: zw}
		next.ServeHTTP(gw, r)
	})
}

type embeddedStatic struct {
	content []byte
	etag    string
	ct      string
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
	for name, ct := range map[string]string{
		"css/style.css":  "text/css; charset=utf-8",
		"js/htmx.min.js": "text/javascript; charset=utf-8",
	} {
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
			http.NotFound(w, r)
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