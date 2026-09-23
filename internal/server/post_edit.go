package server

import (
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// postForAuthor carga un post para editarlo: solo el autor.
func (s *Server) postForAuthor(w http.ResponseWriter, r *http.Request) (models.Post, bool) {
	return s.postForRole(w, r, false)
}

// postForDelete carga un post para borrarlo: el autor o un admin (ADR-33).
func (s *Server) postForDelete(w http.ResponseWriter, r *http.Request) (models.Post, bool) {
	return s.postForRole(w, r, true)
}

// postForRole resuelve el post y el permiso; sin permiso se trata como
// inexistente para no revelar que existe pero es de otro.
func (s *Server) postForRole(w http.ResponseWriter, r *http.Request, allowAdmin bool) (models.Post, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return models.Post{}, false
	}
	var post models.Post
	if err := s.db.First(&post, uint(id)).Error; err != nil {
		s.notFound(w, r)
		return models.Post{}, false
	}
	user := ctxUser(r)
	if user == nil {
		loginRedirect(w, r)
		return models.Post{}, false
	}
	admin := allowAdmin && user.IsAdmin
	if post.AuthorID != user.ID && !admin {
		s.notFound(w, r)
		return models.Post{}, false
	}
	// El admin modera aunque tenga bloqueado al autor: el bloqueo es un
	// filtro personal, no un límite de moderación.
	if !admin {
		if blocked, err := blockedBetween(s.db, user.ID, post.AuthorID); err != nil {
			s.serverError(w, r, err)
			return models.Post{}, false
		} else if blocked {
			s.notFound(w, r)
			return models.Post{}, false
		}
	}
	return post, true
}

// validatePostContent valida el título y el contenido según el tipo: las
// mismas reglas al publicar y al editar.
func validatePostContent(kind models.PostKind, title, content string) string {
	switch kind {
	case models.KindShort:
		if content == "" {
			return "el post no puede estar vacío"
		}
		if len([]rune(content)) > maxShortLen {
			return "el post corto supera los 300 caracteres"
		}
	case models.KindLong:
		if title == "" {
			return "el post largo necesita un título"
		}
		if len([]rune(title)) > maxTitleLen {
			return "el título supera los 120 caracteres"
		}
		if content == "" {
			return "el post no puede estar vacío"
		}
		if len([]rune(content)) > maxLongLen {
			return "el post largo supera los 10.000 caracteres"
		}
	default:
		return "tipo de post inválido"
	}
	return ""
}

// postEditData arma la página de edición; con borrador y error para el 422.
func (s *Server) postEditData(r *http.Request, post models.Post, title, content, perr, derr string) (PostEditData, error) {
	enriched, err := s.enrich([]models.Post{post}, currentUserID(r))
	if err != nil {
		return PostEditData{}, err
	}
	data := PostEditData{
		Page:      s.barePage(r, "editar post"),
		Post:      enriched[0],
		Title:     title,
		Content:   content,
		Err:       perr,
		DeleteErr: derr,
	}
	data.Layout = layoutDocumento
	data.Description = "editar post"
	return data, nil
}

func (s *Server) handlePostEditForm(w http.ResponseWriter, r *http.Request) {
	post, ok := s.postForAuthor(w, r)
	if !ok {
		return
	}
	data, err := s.postEditData(r, post, post.Title, post.Content, "", "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "post_edit", data, http.StatusOK)
}

func (s *Server) handlePostEdit(w http.ResponseWriter, r *http.Request) {
	post, ok := s.postForAuthor(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	if perr := validatePostContent(post.Kind, title, content); perr != "" {
		data, err := s.postEditData(r, post, title, content, perr, "")
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		s.render(w, r, "post_edit", data, http.StatusUnprocessableEntity)
		return
	}
	// El título es solo de los largos: en los cortos se descarta.
	if post.Kind != models.KindLong {
		title = ""
	}
	now := models.Now()
	if err := s.db.Model(&models.Post{}).Where("id = ?", post.ID).
		Updates(map[string]any{"title": title, "content": content, "edited_at": now}).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, postURL(post.ID), http.StatusSeeOther)
}

func (s *Server) handlePostDelete(w http.ResponseWriter, r *http.Request) {
	post, ok := s.postForDelete(w, r)
	if !ok {
		return
	}
	if strings.TrimSpace(r.FormValue("confirmar")) != "borrar" {
		data, err := s.postEditData(r, post, post.Title, post.Content, "", "escribí borrar para confirmar")
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		s.render(w, r, "post_edit", data, http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return deletePost(tx, post.ID)
	}); err != nil {
		s.serverError(w, r, err)
		return
	}
	if post.CommunityID != nil {
		var com models.Community
		if err := s.db.First(&com, *post.CommunityID).Error; err == nil {
			http.Redirect(w, r, "/c/"+com.Slug, http.StatusSeeOther)
			return
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// deletePost borra un post con su cascada explícita (ADR-15): comentarios,
// votos de posts y de comentarios, guardados, ocultos y los avisos que lo
// referencian. La usa también la moderación.
func deletePost(tx *gorm.DB, postID uint) error {
	var commentIDs []uint
	if err := tx.Model(&models.Comment{}).Where("post_id = ?", postID).
		Pluck("id", &commentIDs).Error; err != nil {
		return err
	}
	deletes := []struct {
		model any
		where string
		args  []any
	}{
		{&models.Notification{}, "post_id = ? OR comment_id IN ?", []any{postID, commentIDs}},
		{&models.Report{}, "post_id = ? OR comment_id IN ?", []any{postID, commentIDs}},
		{&models.CommentVote{}, "comment_id IN ?", []any{commentIDs}},
		{&models.Vote{}, "post_id = ?", []any{postID}},
		{&models.SavedPost{}, "post_id = ?", []any{postID}},
		{&models.HiddenPost{}, "post_id = ?", []any{postID}},
		{&models.Comment{}, "post_id = ?", []any{postID}},
	}
	for _, d := range deletes {
		if err := tx.Where(d.where, d.args...).Delete(d.model).Error; err != nil {
			return err
		}
	}
	return tx.Delete(&models.Post{}, postID).Error
}
