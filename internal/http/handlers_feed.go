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
	s.sidebarData(uid, &data)

	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data, http.StatusOK)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}

// sidebarData arma el contenido del sidebar: seguidos, comunidades seguidas
// y sugerencias de usuarios. La lista completa de comunidades ya viene en Page.
func (s *Server) sidebarData(uid uint, data *FeedData) {
	if uid == 0 {
		return
	}
	var follows []models.Follow
	s.db.Where("follower_id = ?", uid).Order("created_at DESC").Limit(8).Find(&follows)
	followedIDs := make([]uint, 0, len(follows))
	for _, f := range follows {
		followedIDs = append(followedIDs, f.FolloweeID)
	}
	if len(followedIDs) > 0 {
		s.db.Where("id IN ?", followedIDs).Order("username ASC").Find(&data.FollowingUsers)
	}
	var cfs []models.CommunityFollow
	s.db.Where("user_id = ?", uid).Order("created_at DESC").Limit(8).Find(&cfs)
	commIDs := make([]uint, 0, len(cfs))
	for _, cf := range cfs {
		commIDs = append(commIDs, cf.CommunityID)
	}
	if len(commIDs) > 0 {
		s.db.Where("id IN ?", commIDs).Order("name ASC").Find(&data.MyCommunities)
	}
	excluded := append([]uint{uid}, followedIDs...)
	s.db.Model(&models.User{}).
		Select("users.*, COUNT(posts.id) AS post_count").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Where("users.id NOT IN ?", excluded).
		Group("users.id").
		Order("post_count DESC, users.id ASC").
		Limit(5).
		Find(&data.Suggestions)
}