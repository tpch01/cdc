package server

import (
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const maxCommentLen = 1000

func (s *Server) handleCommentCreate(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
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
	if blocked, err := blockedBetween(s.db, user.ID, post.AuthorID); err != nil {
		s.serverError(w, r, err)
		return
	} else if blocked {
		s.notFound(w, r)
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	var (
		parentID *uint
		parent   models.Comment
	)
	if pid := r.FormValue("parent_id"); pid != "" {
		v, err := strconv.ParseUint(pid, 10, 64)
		if err != nil {
			s.renderPost(w, r, uint(id), commentDraft{
				Err: "la respuesta apunta a un comentario inexistente", Content: content,
			}, http.StatusUnprocessableEntity)
			return
		}
		if err := s.db.Where("id = ? AND post_id = ?", v, id).First(&parent).Error; err != nil {
			s.renderPost(w, r, uint(id), commentDraft{
				Err: "la respuesta apunta a un comentario inexistente", Content: content,
			}, http.StatusUnprocessableEntity)
			return
		}
		if blocked, err := blockedBetween(s.db, user.ID, parent.AuthorID); err != nil {
			s.serverError(w, r, err)
			return
		} else if blocked {
			s.notFound(w, r)
			return
		}
		p := uint(v)
		parentID = &p
	}
	// El error vuelve a la página del post con el formulario completo, no como
	// texto plano: el usuario no pierde el hilo ni lo tipeado.
	if content == "" {
		s.renderPost(w, r, uint(id), commentDraft{
			Err: "el comentario no puede estar vacío", ParentID: uintOf(parentID), Content: content,
		}, http.StatusUnprocessableEntity)
		return
	}
	if len([]rune(content)) > maxCommentLen {
		s.renderPost(w, r, uint(id), commentDraft{
			Err: "el comentario supera los 1.000 caracteres", ParentID: uintOf(parentID), Content: content,
		}, http.StatusUnprocessableEntity)
		return
	}
	cm := models.Comment{
		PostID: uint(id), AuthorID: user.ID, ParentID: parentID,
		Content: content, CreatedAt: models.Now(),
	}
	postID := uint(id)
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cm).Error; err != nil {
			return err
		}
		if err := notify(tx, post.AuthorID, user.ID, models.NotifyComment, &postID, &cm.ID); err != nil {
			return err
		}
		if parentID != nil && parent.AuthorID != post.AuthorID {
			if err := notify(tx, parent.AuthorID, user.ID, models.NotifyReply, &postID, &cm.ID); err != nil {
				return err
			}
		}
		return tx.Model(&models.Post{}).Where("id = ?", postID).
			UpdateColumn("last_comment_at", cm.CreatedAt).Error
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(
		w, r,
		"/posts/"+strconv.FormatUint(id, 10)+"#c"+strconv.FormatUint(uint64(cm.ID), 10),
		http.StatusSeeOther,
	)
}

// commentsForPost arma el árbol de comentarios con autor, puntos y mi voto,
// sin los comentarios de usuarios bloqueados.
func (s *Server) commentsForPost(postID uint, uid uint) ([]*CommentNode, error) {
	var comments []models.Comment
	if err := visibleComments(s.db.Where("post_id = ?", postID), uid).
		Order("created_at ASC, id ASC").Find(&comments).Error; err != nil {
		return nil, err
	}
	if len(comments) == 0 {
		return []*CommentNode{}, nil
	}
	authorIDs := make([]uint, 0, len(comments))
	commentIDs := make([]uint, 0, len(comments))
	for _, c := range comments {
		authorIDs = append(authorIDs, c.AuthorID)
		commentIDs = append(commentIDs, c.ID)
	}
	authors, err := s.authorsByID(authorIDs)
	if err != nil {
		return nil, err
	}
	points, err := s.pointsByUser(authorIDs)
	if err != nil {
		return nil, err
	}
	myVotes := map[uint]int{}
	if uid != 0 {
		var votes []models.CommentVote
		if err := s.db.Where("user_id = ? AND comment_id IN ?", uid, commentIDs).Find(&votes).Error; err != nil {
			return nil, err
		}
		for _, v := range votes {
			myVotes[v.CommentID] = v.Value
		}
	}
	views := make(map[uint]*CommentNode, len(comments))
	for _, c := range comments {
		views[c.ID] = &CommentNode{
			ID: c.ID, ParentID: c.ParentID,
			Content: c.Content, Points: c.Points, CreatedAt: c.CreatedAt,
			AuthorUsername: authors[c.AuthorID].Username,
			AuthorPoints:   points[c.AuthorID],
			MyVote:         myVotes[c.ID],
		}
	}
	roots := make([]*CommentNode, 0)
	for _, c := range comments {
		cv := views[c.ID]
		if cv.ParentID != nil {
			if parent, ok := views[*cv.ParentID]; ok {
				parent.Children = append(parent.Children, cv)
				continue
			}
		}
		roots = append(roots, cv)
	}
	return roots, nil
}
