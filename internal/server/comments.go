package server

import (
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const maxCommentLen = 1000

func (s *Server) handleComment(w http.ResponseWriter, r *http.Request) {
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
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" || len([]rune(content)) > maxCommentLen {
		http.Error(w, "comentario inválido", http.StatusUnprocessableEntity)
		return
	}
	var parentID *uint
	if pid := r.FormValue("parent_id"); pid != "" {
		v, err := strconv.ParseUint(pid, 10, 64)
		if err != nil {
			http.Error(w, "respuesta inválida", http.StatusUnprocessableEntity)
			return
		}
		var parent models.Comment
		if err := s.db.Where("id = ? AND post_id = ?", v, id).First(&parent).Error; err != nil {
			http.Error(w, "respuesta inválida", http.StatusUnprocessableEntity)
			return
		}
		p := uint(v)
		parentID = &p
	}
	cm := models.Comment{
		PostID: uint(id), AuthorID: user.ID, ParentID: parentID,
		Content: content, CreatedAt: models.Now(),
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cm).Error; err != nil {
			return err
		}
		return tx.Model(&models.Post{}).Where("id = ?", uint(id)).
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

// commentsForPost arma el árbol de respuestas con autor, karma y mi voto.
func (s *Server) commentsForPost(postID uint, uid uint) ([]*CommentView, error) {
	var comments []models.Comment
	if err := s.db.Where("post_id = ?", postID).Order("created_at ASC, id ASC").Find(&comments).Error; err != nil {
		return nil, err
	}
	if len(comments) == 0 {
		return []*CommentView{}, nil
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
	karma, err := s.karmaByUser(authorIDs)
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
	views := make(map[uint]*CommentView, len(comments))
	for _, c := range comments {
		views[c.ID] = &CommentView{
			ID: c.ID, PostID: c.PostID, AuthorID: c.AuthorID, ParentID: c.ParentID,
			Content: c.Content, Points: c.Points, CreatedAt: c.CreatedAt,
			AuthorUsername: authors[c.AuthorID].Username,
			AuthorKarma:    karma[c.AuthorID],
			MyVote:         myVotes[c.ID],
		}
	}
	roots := make([]*CommentView, 0)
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

// commentView carga un comentario con autor, karma y mi voto.
func (s *Server) commentView(id, uid uint) (CommentView, error) {
	var c models.Comment
	if err := s.db.First(&c, id).Error; err != nil {
		return CommentView{}, err
	}
	authors, err := s.authorsByID([]uint{c.AuthorID})
	if err != nil {
		return CommentView{}, err
	}
	karma, err := s.karmaByUser([]uint{c.AuthorID})
	if err != nil {
		return CommentView{}, err
	}
	var myVote int
	if uid != 0 {
		var v models.CommentVote
		if err := s.db.Where("comment_id = ? AND user_id = ?", id, uid).First(&v).Error; err == nil {
			myVote = v.Value
		}
	}
	return CommentView{
		ID: c.ID, PostID: c.PostID, AuthorID: c.AuthorID, ParentID: c.ParentID,
		Content: c.Content, Points: c.Points, CreatedAt: c.CreatedAt,
		AuthorUsername: authors[c.AuthorID].Username,
		AuthorKarma:    karma[c.AuthorID],
		MyVote:         myVote,
	}, nil
}
