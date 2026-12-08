package server

import (
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// notify crea un aviso para userID por una acción de actorID. Los avisos a
// uno mismo y los de usuarios bloqueados en cualquier dirección se descartan,
// igual que los tipos silenciados en user_prefs: así el resto de los handlers
// no repite los chequeos.
func notify(tx *gorm.DB, userID, actorID uint, kind models.NotificationKind, postID, commentID *uint) error {
	if userID == 0 || userID == actorID {
		return nil
	}
	blocked, err := blockedBetween(tx, userID, actorID)
	if err != nil {
		return err
	}
	if blocked {
		return nil
	}
	prefs, err := userPrefs(tx, userID)
	if err != nil {
		return err
	}
	if !prefs.Notifies(kind) {
		return nil
	}
	return tx.Create(&models.Notification{
		UserID:    userID,
		ActorID:   actorID,
		Kind:      kind,
		PostID:    postID,
		CommentID: commentID,
		CreatedAt: models.Now(),
	}).Error
}

// notifyVoteOnce avisa de un voto a favor una sola vez: alternar el voto
// (arriba/abajo/arriba) no debe duplicar el aviso.
func notifyVoteOnce(tx *gorm.DB, userID, actorID uint, kind models.NotificationKind, postID, commentID *uint) error {
	var n int64
	if err := voteNotificationQuery(tx, userID, actorID, kind, postID, commentID).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return notify(tx, userID, actorID, kind, postID, commentID)
}

// clearVoteNotification borra el aviso de un voto a favor que se fue (cambio a
// negativo o desvoto): no debe quedar un aviso colgado.
func clearVoteNotification(tx *gorm.DB, userID, actorID uint, kind models.NotificationKind, postID, commentID *uint) error {
	return voteNotificationQuery(tx, userID, actorID, kind, postID, commentID).
		Delete(&models.Notification{}).Error
}

func voteNotificationQuery(tx *gorm.DB, userID, actorID uint, kind models.NotificationKind, postID, commentID *uint) *gorm.DB {
	q := tx.Model(&models.Notification{}).
		Where("user_id = ? AND actor_id = ? AND kind = ?", userID, actorID, kind)
	if postID != nil {
		q = q.Where("post_id = ?", *postID)
	} else {
		q = q.Where("post_id IS NULL")
	}
	if commentID != nil {
		q = q.Where("comment_id = ?", *commentID)
	} else {
		q = q.Where("comment_id IS NULL")
	}
	return q
}

// unreadNotifications cuenta los avisos sin leer del usuario (badge del header).
func (s *Server) unreadNotifications(userID uint) (int64, error) {
	var n int64
	err := s.db.Model(&models.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).Count(&n).Error
	return n, err
}

// markNotificationsRead marca todo como leído: la página de avisos se abre con
// el listado a la vista.
func (s *Server) markNotificationsRead(userID uint) error {
	return s.db.Model(&models.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", models.Now()).Error
}

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		loginRedirect(w, r)
		return
	}
	page := parsePage(r)
	limit := limitOf(r)
	items, total, err := s.notificationsPage(user.ID, page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/notificaciones")
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	// El listado ya está a la vista: se marca leído antes de renderizar.
	if err := s.markNotificationsRead(user.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	data := NotificationsData{
		Page:       s.page(r, "notificaciones"),
		Items:      items,
		Pagination: p,
	}
	data.Nav = "notificaciones"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "notifications", data, http.StatusOK)
}

// notificationsPage trae una página de avisos con el actor, el texto y el
// destino resueltos por lote.
func (s *Server) notificationsPage(userID uint, page, limit int) ([]NotificationView, int64, error) {
	base := func() *gorm.DB {
		return s.db.Model(&models.Notification{}).
			Where("user_id = ?", userID).
			Order("created_at DESC, id DESC")
	}
	notes, total, err := paginate[models.Notification](sameQuery(base), page, limit)
	if err != nil {
		return nil, 0, err
	}
	if len(notes) == 0 {
		return []NotificationView{}, total, nil
	}

	actorIDs := make([]uint, 0, len(notes))
	postIDs := make([]uint, 0, len(notes))
	commentIDs := make([]uint, 0, len(notes))
	for _, n := range notes {
		actorIDs = append(actorIDs, n.ActorID)
		if n.PostID != nil {
			postIDs = append(postIDs, *n.PostID)
		}
		if n.CommentID != nil {
			commentIDs = append(commentIDs, *n.CommentID)
		}
	}
	actors, err := s.authorsByID(actorIDs)
	if err != nil {
		return nil, 0, err
	}
	points, err := s.pointsByUser(actorIDs)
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

	out := make([]NotificationView, 0, len(notes))
	for _, n := range notes {
		v := NotificationView{
			ID:            n.ID,
			ActorUsername: actors[n.ActorID].Username,
			ActorPoints:   points[n.ActorID],
			CreatedAt:     n.CreatedAt,
		}
		switch n.Kind {
		case models.NotifyPostVote:
			v.Text = "votó tu post"
			if p, ok := posts[uintOf(n.PostID)]; ok {
				v.Target = postLabel(p)
				v.URL = postURL(p.ID)
			}
		case models.NotifyCommentVote:
			v.Text = "votó tu comentario"
			if c, ok := comments[uintOf(n.CommentID)]; ok {
				v.Target = preview(c.Content, 60)
				v.URL = commentURL(c)
			}
		case models.NotifyComment, models.NotifyReply:
			v.Text = "comentó tu post"
			if n.Kind == models.NotifyReply {
				v.Text = "respondió tu comentario"
			}
			if c, ok := comments[uintOf(n.CommentID)]; ok {
				v.Target = preview(c.Content, 60)
				v.URL = commentURL(c)
			}
		case models.NotifyFollow:
			v.Text = "te empezó a seguir"
			v.URL = "/u/" + actors[n.ActorID].Username
		}
		// Destino irresoluble (post o comentario borrado): el aviso se muestra
		// sin enlace para que la página coincida con el total del pager.
		if v.URL == "" {
			v.Target = ""
		}
		out = append(out, v)
	}
	return out, total, nil
}

func uintOf(v *uint) uint {
	if v == nil {
		return 0
	}
	return *v
}

func postURL(id uint) string {
	return "/posts/" + strconv.FormatUint(uint64(id), 10)
}

func commentURL(c models.Comment) string {
	return commentPermalink(c.PostID, c.ID)
}

func commentPermalink(postID, commentID uint) string {
	id := strconv.FormatUint(uint64(commentID), 10)
	return postURL(postID) + "?comentario=" + id + "#c" + id
}

// postsByID resuelve posts por id para armar los avisos.
func (s *Server) postsByID(ids []uint) (map[uint]models.Post, error) {
	m := make(map[uint]models.Post, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var ps []models.Post
	if err := s.db.Where("id IN ?", ids).Find(&ps).Error; err != nil {
		return nil, err
	}
	for _, p := range ps {
		m[p.ID] = p
	}
	return m, nil
}

// commentsByID resuelve comentarios por id para armar los avisos.
func (s *Server) commentsByID(ids []uint) (map[uint]models.Comment, error) {
	m := make(map[uint]models.Comment, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var cs []models.Comment
	if err := s.db.Where("id IN ?", ids).Find(&cs).Error; err != nil {
		return nil, err
	}
	for _, c := range cs {
		m[c.ID] = c
	}
	return m, nil
}

// postLabel es el texto del post en un aviso: título o preview del contenido.
func postLabel(p models.Post) string {
	if p.Title != "" {
		return p.Title
	}
	return preview(p.Content, 60)
}
