package server

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cdc/internal/models"
)

// siteURL devuelve la URL pública del sitio: CDC_BASE_URL si está definida
// (robots y sitemap no dependen así del header Host, que controla el cliente)
// o, en su defecto, el esquema y host del request.
func (s *Server) siteURL(r *http.Request) string {
	if s.baseURL != "" {
		return s.baseURL
	}
	scheme := "http"
	if s.isHTTPS(r) {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	const robots = "User-agent: *\nAllow: /\n" +
		"Disallow: /login\nDisallow: /register\nDisallow: /logout\n" +
		"Disallow: /settings\nDisallow: /mensajes\nDisallow: /notificaciones\n" +
		"Disallow: /buscar\n\nSitemap: %s/sitemap.xml\n"
	fmt.Fprintf(w, robots, s.siteURL(r))
}

// sitemapTTL es cuánto se reutiliza el XML generado: sin caché, cada visita
// del crawler dispara tres consultas de hasta 5000 filas.
const sitemapTTL = time.Hour

// sitemapEntry es el XML cacheado de una URL base.
type sitemapEntry struct {
	body string
	at   time.Time
}

// cachedSitemap devuelve el XML si sigue vigente.
func (s *Server) cachedSitemap(base string) (string, bool) {
	s.sitemapMu.Lock()
	defer s.sitemapMu.Unlock()
	e, ok := s.sitemapCache[base]
	if !ok || time.Since(e.at) > sitemapTTL {
		return "", false
	}
	return e.body, true
}

// storeSitemap guarda el XML generado; el mapa está acotado porque con
// CDC_BASE_URL vacío la clave sale del header Host, que controla el cliente.
func (s *Server) storeSitemap(base, body string) {
	s.sitemapMu.Lock()
	defer s.sitemapMu.Unlock()
	if s.sitemapCache == nil {
		s.sitemapCache = make(map[string]sitemapEntry)
	}
	if len(s.sitemapCache) >= 16 {
		clear(s.sitemapCache)
	}
	s.sitemapCache[base] = sitemapEntry{body: body, at: time.Now()}
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	base := s.siteURL(r)
	if cached, ok := s.cachedSitemap(base); ok {
		writeSitemap(w, cached)
		return
	}
	urls := []string{base + "/"}

	var users []models.User
	noindex, err := s.noindexUserIDs()
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	usersQuery := s.db.Order("id ASC").Limit(5000)
	if len(noindex) > 0 {
		usersQuery = usersQuery.Where("id NOT IN ?", noindex)
	}
	if err := usersQuery.Find(&users).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, u := range users {
		urls = append(urls, base+"/u/"+u.Username)
	}
	var comms []models.Community
	if err := s.db.Order("id ASC").Limit(5000).Find(&comms).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, c := range comms {
		urls = append(urls, base+"/c/"+c.Slug)
	}
	var posts []models.Post
	if err := s.db.Order("id DESC").Limit(5000).Find(&posts).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, p := range posts {
		urls = append(urls, base+"/posts/"+strconv.FormatUint(uint64(p.ID), 10))
	}

	var b strings.Builder
	b.WriteString(xml.Header)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, u := range urls {
		b.WriteString("<url><loc>")
		_ = xml.EscapeText(&b, []byte(u))
		b.WriteString("</loc></url>")
	}
	b.WriteString("</urlset>")
	body := b.String()
	s.storeSitemap(base, body)
	writeSitemap(w, body)
}

// writeSitemap emite el XML con sus headers de caché.
func writeSitemap(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(body))
}
