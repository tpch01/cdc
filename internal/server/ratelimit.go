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

	createLimitWindow = time.Hour
	createLimitMax    = 5

	// Las sugerencias se disparan mientras se tipea (debounce de 250 ms): el
	// tope es holgado para una persona y corta el martilleo automatizado.
	searchLimitWindow = time.Minute
	searchLimitMax    = 90

	messageLimitWindow = time.Hour
	messageLimitMax    = 20

	// Cambiar la contraseña o borrar la cuenta son acciones sensibles: pocos
	// intentos por hora alcanzan para una persona.
	accountLimitWindow = time.Hour
	accountLimitMax    = 10

	// Publicar posts y comentarios: un tope holgado para una persona que
	// conversa y corto para un flood automatizado.
	contentLimitWindow = time.Hour
	contentLimitMax    = 60

	// Acciones sobre contenido (votar, guardar, ocultar, seguir, bloquear):
	// se hacen en ráfaga al recorrer un hilo, así que el tope es más alto.
	actionLimitWindow = time.Hour
	actionLimitMax    = 600
)

func (s *Server) withContentRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.contentLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiadas publicaciones seguidas, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (s *Server) withActionRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.actionLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiadas acciones seguidas, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (s *Server) withAccountRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.accountLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiados intentos sobre la cuenta, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (s *Server) withMessageRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.messageLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiados mensajes seguidos, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (s *Server) withSearchRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.searchLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiadas búsquedas seguidas, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

func (s *Server) withCreateRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.createLimit.allow(s.clientIP(r), time.Now()) {
			http.Error(w, "demasiadas comunidades seguidas, esperá un momento", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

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
		if len(l.stamps) > authLimitMaxIPs {
			// Presión de IPs (p. ej. X-Forwarded-For falsificado): mejor
			// perder el estado del limitador que crecer sin tope.
			clear(l.stamps)
		}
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

// clientIP devuelve la IP del cliente. Solo respeta X-Forwarded-For con
// CDC_TRUST_PROXY=1 (primer salto, el único que el proxy controla): sin un
// proxy confiable el header lo controla el atacante y permitiría rotar IPs
// para esquivar el rate limit.
func (s *Server) clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); s.trustProxy && xff != "" {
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
