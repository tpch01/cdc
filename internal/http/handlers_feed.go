package http

import (
	"net/http"

	"cdc/internal/models"
)

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if tab != "populares" && tab != "siguiendo" && tab != "recientes" {
		tab = "recientes"
	}
	cursor := r.URL.Query().Get("cursor")
	uid := currentUserID(r)

	var posts []models.Post
	var next string
	var hasMore bool
	if tab == "siguiendo" && uid == 0 {
		posts, next, hasMore = nil, "", false
	} else {
		var err error
		posts, next, hasMore, err = s.feedQuery(tab, cursor, uid)
		if err != nil {
			http.Error(w, "error interno", http.StatusInternalServerError)
			return
		}
	}

	data := FeedData{
		Page:    s.page(w, r, "cdc — comunidad retro"),
		Tab:     tab,
		Posts:   s.enrich(posts, uid),
		Cursor:  next,
		HasMore: hasMore,
	}
	data.MoreURL = "/?tab=" + tab + "&cursor=" + next
	var comms []models.Community
	s.db.Order("name ASC").Limit(50).Find(&comms)
	data.Communities = comms

	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data, http.StatusOK)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}