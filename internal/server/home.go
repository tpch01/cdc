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
	p := pagination(page, total, "/?tab="+tab)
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
	if err := s.siteSidebarData(r, data.Communities, &data.Sidebar); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}

// userSidebarData arma el rail izquierdo: karma, siguiendo, comunidades y
// sugerencias del usuario logueado. Sin sesión no se consulta nada.
func (s *Server) userSidebarData(uid uint, sb *Sidebar) error {
	if uid == 0 {
		return nil
	}
	karma, err := s.userKarma(uid)
	if err != nil {
		return err
	}
	sb.MeKarma = karma
	var follows []models.Follow
	if err := s.db.Where("follower_id = ?", uid).Order("created_at DESC").Limit(8).Find(&follows).Error; err != nil {
		return err
	}
	followedIDs := make([]uint, 0, len(follows))
	for _, f := range follows {
		followedIDs = append(followedIDs, f.FolloweeID)
	}
	if len(followedIDs) > 0 {
		if err := s.db.Where("id IN ?", followedIDs).Order("username ASC").Find(&sb.FollowingUsers).Error; err != nil {
			return err
		}
	}
	var cfs []models.CommunityFollow
	if err := s.db.Where("user_id = ?", uid).Order("created_at DESC").Limit(8).Find(&cfs).Error; err != nil {
		return err
	}
	commIDs := make([]uint, 0, len(cfs))
	for _, cf := range cfs {
		commIDs = append(commIDs, cf.CommunityID)
	}
	if len(commIDs) > 0 {
		if err := s.db.Where("id IN ?", commIDs).Order("name ASC").Find(&sb.MyCommunities).Error; err != nil {
			return err
		}
	}
	excluded := append([]uint{uid}, followedIDs...)
	return s.db.Model(&models.User{}).
		Select("users.*, COUNT(posts.id) AS post_count").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Where("users.id NOT IN ?", excluded).
		Group("users.id").
		Order("post_count DESC, users.id ASC").
		Limit(5).
		Find(&sb.Suggestions).Error
}

// siteSidebarData arma el rail derecho: estadísticas, top usuarios, boards y
// últimos visitados. Se usa en las vistas que muestran el rail del sitio.
func (s *Server) siteSidebarData(r *http.Request, communities []models.Community, sb *Sidebar) error {
	stats, err := s.loadStats()
	if err != nil {
		return err
	}
	sb.Stats = stats
	top, err := s.topUsers(5)
	if err != nil {
		return err
	}
	sb.TopUsers = top
	counts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		return err
	}
	sb.Boards = boardsByActivity(communities, counts, 8)
	recent, err := s.recentPosts(r)
	if err != nil {
		return err
	}
	sb.Recent = recent
	return nil
}
