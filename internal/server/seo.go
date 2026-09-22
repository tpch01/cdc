package server

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	base := s.siteURL(r)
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
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(b.String()))
}
