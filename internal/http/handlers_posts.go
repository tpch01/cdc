package http

import (
	"net/http"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const (
	maxShortLen = 300
	maxTitleLen = 120
	maxLongLen  = 10000
)

type PostData struct {
	Page
	Post         FeedPost
	Comments     []CommentView
	CommentCount int64
}

type CommentView struct {
	models.Comment
	AuthorUsername string
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	kind := r.FormValue("kind")
	content := strings.TrimSpace(r.FormValue("content"))
	title := strings.TrimSpace(r.FormValue("title"))

	var perr string
	switch kind {
	case "short":
		if content == "" {
			perr = "el post no puede estar vacío"
		} else if len([]rune(content)) > maxShortLen {
			perr = "el post corto supera los 300 caracteres"
		}
	case "long":
		if title == "" {
			perr = "el post largo necesita un título"
		} else if len([]rune(title)) > maxTitleLen {
			perr = "el título supera los 120 caracteres"
		} else if content == "" {
			perr = "el post no puede estar vacío"
		} else if len([]rune(content)) > maxLongLen {
			perr = "el post largo supera los 10.000 caracteres"
		}
	default:
		perr = "tipo de post inválido"
	}
	if perr != "" {
		s.renderFeedError(w, r, perr)
		return
	}

	post := models.Post{
		AuthorID: user.ID, Kind: kind, Title: title, Content: content,
		CreatedAt: models.Now(),
	}
	if kind == "long" {
		if cid := r.FormValue("community_id"); cid != "" {
			if id, err := strconv.ParseUint(cid, 10, 64); err == nil {
				var n int64
				s.db.Model(&models.Community{}).Where("id = ?", id).Count(&n)
				if n > 0 {
					c := uint(id)
					post.CommunityID = &c
				}
			}
		}
	}
	if err := s.db.Create(&post).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	if kind == "long" {
		http.Redirect(w, r, "/posts/"+strconv.FormatUint(uint64(post.ID), 10), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) renderFeedError(w http.ResponseWriter, r *http.Request, msg string) {
	uid := currentUserID(r)
	posts, next, hasMore, _ := s.feedQuery("recientes", "", uid)
	data := FeedData{
		Page:    s.page(w, r, "cdc — comunidad retro"),
		Tab:     "recientes",
		Posts:   s.enrich(posts, uid),
		Cursor:  next,
		HasMore: hasMore,
		PostErr: msg,
	}
	data.MoreURL = "/?tab=recientes&cursor=" + next
	var comms []models.Community
	s.db.Order("name ASC").Limit(50).Find(&comms)
	data.Communities = comms
	s.render(w, r, "index", data, http.StatusUnprocessableEntity)
}

func (s *Server) handlePostDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var post models.Post
	if err := s.db.First(&post, uint(id)).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	uid := currentUserID(r)
	fp := s.enrich([]models.Post{post}, uid)[0]

	var comments []models.Comment
	s.db.Where("post_id = ?", id).Order("created_at ASC, id ASC").Find(&comments)
	authorIDs := make([]uint, 0, len(comments))
	for _, cm := range comments {
		authorIDs = append(authorIDs, cm.AuthorID)
	}
	var authors []models.User
	if len(authorIDs) > 0 {
		s.db.Where("id IN ?", authorIDs).Find(&authors)
	}
	authorByID := map[uint]string{}
	for _, a := range authors {
		authorByID[a.ID] = a.Username
	}
	views := make([]CommentView, 0, len(comments))
	for _, cm := range comments {
		views = append(views, CommentView{Comment: cm, AuthorUsername: authorByID[cm.AuthorID]})
	}

	data := PostData{
		Page:         s.page(w, r, postTitle(fp)),
		Post:         fp,
		Comments:     views,
		CommentCount: fp.CommentCount,
	}
	s.render(w, r, "post", data, http.StatusOK)
}

func postTitle(p FeedPost) string {
	if p.Kind == "long" && p.Title != "" {
		return p.Title
	}
	return "post de @" + p.AuthorUsername
}