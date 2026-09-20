package server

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

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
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
		s.renderPublishError(w, r, perr, r.FormValue("community_id"))
		return
	}
	// El título es solo de los largos: en los cortos se descarta aunque el
	// formulario lo mande (el rail de "último visitado" lo usa sin mirar kind).
	if kind != "long" {
		title = ""
	}

	now := models.Now()
	post := models.Post{
		AuthorID: user.ID, Kind: kind, Title: title, Content: content,
		LastCommentAt: now, CreatedAt: now,
	}
	var comSlug string
	if cid := r.FormValue("community_id"); cid != "" {
		if id, err := strconv.ParseUint(cid, 10, 64); err == nil {
			var com models.Community
			if err := s.db.Select("id, slug").Where("id = ?", uint(id)).First(&com).Error; err == nil {
				post.CommunityID = &com.ID
				comSlug = com.Slug
			}
		}
	}
	if err := s.db.Create(&post).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if kind == "long" {
		http.Redirect(
			w, r,
			"/posts/"+strconv.FormatUint(uint64(post.ID), 10),
			http.StatusSeeOther,
		)
		return
	}
	if comSlug != "" {
		http.Redirect(w, r, "/c/"+comSlug, http.StatusSeeOther)
		return
	}
	http.Redirect(
		w, r,
		"/",
		http.StatusSeeOther,
	)
}

func (s *Server) renderPublishError(w http.ResponseWriter, r *http.Request, msg, cid string) {
	if cid != "" {
		if id, err := strconv.ParseUint(cid, 10, 64); err == nil {
			var com models.Community
			if err := s.db.Select("slug").Where("id = ?", uint(id)).First(&com).Error; err == nil {
				s.renderCommunity(w, r, com.Slug, "lista", 1, msg, http.StatusUnprocessableEntity)
				return
			}
		}
	}
	s.renderFeedError(w, r, msg)
}

func (s *Server) renderFeedError(w http.ResponseWriter, r *http.Request, msg string) {
	uid := currentUserID(r)
	posts, total, err := s.feedQuery("recientes", 1, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := FeedData{
		Page:       s.page(r, "cdc — tablón retro"),
		Tab:        "recientes",
		Posts:      enriched,
		Pagination: pagination(1, total, "/?tab=recientes"),
		PostErr:    msg,
	}
	data.Nav = "posts"
	if err := s.siteSidebarData(r, data.Communities, &data.Sidebar); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "index", data, http.StatusUnprocessableEntity)
}

func (s *Server) handlePostDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	var post models.Post
	if err := s.db.First(&post, uint(id)).Error; err != nil {
		s.notFound(w, r)
		return
	}
	uid := currentUserID(r)
	enriched, err := s.enrich([]models.Post{post}, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	fp := enriched[0]
	tree, err := s.commentsForPost(uint(id), uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := PostData{
		Page:         s.page(r, postTitle(fp)),
		Post:         fp,
		CommentCount: fp.CommentCount,
		Tree:         tree,
	}
	if v := r.URL.Query().Get("reply"); v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil && n > 0 {
			data.ReplyTo = uint(n)
			data.Quote = ">>" + v + "\n"
		}
	}
	data.Description = preview(fp.Content, 160)
	data.OGType = "article"
	if err := s.siteSidebarData(r, data.Communities, &data.Sidebar); err != nil {
		s.serverError(w, r, err)
		return
	}
	pushRecent(w, r, uint(id))
	s.render(w, r, "post", data, http.StatusOK)
}

func postTitle(p FeedPost) string {
	if p.Kind == "long" && p.Title != "" {
		return p.Title
	}
	return "post de @" + p.AuthorUsername
}
