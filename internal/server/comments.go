package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const maxCommentLen = 1000

var errCommentParent = errors.New("la respuesta apunta a un comentario inexistente")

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
	content := strings.TrimSpace(r.FormValue("content"))
	var parentID *uint
	if pid := r.FormValue("parent_id"); pid != "" {
		v, err := strconv.ParseUint(pid, 10, 64)
		if err != nil {
			s.renderPost(w, r, uint(id), commentDraft{
				Err: errCommentParent.Error(), Content: content,
			}, http.StatusUnprocessableEntity)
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
		Content: content,
	}
	postID := uint(id)
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var post models.Post
		if err := notBlockedPosts(tx.Select("id", "author_id"), user.ID).First(&post, postID).Error; err != nil {
			return err
		}
		var parent models.Comment
		if parentID != nil {
			err := tx.Select("id", "author_id").Where("post_id = ?", postID).First(&parent, *parentID).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errCommentParent
			}
			if err != nil {
				return err
			}
			blocked, err := blockedBetween(tx, user.ID, parent.AuthorID)
			if err != nil {
				return err
			}
			if blocked {
				return gorm.ErrRecordNotFound
			}
		}
		cm.CreatedAt = models.Now()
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
	if errors.Is(err, errCommentParent) {
		s.renderPost(w, r, postID, commentDraft{Err: err.Error(), Content: content}, http.StatusUnprocessableEntity)
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(
		w, r,
		commentURL(cm),
		http.StatusSeeOther,
	)
}

const (
	// maxCommentsPerPost acota los comentarios que carga el detalle: se
	// muestran los últimos N primero.
	maxCommentsPerPost = 500
	// maxCommentDepth es la profundidad máxima que se indenta; las respuestas
	// más profundas se cuelgan del mismo nivel que su padre en el tope, así no
	// se pierde contenido.
	maxCommentDepth = 8
)

// handleCommentDelete borra un comentario: el autor o un admin (ADR-33).
func (s *Server) handleCommentDelete(w http.ResponseWriter, r *http.Request) {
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
	var cm models.Comment
	if err := s.db.First(&cm, uint(id)).Error; err != nil {
		s.notFound(w, r)
		return
	}
	if cm.AuthorID != user.ID && !user.IsAdmin {
		s.notFound(w, r)
		return
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return deleteComment(tx, cm.ID, cm.PostID)
	}); err != nil {
		s.serverError(w, r, err)
		return
	}
	redirectBack(w, r, postURL(cm.PostID))
}

// postCommentsPage resuelve el enlace y carga su página sobre la misma vista de SQLite.
func (s *Server) postCommentsPage(postID, viewer, target uint, page int) ([]models.Comment, Pagination, int64, error) {
	var rows []models.Comment
	var total int64
	var pager Pagination
	err := s.db.Transaction(func(tx *gorm.DB) error {
		base := func() *gorm.DB {
			return visibleComments(tx.Model(&models.Comment{}).Where("post_id = ?", postID), viewer)
		}
		if target != 0 {
			var comment models.Comment
			if err := base().Select("id", "created_at").First(&comment, target).Error; err != nil {
				return err
			}
			var newer int64
			if err := base().Where("(created_at, id) > (?, ?)", comment.CreatedAt, comment.ID).
				Count(&newer).Error; err != nil {
				return err
			}
			page = int(newer/maxCommentsPerPost) + 1
		}
		if err := base().Count(&total).Error; err != nil {
			return err
		}
		if int64(page-1) > max(total-1, 0)/maxCommentsPerPost {
			return gorm.ErrRecordNotFound
		}
		pager = pagination(page, total, maxCommentsPerPost, postURL(postID))
		return base().Order("created_at DESC, id DESC").
			Limit(maxCommentsPerPost).Offset((page - 1) * maxCommentsPerPost).Find(&rows).Error
	})
	return rows, pager, total, err
}

func (s *Server) commentTree(comments []models.Comment, uid uint) ([]*CommentNode, error) {
	if len(comments) == 0 {
		return []*CommentNode{}, nil
	}
	// La ventana trae los últimos N; se invierte para armar y mostrar el hilo
	// del más viejo al más nuevo.
	for i, j := 0, len(comments)-1; i < j; i, j = i+1, j-1 {
		comments[i], comments[j] = comments[j], comments[i]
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
			ID: c.ID, PostID: c.PostID, ParentID: c.ParentID, AuthorID: c.AuthorID,
			Content: c.Content, Points: c.Points, CreatedAt: c.CreatedAt,
			AuthorUsername: authors[c.AuthorID].Username,
			AuthorPoints:   points[c.AuthorID],
			MyVote:         myVotes[c.ID],
		}
	}
	// Profundidad de cada nodo y padre efectivo: en el tope, las respuestas se
	// cuelgan del mismo nivel para no indentar sin límite.
	depth := make(map[uint]int, len(comments))
	parent := make(map[uint]*uint, len(comments))
	roots := make([]*CommentNode, 0)
	for _, c := range comments {
		cv := views[c.ID]
		var ep *uint
		if cv.ParentID != nil {
			if _, ok := views[*cv.ParentID]; ok {
				if depth[*cv.ParentID] < maxCommentDepth {
					ep = cv.ParentID
					depth[c.ID] = depth[*cv.ParentID] + 1
				} else {
					ep = parent[*cv.ParentID]
					depth[c.ID] = maxCommentDepth
				}
			}
		}
		parent[c.ID] = ep
		if ep != nil {
			views[*ep].Children = append(views[*ep].Children, cv)
			continue
		}
		roots = append(roots, cv)
	}
	return roots, nil
}
