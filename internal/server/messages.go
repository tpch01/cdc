package server

import (
	"net/http"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const maxMessageLen = 1000

// unreadMessages cuenta los mensajes sin leer del usuario (badge del header).
func (s *Server) unreadMessages(userID uint) (int64, error) {
	var n int64
	err := s.db.Model(&models.Message{}).
		Where("to_id = ? AND read_at IS NULL", userID).Count(&n).Error
	return n, err
}

func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	page := parsePage(r)
	limit := limitOf(r)
	items, total, err := s.conversations(user.ID, page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/mensajes")
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	data := MessagesData{
		Page:       s.page(r, "mensajes"),
		Items:      items,
		Pagination: p,
	}
	data.Nav = "mensajes"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "messages", data, http.StatusOK)
}

// conversations arma una página de la bandeja: una fila por interlocutor con
// el último mensaje y los no leídos (misma ventana SQL que lastComments). El
// interlocutor sale de la clave de partición, no del autor del último mensaje:
// si el último mensaje es propio, from_id es uno mismo y la fila mostraría el
// usuario equivocado.
func (s *Server) conversations(userID uint, page, limit int) ([]ConversationView, int64, error) {
	var total int64
	if err := s.db.Raw(`SELECT COUNT(DISTINCT CASE WHEN from_id = ? THEN to_id ELSE from_id END)
		FROM messages WHERE from_id = ? OR to_id = ?`, userID, userID, userID).
		Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if offset >= int(total) {
		return []ConversationView{}, total, nil
	}
	var rows []struct {
		ID     uint
		PeerID uint
		Body   string
	}
	err := s.db.Raw(`SELECT id, peer_id, body FROM (
			SELECT m.id,
			       CASE WHEN m.from_id = ? THEN m.to_id ELSE m.from_id END AS peer_id,
			       m.body,
			       ROW_NUMBER() OVER (
			           PARTITION BY CASE WHEN m.from_id = ? THEN m.to_id ELSE m.from_id END
			           ORDER BY m.created_at DESC, m.id DESC
			       ) AS rn
			FROM messages m WHERE m.from_id = ? OR m.to_id = ?
		) WHERE rn = 1 ORDER BY id DESC LIMIT ? OFFSET ?`,
		userID, userID, userID, userID, limit, offset).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []ConversationView{}, total, nil
	}
	peerIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		peerIDs = append(peerIDs, row.PeerID)
	}
	unread, err := s.unreadByPeer(userID)
	if err != nil {
		return nil, 0, err
	}
	users, err := s.authorsByID(peerIDs)
	if err != nil {
		return nil, 0, err
	}
	points, err := s.pointsByUser(peerIDs)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ConversationView, 0, len(rows))
	for _, row := range rows {
		peer := users[row.PeerID]
		out = append(out, ConversationView{
			PeerUsername: peer.Username,
			PeerPoints:   points[row.PeerID],
			LastBody:     row.Body,
			Unread:       unread[row.PeerID],
		})
	}
	return out, total, nil
}

// unreadByPeer cuenta los mensajes sin leer por remitente.
func (s *Server) unreadByPeer(userID uint) (map[uint]int64, error) {
	var rows []struct {
		FromID uint
		Total  int64
	}
	if err := s.db.Model(&models.Message{}).
		Select("from_id, COUNT(*) AS total").
		Where("to_id = ? AND read_at IS NULL", userID).
		Group("from_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]int64, len(rows))
	for _, r := range rows {
		out[r.FromID] = r.Total
	}
	return out, nil
}

func (s *Server) handleConversation(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	peer, ok := s.messagePeer(w, r, user)
	if !ok {
		return
	}
	s.renderConversation(w, r, user, peer, messageDraft{}, http.StatusOK)
}

// renderConversation arma y renderiza la conversación. Con un borrador (envío
// rechazado) el composer vuelve con el error y el texto; en la apertura normal
// marca como leídos los mensajes entrantes.
func (s *Server) renderConversation(w http.ResponseWriter, r *http.Request, user *models.User, peer models.User, draft messageDraft, status int) {
	page := parsePage(r)
	limit := limitOf(r)
	items, total, err := s.conversationPage(user.ID, peer.ID, page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/mensajes/"+peer.Username)
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	// Leer la conversación = marcar como leídos los mensajes entrantes; un
	// envío rechazado no marca nada.
	if status == http.StatusOK {
		if err := s.markConversationRead(user.ID, peer.ID); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	points, err := s.userPoints(peer.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	canSend, note, err := s.canMessageTo(peer.ID, user.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := ConversationData{
		Page:       s.page(r, "@"+peer.Username),
		Peer:       peer.Username,
		PeerPoints: points,
		Items:      items,
		Pagination: p,
		CanSend:    canSend,
		SendNote:   note,
		Draft:      draft.Content,
		SendErr:    draft.Err,
	}
	data.Nav = "mensajes"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "conversation", data, status)
}

// messagePeer resuelve el interlocutor del path y corta si no existe o es el
// propio usuario.
func (s *Server) messagePeer(w http.ResponseWriter, r *http.Request, user *models.User) (models.User, bool) {
	var peer models.User
	err := s.db.Where("username = ?", r.PathValue("username")).First(&peer).Error
	if err != nil {
		s.notFound(w, r)
		return peer, false
	}
	if peer.ID == user.ID {
		http.Error(w, "no puedes mandarte mensajes a ti mismo", http.StatusBadRequest)
		return peer, false
	}
	return peer, true
}

// conversationPage trae la página pedida: los más nuevos primero para el
// pager y luego se invierten para leerlos en orden.
func (s *Server) conversationPage(userID, peerID uint, page, limit int) ([]MessageView, int64, error) {
	base := func() *gorm.DB {
		return s.db.Model(&models.Message{}).
			Where("(from_id = ? AND to_id = ?) OR (from_id = ? AND to_id = ?)", userID, peerID, peerID, userID).
			Order("created_at DESC, id DESC")
	}
	msgs, total, err := paginate[models.Message](sameQuery(base), page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]MessageView, 0, len(msgs))
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		out = append(out, MessageView{
			ID:        m.ID,
			FromMe:    m.FromID == userID,
			Body:      m.Body,
			CreatedAt: m.CreatedAt,
		})
	}
	return out, total, nil
}

// markConversationRead marca como leídos los mensajes entrantes del par.
func (s *Server) markConversationRead(userID, peerID uint) error {
	return s.db.Model(&models.Message{}).
		Where("to_id = ? AND from_id = ? AND read_at IS NULL", userID, peerID).
		Update("read_at", models.Now()).Error
}

func (s *Server) handleMessageSend(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	peer, ok := s.messagePeer(w, r, user)
	if !ok {
		return
	}
	if ok, note, err := s.canMessageTo(peer.ID, user.ID); err != nil {
		s.serverError(w, r, err)
		return
	} else if !ok {
		http.Error(w, "no puedes escribirle: "+note, http.StatusForbidden)
		return
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		s.renderConversation(w, r, user, peer, messageDraft{
			Err: "escribí un mensaje", Content: body,
		}, http.StatusUnprocessableEntity)
		return
	}
	if len([]rune(body)) > maxMessageLen {
		s.renderConversation(w, r, user, peer, messageDraft{
			Err: "el mensaje supera los 1.000 caracteres", Content: body,
		}, http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.Create(&models.Message{
		FromID: user.ID, ToID: peer.ID, Body: body, CreatedAt: models.Now(),
	}).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/mensajes/"+peer.Username, http.StatusSeeOther)
}
