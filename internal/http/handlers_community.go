package http

import (
	"net/http"
	"strconv"

	"cdc/internal/models"
)

type CommunityData struct {
	FeedData
	Community *models.Community
	Total     int64
}

func (s *Server) handleCommunity(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	cursor := r.URL.Query().Get("cursor")
	uid := currentUserID(r)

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
	data := CommunityData{FeedData: fd, Community: &com, Total: total}

	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data.FeedData, http.StatusOK)
		return
	}
	s.render(w, r, "community", data, http.StatusOK)
}