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

func (s *Server) handlePostCreate(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	// Publicar es dentro de una comunidad (ADR-16): se resuelve primero para
	// poder devolver cualquier error en la comunidad.
	com, ok := s.communityFromForm(r.FormValue("community_id"))
	if !ok {
		s.renderError(w, r, http.StatusUnprocessableEntity, "para publicar elegí una comunidad")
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
		s.renderCommunity(w, r, com.Slug, "lista", 1, composerDraft{
			Err:     perr,
			Kind:    kind,
			Title:   title,
			Content: content,
		}, http.StatusUnprocessableEntity)
		return
	}
	// El título es solo de los largos: en los cortos se descarta aunque el
	// formulario lo mande (el rail de "último visitado" lo usa sin mirar kind).
	if kind != "long" {
		title = ""
	}

	now := models.Now()
	post := models.Post{
		AuthorID: user.ID, Kind: models.PostKind(kind), Title: title, Content: content,
		CommunityID: &com.ID, LastCommentAt: now, CreatedAt: now,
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
	http.Redirect(w, r, "/c/"+com.Slug, http.StatusSeeOther)
}

// communityFromForm resuelve la comunidad elegida para publicar; sin una
// comunidad válida no se publica (ADR-16).
func (s *Server) communityFromForm(cid string) (models.Community, bool) {
	id, err := strconv.ParseUint(cid, 10, 64)
	if err != nil {
		return models.Community{}, false
	}
	var com models.Community
	if err := s.db.Select("id, slug").Where("id = ?", uint(id)).First(&com).Error; err != nil {
		return models.Community{}, false
	}
	return com, true
}

func (s *Server) handlePost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	s.renderPost(w, r, uint(id), commentDraft{}, http.StatusOK)
}

// renderPost arma y renderiza el detalle. Con un borrador (comentario
// rechazado) el formulario vuelve con el error y lo tipeado; en el alta normal
// resuelve la cita de ?reply= y registra el post en "último visitado".
func (s *Server) renderPost(w http.ResponseWriter, r *http.Request, id uint, draft commentDraft, status int) {
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		s.notFound(w, r)
		return
	}
	uid := currentUserID(r)
	if uid != 0 {
		if blocked, err := blockedBetween(s.db, uid, post.AuthorID); err != nil {
			s.serverError(w, r, err)
			return
		} else if blocked {
			s.notFound(w, r)
			return
		}
	}
	enriched, err := s.enrich([]models.Post{post}, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	fp := enriched[0]
	if uid != 0 {
		hidden, err := s.hiddenForUser(uid, id)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		fp.Hidden = hidden
	}
	tree, shown, err := s.commentsForPost(id, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// El contador del detalle cuenta solo lo visible: los comentarios de
	// usuarios bloqueados no aparecen en el árbol ni en el total.
	visibleCount := fp.CommentCount
	if uid != 0 {
		if err := visibleComments(s.db.Model(&models.Comment{}).Where("post_id = ?", id), uid).
			Count(&visibleCount).Error; err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	data := PostData{
		Page:          s.page(r, postTitle(fp)),
		Post:          fp,
		CommentCount:  visibleCount,
		CommentsShown: shown,
		Tree:          tree,
	}
	switch {
	case draft.Err != "":
		data.CommentErr = draft.Err
		data.ParentID = draft.ParentID
		data.Quote = draft.Content
	default:
		if v := r.URL.Query().Get("reply"); v != "" {
			if n, err := strconv.ParseUint(v, 10, 64); err == nil && n > 0 {
				data.ParentID = uint(n)
				// La cita automática es una preferencia de lectura: sin ella el
				// comentario sigue siendo respuesta al mismo comentario.
				if data.Prefs.Cita {
					data.Quote = ">>" + v + "\n"
				}
			}
		}
	}
	data.Description = preview(fp.Content, 160)
	data.OGType = "article"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	// El post visitado se recuerda solo en el alta normal: un 422 no es una
	// visita nueva.
	if status == http.StatusOK {
		s.pushRecent(w, r, id)
	}
	s.render(w, r, "post", data, status)
}

func postTitle(p PostView) string {
	if p.Kind == models.KindLong && p.Title != "" {
		return p.Title
	}
	return "post de @" + p.AuthorUsername
}
