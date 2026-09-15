package server

import (
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleCommunity(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		s.notFound(w, r)
		return
	}
	uid := currentUserID(r)
	following := false
	if uid != 0 {
		var n int64
		s.db.Model(&models.CommunityFollow{}).
			Where("user_id = ? AND community_id = ?", uid, com.ID).Count(&n)
		following = n > 0
	}
	page := parsePage(r)
	posts, total, err := s.communityPosts(com.ID, page, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, "/c/"+slug)
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	replies, err := s.lastReplies(postIDs(posts), 3)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	threads := make([]ThreadView, 0, len(enriched))
	for _, fp := range enriched {
		threads = append(threads, ThreadView{
			FeedPost: fp, Replies: fp.CommentCount, LastReplies: replies[fp.ID],
		})
	}
	vista := r.URL.Query().Get("vista")
	if vista != "catalogo" {
		vista = "lista"
	}
	data := CommunityData{
		Page:       s.page(r, "#"+com.Name),
		Community:  &com,
		Total:      total,
		Following:  following,
		Vista:      vista,
		Threads:    threads,
		Pagination: p,
	}
	data.Nav = "comunidades"
	s.render(w, r, "community", data, http.StatusOK)
}

func (s *Server) handleCommunityFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		s.notFound(w, r)
		return
	}
	var following bool
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		following, err = toggleRow(tx,
			"user_id = ? AND community_id = ?", []any{user.ID, com.ID},
			func() *models.CommunityFollow {
				return &models.CommunityFollow{UserID: user.ID, CommunityID: com.ID, CreatedAt: models.Now()}
			})
		return err
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := map[string]any{
		"Slug":      com.Slug,
		"Me":        true,
		"Following": following,
		"CSRF":      tokenOf(s.secret, user.ID),
	}
	s.renderPartial(w, r, "follow_community_button", data, http.StatusOK)
}
