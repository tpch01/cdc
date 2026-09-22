package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsHTTPS(t *testing.T) {
	direct := &Server{}
	plain := httptest.NewRequest("GET", "/", nil)
	if direct.isHTTPS(plain) {
		t.Fatal("HTTP plano no debería detectarse como HTTPS")
	}
	plain.Header.Set("X-Forwarded-Proto", "https")
	if direct.isHTTPS(plain) {
		t.Fatal("sin TrustProxy, X-Forwarded-Proto no debería alcanzar")
	}
	trusted := &Server{trustProxy: true}
	if !trusted.isHTTPS(plain) {
		t.Fatal("con TrustProxy, X-Forwarded-Proto https debería detectarse")
	}
	tlsReq := httptest.NewRequest("GET", "https://example.com/", nil)
	if !direct.isHTTPS(tlsReq) {
		t.Fatal("TLS directo debería detectarse")
	}
}

func TestWithRecoverCatchesPanic(t *testing.T) {
	s := &Server{}
	h := s.withRecover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("un panic debería dar 500, status=%d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "error interno") {
		t.Fatalf("mensaje inesperado: %q", w.Body.String())
	}
}
