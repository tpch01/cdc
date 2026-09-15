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
	if err := s.sidebarData(r, uid, &data); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}

// sidebarData arma los rails: usuario (karma, siguiendo, comunidades, sugerencias)
// y sitio (estadísticas, top usuarios, boards, últimos visitados).
func (s *Server) sidebarData(r *http.Request, uid uint, data *FeedData) error {
	stats, err := s.loadStats()
	if err != nil {
		return err
	}
	data.Stats = stats
	top, err := s.topUsers(5)
	if err != nil {
		return err
	}
	data.TopUsers = top
	counts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		return err
	}
	data.Boards = boardsByActivity(data.Communities, counts, 8)
	recent, err := s.recentPosts(r)
	if err != nil {
		return err
	}
	data.Recent = recent
	if uid == 0 {
		return nil
	}
	if data.User != nil {
		karma, err := s.userKarma(uid)
		if err != nil {
			return err
		}
		data.MeKarma = karma
	}
	var follows []models.Follow
	if err := s.db.Where("follower_id = ?", uid).Order("created_at DESC").Limit(8).Find(&follows).Error; err != nil {
		return err
	}
	followedIDs := make([]uint, 0, len(follows))
	for _, f := range follows {
		followedIDs = append(followedIDs, f.FolloweeID)
	}
	if len(followedIDs) > 0 {
		if err := s.db.Where("id IN ?", followedIDs).Order("username ASC").Find(&data.FollowingUsers).Error; err != nil {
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
		if err := s.db.Where("id IN ?", commIDs).Order("name ASC").Find(&data.MyCommunities).Error; err != nil {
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
		Find(&data.Suggestions).Error
}
