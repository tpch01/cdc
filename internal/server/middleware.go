package server

import (
	"compress/gzip"
	"context"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return chain(next,
		s.withSecurityHeaders, // headers incluso en rechazos tempranos
		withBodyLimit,
		s.logger,      // loguea todo con status, incluidas las respuestas 4xx de CSRF/rate limit
		s.withRecover, // los panics de sesión/CSRF/gzip también dan 500
		s.withGzip,
		s.withSession,
		s.withCSRF,
	)
}

// chain aplica los middlewares en orden: el primero de la lista es el más
// externo y el último envuelve al handler.
func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' data:; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		if s.isHTTPS(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// isHTTPS detecta TLS directo o terminado en un reverse proxy confiable:
// X-Forwarded-Proto solo cuenta con CDC_TRUST_PROXY (ADR-13), igual que la IP
// del rate limit. De acá salen el flag Secure de las cookies y HSTS.
func (s *Server) isHTTPS(r *http.Request) bool {
	return r.TLS != nil || (s.trustProxy && r.Header.Get("X-Forwarded-Proto") == "https")
}

// maxBodyBytes acota el cuerpo de los POST: sin límite, FormValue puede
// parsear multipart de hasta 32 MiB por request.
const maxBodyBytes = 1 << 20

func withBodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// statusWriter recuerda el status para el access log: sin esto un 403 o un
// 500 se ven igual que un 200 en los logs.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (s *Server) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		status := sw.status
		if status == 0 {
			status = http.StatusOK
		}
		log.Printf("%s %s %d %s %s", r.Method, r.URL.Path, status, time.Since(start), s.clientIP(r))
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v\n%s", rec, debug.Stack())
				s.renderError(w, r, http.StatusInternalServerError, "algo salió mal")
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
				switch err := s.db.First(&u, sess.UserID).Error; {
				case err == nil:
					if u.SessionVersion == sess.Version {
						user = &u
					}
				case errors.Is(err, gorm.ErrRecordNotFound):
					// Usuario borrado o sesión vieja: sigue como anónimo.
				default:
					// Un fallo de la base no es una sesión inválida: sin esto,
					// un error transitorio deslogueaba en silencio.
					log.Printf("sesión: leer usuario %d: %v", sess.UserID, err)
					s.serverError(w, r, err)
					return
				}
			}
		}
		if user != nil && models.Now()-user.LastSeen > presenceWindow {
			now := models.Now()
			if err := s.db.Model(&models.User{}).Where("id = ?", user.ID).
				UpdateColumn("last_seen", now).Error; err == nil {
				user.LastSeen = now
			}
		}
		ctx := context.WithValue(r.Context(), ctxKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

const (
	presenceWindow = 60  // throttle de escritura de last_seen
	onlineWindow   = 300 // ventana para considerar a alguien online
)

// withCSRF valida el token en todo POST. El token es HMAC(secret, userID), con
// 0 para los anónimos (login y registro usan el token anónimo): sin él, un
// sitio externo puede forzar un login ajeno (login CSRF).
func (s *Server) withCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			token := r.FormValue("csrf")
			if token == "" {
				token = r.Header.Get("X-CSRF-Token")
			}
			if !auth.ValidCSRF(s.secret, currentUserID(r), token) {
				http.Error(w, "csrf inválido", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withAuthRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiados intentos, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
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
