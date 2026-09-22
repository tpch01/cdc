package server

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

var errPostNotFound = errors.New("post no encontrado")

// voteView es la vista mínima de los partials "vote"/"comment_vote": alcanza
// con el id, los puntos y mi voto, así no hace falta releer ni enriquecer la
// fila después de votar.
type voteView struct {
	ID     uint
	Points int
	MyVote int
}

// voteDelta decide qué hacer con un voto existente:
// remove borra la fila, delta ajusta los puntos acumulados.
func voteDelta(existing, value int) (remove bool, delta int) {
	if existing == value {
		return true, -value
	}
	return false, 2 * value
}

// toggleVote aplica el toggle del usuario sobre una tabla de votos: crea el
// voto si no existe, lo cambia si es opuesto o lo borra si repite el actual.
func toggleVote[V any](tx *gorm.DB, where string, args []any, build func() *V, valueOf func(*V) int, value int) (remove bool, delta int, err error) {
	var v V
	e := tx.Where(where, args...).First(&v).Error
	switch {
	case errors.Is(e, gorm.ErrRecordNotFound):
		if e := tx.Create(build()).Error; e != nil {
			return false, 0, e
		}
		return false, value, nil
	case e != nil:
		return false, 0, e
	}
	remove, delta = voteDelta(valueOf(&v), value)
	if remove {
		if e := tx.Delete(&v).Error; e != nil {
			return false, 0, e
		}
	} else if e := tx.Model(&v).Update("value", value).Error; e != nil {
		return false, 0, e
	}
	return remove, delta, nil
}

func (s *Server) handlePostVote(w http.ResponseWriter, r *http.Request) {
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
	var value int
	switch r.URL.Query().Get("dir") {
	case "up":
		value = 1
	case "down":
		value = -1
	default:
		http.Error(w, "dirección inválida", http.StatusBadRequest)
		return
	}
	postID := uint(id)

	var view voteView
	var authorID uint
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var post models.Post
		if e := tx.Select("id, author_id").Where("id = ?", postID).First(&post).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return errPostNotFound
			}
			return e
		}
		authorID = post.AuthorID
		if blocked, e := blockedBetween(tx, user.ID, authorID); e != nil {
			return e
		} else if blocked {
			return errPostNotFound
		}
		remove, delta, e := toggleVote[models.Vote](tx,
			"post_id = ? AND user_id = ?", []any{postID, user.ID},
			func() *models.Vote {
				return &models.Vote{PostID: postID, UserID: user.ID, Value: value, CreatedAt: models.Now()}
			},
			func(v *models.Vote) int { return v.Value },
			value)
		if e != nil {
			return e
		}
		view.MyVote = value
		if remove {
			view.MyVote = 0
		}
		// Solo el voto a favor avisa: el negativo no suma ruido al autor.
		// Alternar el voto no duplica el aviso y, si el voto a favor se va,
		// el aviso se retira.
		if !remove && value == 1 {
			if e := notifyVoteOnce(tx, authorID, user.ID, models.NotifyPostVote, &postID, nil); e != nil {
				return e
			}
		} else if e := clearVoteNotification(tx, authorID, user.ID, models.NotifyPostVote, &postID, nil); e != nil {
			return e
		}
		if e := tx.Model(&models.Post{}).Where("id = ?", postID).
			UpdateColumn("points", gorm.Expr("points + ?", delta)).Error; e != nil {
			return e
		}
		return tx.Raw("SELECT points FROM posts WHERE id = ?", postID).Scan(&view.Points).Error
	})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	view.ID = postID
	data := postVoteData{
		Post: view,
		CSRF: tokenOf(s.secret, user.ID),
		Me:   true,
	}
	s.renderPartial(w, r, "vote", data, http.StatusOK)
}
