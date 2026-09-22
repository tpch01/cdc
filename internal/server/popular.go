package server

import (
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// popularTabs son las vistas de /popular: cada una ordena los posts de otra
// forma y pagina con el pager numerado.
var popularTabs = []struct{ Key, Label string }{
	{"recientes", "recientes"},
	{"puntos", "más puntos"},
	{"destacados", "destacados"},
	{"mejores", "mejores"},
}

// popularWindow es la ventana de "destacados": los posts creados en la última
// semana, ordenados por puntos.
const popularWindow = 7 * 24 * 3600

func isPopularTab(tab string) bool {
	for _, t := range popularTabs {
		if t.Key == tab {
			return true
		}
	}
	return false
}

func popularTabLinks(active string) []TabLink {
	tabs := make([]TabLink, 0, len(popularTabs))
	for _, t := range popularTabs {
		tabs = append(tabs, TabLink{
			Key:    t.Key,
			Label:  t.Label,
			URL:    "/popular?tab=" + t.Key,
			Active: t.Key == active,
		})
	}
	return tabs
}

func (s *Server) handlePopular(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if !isPopularTab(tab) {
		tab = popularTabs[0].Key
	}
	page := parsePage(r)
	uid := currentUserID(r)
	limit := limitOf(r)

	posts, total, err := s.popularPosts(tab, page, uid, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/popular?tab="+tab)
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	data := PopularData{
		Page:       s.page(r, "popular"),
		Tab:        tab,
		Tabs:       popularTabLinks(tab),
		Posts:      posts,
		Pagination: p,
	}
	data.Nav = "popular"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "popular", data, http.StatusOK)
}

// postsVisibleTo excluye los posts ocultos por el usuario logueado.
func postsVisibleTo(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
}

// popularTabQuery arma la página de una tab: recientes por fecha, "más puntos"
// por los puntos denormalizados (solo posts votados), "destacados" por puntos
// entre los creados en la última semana y "mejores" por cantidad de
// comentarios. Lo usa el test de índices.
func (s *Server) popularTabQuery(tab string, uid uint) *gorm.DB {
	base := func() *gorm.DB { return postsVisibleTo(s.db.Model(&models.Post{}), uid) }
	switch tab {
	case "puntos":
		return base().Where("posts.points > 0").Order("posts.points DESC, posts.id DESC")
	case "destacados":
		return base().
			Where("posts.created_at >= ?", models.Now()-popularWindow).
			Order("posts.points DESC, posts.id DESC")
	case "mejores":
		return base().
			Select("posts.*, (SELECT COUNT(*) FROM comments WHERE comments.post_id = posts.id) AS comment_count").
			Order("comment_count DESC, posts.id DESC")
	default: // recientes
		return base().Order("posts.created_at DESC, posts.id DESC")
	}
}

// popularCountQuery es el COUNT de cada tab: comparte los filtros de la página
// pero sin el ORDER BY ni el SELECT extra de "mejores".
func (s *Server) popularCountQuery(tab string, uid uint) func() *gorm.DB {
	base := func() *gorm.DB { return postsVisibleTo(s.db.Model(&models.Post{}), uid) }
	switch tab {
	case "puntos":
		return func() *gorm.DB { return base().Where("posts.points > 0") }
	case "destacados":
		since := models.Now() - popularWindow
		return func() *gorm.DB { return base().Where("posts.created_at >= ?", since) }
	default:
		return base
	}
}

func (s *Server) popularPosts(tab string, page int, uid uint, limit int) ([]PostView, int64, error) {
	q := pageQuery{
		count: s.popularCountQuery(tab, uid),
		page:  func() *gorm.DB { return s.popularTabQuery(tab, uid) },
	}
	posts, total, err := paginate[models.Post](q, page, limit)
	if err != nil {
		return nil, 0, err
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		return nil, 0, err
	}
	return enriched, total, nil
}
