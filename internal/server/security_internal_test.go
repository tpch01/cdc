package server

import (
	"net/http/httptest"
	"testing"
)

func TestIsHTTPS(t *testing.T) {
	plain := httptest.NewRequest("GET", "/", nil)
	if isHTTPS(plain) {
		t.Fatal("HTTP plano no debería detectarse como HTTPS")
	}
	plain.Header.Set("X-Forwarded-Proto", "https")
	if !isHTTPS(plain) {
		t.Fatal("X-Forwarded-Proto https debería detectarse")
	}
	tlsReq := httptest.NewRequest("GET", "https://example.com/", nil)
	if !isHTTPS(tlsReq) {
		t.Fatal("TLS directo debería detectarse")
	}
}
