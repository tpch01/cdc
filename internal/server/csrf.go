package server

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"net/http"

	"cdc/internal/auth"
)

type csrfNonceKey struct{}

type csrfNonce struct {
	value string
	fresh bool
}

func (s *Server) csrfCookieName(r *http.Request) string {
	if s.isHTTPS(r) {
		return "__Host-cdc_csrf"
	}
	return "cdc_csrf"
}

func (s *Server) csrfToken(r *http.Request) string {
	if uid := currentUserID(r); uid != 0 {
		return tokenOf(s.secret, uid)
	}
	nonce, _ := r.Context().Value(csrfNonceKey{}).(csrfNonce)
	if nonce.value == "" {
		return ""
	}
	return auth.AnonymousCSRFToken(s.secret, nonce.value)
}

func (s *Server) setCSRFCookie(w http.ResponseWriter, r *http.Request) {
	nonce, _ := r.Context().Value(csrfNonceKey{}).(csrfNonce)
	if !nonce.fresh {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     s.csrfCookieName(r),
		Value:    nonce.value,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) withCSRF(next http.Handler) http.Handler {
	var origins http.CrossOriginProtection
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := origins.Check(r); err != nil {
			http.Error(w, "origen inválido", http.StatusForbidden)
			return
		}
		if currentUserID(r) == 0 {
			var nonce csrfNonce
			if cookie, err := r.Cookie(s.csrfCookieName(r)); err == nil && len(cookie.Value) >= 26 {
				nonce.value = cookie.Value
			} else if r.Method == http.MethodGet || r.Method == http.MethodHead {
				nonce = csrfNonce{value: rand.Text(), fresh: true}
			}
			r = r.WithContext(context.WithValue(r.Context(), csrfNonceKey{}, nonce))
		}
		if r.Method == http.MethodPost {
			token := r.PostFormValue("csrf")
			if token == "" {
				token = r.Header.Get("X-CSRF-Token")
			}
			expected := s.csrfToken(r)
			if expected == "" || !hmac.Equal([]byte(expected), []byte(token)) {
				http.Error(w, "csrf inválido", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
