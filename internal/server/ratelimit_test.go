package server

import (
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"cdc/internal/auth"
	"cdc/internal/dbtest"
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

func TestIPLimiterCapsMapSize(t *testing.T) {
	l := newIPLimiter(1, time.Minute)
	now := time.Now()
	for i := 0; i < authLimitMaxIPs+2; i++ {
		l.allow("10.0."+strconv.Itoa(i/256)+"."+strconv.Itoa(i%256), now)
	}
	if got := len(l.stamps); got > authLimitMaxIPs {
		t.Fatalf("el mapa de IPs debería quedar acotado, tiene %d entradas", got)
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:5432"
	r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.2")

	direct := &Server{}
	if got := direct.clientIP(r); got != "10.0.0.1" {
		t.Fatalf("sin proxy confiable debería ignorar XFF: got %q", got)
	}

	trusted := &Server{trustProxy: true}
	if got := trusted.clientIP(r); got != "203.0.113.9" {
		t.Fatalf("con proxy confiable debería tomar el primer salto: got %q", got)
	}

	r.Header.Del("X-Forwarded-For")
	r.RemoteAddr = "sin-puerto"
	if got := trusted.clientIP(r); got != "sin-puerto" {
		t.Fatalf("sin puerto: got %q", got)
	}
}

// loginStatus hace un POST /login con la XFF indicada y devuelve el status.
// Estos tests usan el secreto fijo de testSecret, así que el token anónimo se
// calcula directo: sin él el POST daría 403 antes del rate limit.
func loginStatus(t *testing.T, c *stdhttp.Client, baseURL, xff string) int {
	t.Helper()
	token := auth.CSRFToken([]byte("test-secret"), 0)
	body := url.Values{"username": {"noexiste"}, "password": {"x"}, "csrf": {token}}.Encode()
	req, _ := stdhttp.NewRequest("POST", baseURL+"/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Forwarded-For", xff)
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestLoginRateLimited(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	s := NewServer(gdb, []byte("test-secret"), Options{})
	ts := httptest.NewServer(s)
	defer ts.Close()
	c := &stdhttp.Client{}

	for i := 0; i < authLimitMax; i++ {
		if st := loginStatus(t, c, ts.URL, "203.0.113."+strconv.Itoa(i)); st != stdhttp.StatusUnprocessableEntity {
			t.Fatalf("intento %d: status %d, se esperaba 422", i+1, st)
		}
	}
	if st := loginStatus(t, c, ts.URL, "203.0.113.200"); st != stdhttp.StatusTooManyRequests {
		t.Fatalf("pasado el límite debería dar 429, status=%d", st)
	}
}

func TestLoginRateLimitHonorsXFFWhenTrusted(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	s := NewServer(gdb, []byte("test-secret"), Options{TrustProxy: true})
	ts := httptest.NewServer(s)
	defer ts.Close()
	c := &stdhttp.Client{}

	for i := 0; i < authLimitMax; i++ {
		if st := loginStatus(t, c, ts.URL, "198.51.100."+strconv.Itoa(i)); st != stdhttp.StatusUnprocessableEntity {
			t.Fatalf("intento %d: status %d, se esperaba 422", i+1, st)
		}
	}
	if st := loginStatus(t, c, ts.URL, "198.51.100.99"); st != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("con proxy confiable una IP nueva no debería estar limitada, status=%d", st)
	}
}
