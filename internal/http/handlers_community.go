package http

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

type CommunityData struct {
	FeedData
	Community *models.Community
	Total     int64
	Following bool
}

func (s *Server) handleCommunity(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		http.NotFound(w, r)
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
	cursor := r.URL.Query().Get("cursor")

	q := s.db.Model(&models.Post{}).Where("community_id = ?", com.ID).
		Order("created_at DESC, id DESC").Limit(feedLimit + 1)
	if cursor != "" {
		q = q.Where("id < ?", parseID(cursor))
	}
	var posts []models.Post
	if err := q.Find(&posts).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	hasMore := len(posts) > feedLimit
	if hasMore {
		posts = posts[:feedLimit]
	}
	next := ""
	if len(posts) > 0 {
		next = strconv.FormatUint(uint64(posts[len(posts)-1].ID), 10)
	}
	var total int64
	s.db.Model(&models.Post{}).Where("community_id = ?", com.ID).Count(&total)

	fd := FeedData{
		Page:    s.page(w, r, "#"+com.Name),
		Tab:     "recientes",
		Posts:   s.enrich(posts, uid),
		Cursor:  next,
		HasMore: hasMore,
	}
	fd.MoreURL = "/c/" + slug + "?cursor=" + next
	data := CommunityData{FeedData: fd, Community: &com, Total: total, Following: following}

	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data.FeedData, http.StatusOK)
		return
	}
	s.render(w, r, "community", data, http.StatusOK)
}

func (s *Server) handleCommunityFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	following := true
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var cf models.CommunityFollow
		err := tx.Where("user_id = ? AND community_id = ?", user.ID, com.ID).First(&cf).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return tx.Create(&models.CommunityFollow{UserID: user.ID, CommunityID: com.ID, CreatedAt: models.Now()}).Error
		case err != nil:
			return err
		default:
			following = false
			return tx.Delete(&cf).Error
		}
	})
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	data := map[string]any{
		"Slug":      com.Slug,
		"Me":        true,
		"Following": following,
	}
	s.renderPartial(w, r, "follow_community_button", data, http.StatusOK)
}