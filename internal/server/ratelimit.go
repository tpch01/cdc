package server

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	authLimitWindow = time.Minute
	authLimitMax    = 10
	authLimitMaxIPs = 2048
)

// ipLimiter limita peticiones por IP con una ventana deslizante aproximada:
// admite hasta max intentos dentro de la ventana, y barre IPs viejas cuando
// el mapa crece mucho para no retener memoria de forma indefinida.
type ipLimiter struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	stamps map[string][]time.Time
}

func newIPLimiter(max int, window time.Duration) *ipLimiter {
	return &ipLimiter{window: window, max: max, stamps: make(map[string][]time.Time)}
}

func (l *ipLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	if len(l.stamps) > authLimitMaxIPs {
		l.sweep(cutoff)
	}
	stamps := l.stamps[ip]
	keep := stamps[:0]
	for _, t := range stamps {
		if !t.Before(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= l.max {
		l.stamps[ip] = keep
		return false
	}
	l.stamps[ip] = append(keep, now)
	return true
}

func (l *ipLimiter) sweep(cutoff time.Time) {
	for ip, stamps := range l.stamps {
		keep := stamps[:0]
		for _, t := range stamps {
			if !t.Before(cutoff) {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(l.stamps, ip)
		} else {
			l.stamps[ip] = keep
		}
	}
}

// clientIP devuelve la IP del cliente, respetando X-Forwarded-For cuando hay
// un reverse proxy delante (primer salto, el único que el proxy controla).
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
