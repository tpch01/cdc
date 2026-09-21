package server

import (
	"net/http"

	"cdc/internal/models"
)

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if tab == "populares" {
		tab = "destacados"
	}
	if !isFeedTab(tab) {
		tab = "recientes"
	}
	page := parsePage(r)
	uid := currentUserID(r)

	var posts []models.Post
	var total int64
	if tab == "siguiendo" && uid == 0 {
		posts, total = []models.Post{}, 0
	} else {
		var err error
		posts, total, err = s.feedQuery(tab, page, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	p := pagination(page, total, feedLimit, "/?tab="+tab)
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	data := FeedData{Tab: tab, Posts: enriched, Pagination: p}
	data.Page = s.page(r, "cdc — tablón retro")
	data.Nav = "posts"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}

// userSidebarData arma el rail izquierdo: puntos, siguiendo, comunidades y
// sugerencias del usuario logueado. Sin sesión no se consulta nada.
func (s *Server) userSidebarData(uid uint, sb *Sidebar) error {
	if uid == 0 {
		return nil
	}
	points, err := s.userPoints(uid)
	if err != nil {
		return err
	}
	sb.MePoints = points
	if err := s.db.Model(&models.User{}).
		Where("id IN (?)", s.db.Model(&models.Follow{}).
			Select("followee_id").
			Where("follower_id = ?", uid).
			Order("created_at DESC").
			Limit(8)).
		Order("username ASC").
		Find(&sb.FollowingUsers).Error; err != nil {
		return err
	}
	if err := s.db.Model(&models.Community{}).
		Where("id IN (?)", s.db.Model(&models.CommunityFollow{}).
			Select("community_id").
			Where("user_id = ?", uid).
			Order("created_at DESC").
			Limit(8)).
		Order("name ASC").
		Find(&sb.MyCommunities).Error; err != nil {
		return err
	}
	return s.db.Model(&models.User{}).
		Select("users.*, COUNT(posts.id) AS post_count").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Where("users.id <> ?", uid).
		Where("users.id NOT IN (?)", s.db.Model(&models.Follow{}).
			Select("followee_id").
			Where("follower_id = ?", uid)).
		Group("users.id").
		Order("post_count DESC, users.id ASC").
		Limit(5).
		Find(&sb.Suggestions).Error
}

// siteSidebarData completa el rail derecho (estadísticas, top usuarios, comunidades
// y últimos visitados) y deja las comunidades en la Page para el composer.
func (s *Server) siteSidebarData(r *http.Request, p *Page) error {
	stats, err := s.loadStats()
	if err != nil {
		return err
	}
	p.Stats = stats
	top, err := s.topUsers(5)
	if err != nil {
		return err
	}
	p.TopUsers = top
	communities, err := s.allCommunities()
	if err != nil {
		return err
	}
	counts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		return err
	}
	p.TopCommunities = communitiesByActivity(communities, counts, 8)
	recent, err := s.lastVisitedPosts(r)
	if err != nil {
		return err
	}
	p.LastVisited = recent
	return nil
}
