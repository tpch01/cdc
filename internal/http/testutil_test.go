package http_test

import (
	stdhttp "net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/db"
	apphttp "cdc/internal/http"
)

var testSecret = []byte("test-secret")

func newTestServer(t *testing.T) (*apphttp.Server, *gorm.DB) {
	t.Helper()
	gdb := db.OpenTest(t)
	return apphttp.NewServer(gdb, testSecret), gdb
}

func newClient(t *testing.T, s *apphttp.Server) (*stdhttp.Client, string) {
	t.Helper()
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &stdhttp.Client{
		Jar: jar,
		CheckRedirect: func(req *stdhttp.Request, via []*stdhttp.Request) error {
			return stdhttp.ErrUseLastResponse
		},
	}, ts.URL
}

var csrfRe = regexp.MustCompile(`name="csrf" content="([^"]+)"`)

func getCSRF(t *testing.T, body string) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no se encontró el token csrf en el body")
	}
	return m[1]
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}