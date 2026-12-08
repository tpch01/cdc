package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const maxReportLen = 200

// handlePostReport y handleCommentReport registran un reporte para la cola de
// moderación. Un usuario no puede reportar lo suyo y repetir el reporte no
// duplica (índices únicos parciales).
func (s *Server) handlePostReport(w http.ResponseWriter, r *http.Request) {
	s.handleReport(w, r, "post")
}

func (s *Server) handleCommentReport(w http.ResponseWriter, r *http.Request) {
	s.handleReport(w, r, "comment")
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request, kind string) {
	user := ctxUser(r)
	if user == nil {
		loginRedirect(w, r)
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	var (
		postID    *uint
		commentID *uint
		authorID  uint
		fallback  string
	)
	switch kind {
	case "post":
		var post models.Post
		if err := s.db.Select("id", "author_id").Where("id = ?", uint(id)).First(&post).Error; err != nil {
			s.notFound(w, r)
			return
		}
		authorID = post.AuthorID
		postID = &post.ID
		fallback = postURL(post.ID)
	case "comment":
		var cm models.Comment
		if err := s.db.Select("id", "author_id", "post_id").Where("id = ?", uint(id)).First(&cm).Error; err != nil {
			s.notFound(w, r)
			return
		}
		authorID = cm.AuthorID
		commentID = &cm.ID
		fallback = commentURL(cm)
	default:
		s.notFound(w, r)
		return
	}
	if blocked, err := blockedBetween(s.db, user.ID, authorID); err != nil {
		s.serverError(w, r, err)
		return
	} else if blocked {
		s.notFound(w, r)
		return
	}
	// Reportarse a uno mismo no aporta nada a la cola.
	if authorID == user.ID {
		redirectBack(w, r, fallback)
		return
	}
	reason := strings.TrimSpace(r.FormValue("motivo"))
	if reason == "" {
		reason = "sin motivo"
	}
	if runes := []rune(reason); len(runes) > maxReportLen {
		reason = string(runes[:maxReportLen])
	}
	rep := models.Report{
		ReporterID: user.ID, PostID: postID, CommentID: commentID,
		Reason: reason, CreatedAt: models.Now(),
	}
	// El duplicado lo corta el índice único: repetir el reporte es un no-op.
	if err := s.db.Create(&rep).Error; err != nil && !errors.Is(err, gorm.ErrDuplicatedKey) {
		s.serverError(w, r, err)
		return
	}
	redirectBack(w, r, fallback)
}

// requireAdmin deja pasar solo a un admin; el resto ve 404 para no revelar la
// existencia de la cola.
func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) *models.User {
	user := ctxUser(r)
	if user == nil {
		loginRedirect(w, r)
		return nil
	}
	if !user.IsAdmin {
		s.notFound(w, r)
		return nil
	}
	return user
}

func (s *Server) handleModeration(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	page := parsePage(r)
	limit := limitOf(r)
	items, total, err := s.reportsPage(page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/moderacion")
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	data := ModerationData{
		Page:       s.page(r, "moderación"),
		Items:      items,
		Pagination: p,
	}
	data.Nav = "moderacion"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "moderacion", data, http.StatusOK)
}

// reportsPage arma la cola de pendientes con el objeto reportado resuelto.
func (s *Server) reportsPage(page, limit int) ([]ReportView, int64, error) {
	base := func() *gorm.DB {
		return s.db.Model(&models.Report{}).
			Where("resolved_at IS NULL").
			Order("created_at DESC, id DESC")
	}
	reports, total, err := paginate[models.Report](sameQuery(base), page, limit)
	if err != nil {
		return nil, 0, err
	}
	if len(reports) == 0 {
		return []ReportView{}, total, nil
	}
	reporterIDs := make([]uint, 0, len(reports))
	postIDs := make([]uint, 0, len(reports))
	commentIDs := make([]uint, 0, len(reports))
	for _, rep := range reports {
		reporterIDs = append(reporterIDs, rep.ReporterID)
		if rep.PostID != nil {
			postIDs = append(postIDs, *rep.PostID)
		}
		if rep.CommentID != nil {
			commentIDs = append(commentIDs, *rep.CommentID)
		}
	}
	reporters, err := s.authorsByID(reporterIDs)
	if err != nil {
		return nil, 0, err
	}
	posts, err := s.postsByID(postIDs)
	if err != nil {
		return nil, 0, err
	}
	comments, err := s.commentsByID(commentIDs)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ReportView, 0, len(reports))
	for _, rep := range reports {
		v := ReportView{
			ID:               rep.ID,
			ReporterUsername: reporters[rep.ReporterID].Username,
			Reason:           rep.Reason,
			CreatedAt:        rep.CreatedAt,
		}
		switch {
		case rep.PostID != nil:
			v.TargetKind = "post"
			if p, ok := posts[*rep.PostID]; ok {
				v.TargetPreview = postLabel(p)
				v.TargetURL = postURL(p.ID)
			}
		case rep.CommentID != nil:
			v.TargetKind = "comentario"
			if c, ok := comments[*rep.CommentID]; ok {
				v.TargetPreview = preview(c.Content, 60)
				v.TargetURL = commentURL(c)
			}
		}
		// Contenido ya inexistente: se muestra para descartar, sin enlace.
		if v.TargetURL == "" {
			v.TargetPreview = "contenido ya no disponible"
		}
		out = append(out, v)
	}
	return out, total, nil
}

func (s *Server) handleReportDiscard(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	now := models.Now()
	res := s.db.Model(&models.Report{}).
		Where("id = ? AND resolved_at IS NULL", uint(id)).
		Updates(map[string]any{"resolved_at": now, "resolved_by": admin.ID})
	if res.Error != nil {
		s.serverError(w, r, res.Error)
		return
	}
	http.Redirect(w, r, "/moderacion", http.StatusSeeOther)
}

func (s *Server) handleReportDeleteContent(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var rep models.Report
		if err := tx.Where("resolved_at IS NULL").First(&rep, uint(id)).Error; err != nil {
			return err
		}
		switch {
		case rep.PostID != nil:
			return deletePost(tx, *rep.PostID)
		case rep.CommentID != nil:
			var cm models.Comment
			if err := tx.Select("id", "post_id").Where("id = ?", *rep.CommentID).First(&cm).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return tx.Model(&models.Report{}).Where("id = ?", rep.ID).
						Updates(map[string]any{"resolved_at": models.Now()}).Error
				}
				return err
			}
			return deleteComment(tx, cm.ID, cm.PostID)
		}
		// Reporte sin objeto: se resuelve para que no quede colgado.
		return tx.Model(&models.Report{}).Where("id = ?", rep.ID).
			Updates(map[string]any{"resolved_at": models.Now()}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/moderacion", http.StatusSeeOther)
}

// deleteComment borra un comentario con su cascada: votos, avisos y reportes
// que lo referencian, y recalcula el bump del post si era el último. Las
// respuestas quedan huérfanas y se muestran como raíz (como con los bloqueos).
func deleteComment(tx *gorm.DB, commentID, postID uint) error {
	deletes := []struct {
		model any
		where string
		args  []any
	}{
		{&models.CommentVote{}, "comment_id = ?", []any{commentID}},
		{&models.Notification{}, "comment_id = ?", []any{commentID}},
		{&models.Report{}, "comment_id = ?", []any{commentID}},
	}
	for _, d := range deletes {
		if err := tx.Where(d.where, d.args...).Delete(d.model).Error; err != nil {
			return err
		}
	}
	if err := tx.Delete(&models.Comment{}, commentID).Error; err != nil {
		return err
	}
	return tx.Exec(`UPDATE posts SET last_comment_at = MAX(created_at, COALESCE(
			(SELECT MAX(created_at) FROM comments WHERE comments.post_id = posts.id), created_at
		)) WHERE id = ?`, postID).Error
}
