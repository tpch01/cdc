package server

import (
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"cdc/internal/db"
)

func TestIPLimiterWindow(t *testing.T) {
	l := newIPLimiter(3, time.Minute)
	now := time.Now()

	for i := 0; i < 3; i++ {
		if !l.allow("1.2.3.4", now) {
			t.Fatalf("intento %d dentro de la ventana debería pasar", i+1)
		}
	}
	if l.allow("1.2.3.4", now) {
		t.Fatal("el cuarto intento en la misma ventana debería ser rechazado")
	}
	if !l.allow("1.2.3.4", now.Add(2*time.Minute)) {
		t.Fatal("pasada la ventana el intento debería pasar")
	}
	if !l.allow("5.6.7.8", now) {
		t.Fatal("una IP distinta no debería verse afectada")
	}
}

func TestIPLimiterSweepsStaleIPs(t *testing.T) {
	l := newIPLimiter(1, time.Minute)
	now := time.Now()
	l.allow("9.9.9.9", now.Add(-2*time.Minute))

	l.sweep(now.Add(-time.Minute))

	if _, ok := l.stamps["9.9.9.9"]; ok {
		t.Fatal("la IP vieja debería haberse barrido")
	}
	if !l.allow("9.9.9.9", now) {
		t.Fatal("después del barrido la IP debería poder intentar de nuevo")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:5432"
	if got := clientIP(r); got != "10.0.0.1" {
		t.Fatalf("sin proxy: got %q", got)
	}

	r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.2")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Fatalf("con XFF: got %q", got)
	}

	r.Header.Del("X-Forwarded-For")
	r.RemoteAddr = "sin-puerto"
	if got := clientIP(r); got != "sin-puerto" {
		t.Fatalf("sin puerto: got %q", got)
	}
}

func TestLoginRateLimited(t *testing.T) {
	gdb := db.OpenTest(t)
	s := NewServer(gdb, []byte("test-secret"))
	ts := httptest.NewServer(s)
	defer ts.Close()
	c := &stdhttp.Client{}

	post := func() int {
		res, err := c.PostForm(ts.URL+"/login", url.Values{"username": {"noexiste"}, "password": {"x"}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}

	for i := 0; i < authLimitMax; i++ {
		if st := post(); st != stdhttp.StatusUnprocessableEntity {
			t.Fatalf("intento %d: status %d, se esperaba 422", i+1, st)
		}
	}
	if st := post(); st != stdhttp.StatusTooManyRequests {
		t.Fatalf("pasado el límite debería dar 429, status=%d", st)
	}
}
