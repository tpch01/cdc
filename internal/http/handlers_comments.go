package http

import (
	"net/http"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const maxCommentLen = 1000

func (s *Server) handleComment(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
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
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" || len([]rune(content)) > maxCommentLen {
		http.Error(w, "comentario inválido", http.StatusUnprocessableEntity)
		return
	}
	cm := models.Comment{PostID: uint(id), AuthorID: user.ID, Content: content, CreatedAt: models.Now()}
	if err := s.db.Create(&cm).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/posts/"+strconv.FormatUint(id, 10)+"#comments", http.StatusSeeOther)
}