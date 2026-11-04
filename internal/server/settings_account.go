package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

const maxBioLen = 200

// settingsData arma el panel de ajustes para una tab: preferencias del
// dispositivo y, con sesión, la bio y las preferencias de cuenta.
func (s *Server) settingsData(r *http.Request, tab string) (SettingsData, error) {
	u := ctxUser(r)
	p := s.page(r, "ajustes")
	p.ThemeMode = modeOf(r)
	p.Palette = paletteOf(r)
	p.Nav = "ajustes"
	d := SettingsData{
		Page:           p,
		Tab:            tab,
		Tabs:           settingsTabsFor(u, tab),
		PaletteGroups:  paletteGroups(),
		PerPageOptions: perPageOptions,
		FeedTabs:       feedTabs,
	}
	if u != nil {
		d.Bio = u.Bio
		prefs, err := userPrefs(s.db, u.ID)
		if err != nil {
			return SettingsData{}, err
		}
		d.UserPrefs = prefs
		blocked, err := s.blockedUsers(u.ID)
		if err != nil {
			return SettingsData{}, err
		}
		d.Blocked = blocked
	}
	return d, nil
}

// settingsPage arma el panel completo, con el rail del sitio (layout tablón).
func (s *Server) settingsPage(r *http.Request, tab string) (SettingsData, error) {
	data, err := s.settingsData(r, tab)
	if err != nil {
		return SettingsData{}, err
	}
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		return SettingsData{}, err
	}
	return data, nil
}

// handleSettingsNotifications guarda los avisos por tipo. Los checkboxes no
// marcados no viajan en el POST: ausencia = apagado.
func (s *Server) handleSettingsNotifications(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	prefs, err := userPrefs(s.db, user.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	prefs.NotifyPostVote = r.FormValue("notify_post_vote") == prefSi
	prefs.NotifyCommentVote = r.FormValue("notify_comment_vote") == prefSi
	prefs.NotifyComment = r.FormValue("notify_comment") == prefSi
	prefs.NotifyReply = r.FormValue("notify_reply") == prefSi
	prefs.NotifyFollow = r.FormValue("notify_follow") == prefSi
	if err := saveUserPrefs(s.db, &prefs, prefColumnsNotifications); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?tab="+settingsTabAvisos, http.StatusSeeOther)
}

// handleSettingsPrivacy guarda quién puede escribirle y la visibilidad.
func (s *Server) handleSettingsPrivacy(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	prefs, err := userPrefs(s.db, user.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	prefs.WhoCanMessage = formChoice(r, "who_can_message", models.MsgTodos,
		models.MsgTodos, models.MsgSeguidos, models.MsgNadie)
	prefs.ProfileNoindex = r.FormValue("profile_noindex") == prefSi
	prefs.HideOnline = r.FormValue("hide_online") == prefSi
	if err := saveUserPrefs(s.db, &prefs, prefColumnsPrivacy); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?tab="+settingsTabPrivacidad, http.StatusSeeOther)
}

// accountUser corta las acciones de cuenta sin sesión: vuelve al login.
func (s *Server) accountUser(w http.ResponseWriter, r *http.Request) *models.User {
	user := ctxUser(r)
	if user == nil {
		loginRedirect(w, r)
		return nil
	}
	return user
}

func (s *Server) handleSettingsProfile(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	bio := strings.TrimSpace(r.FormValue("bio"))
	if len([]rune(bio)) > maxBioLen {
		data, err := s.settingsPage(r, settingsTabCuenta)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Bio = bio
		data.ProfileErr = "la bio supera los 200 caracteres"
		s.render(w, r, "settings", data, http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.Model(&models.User{}).Where("id = ?", user.ID).
		Update("bio", bio).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?tab="+settingsTabCuenta, http.StatusSeeOther)
}

func (s *Server) handleSettingsPassword(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	current := r.FormValue("actual")
	next := r.FormValue("nueva")
	repeat := r.FormValue("repetir")

	var perr string
	switch {
	case !auth.VerifyPassword(user.PasswordHash, current):
		perr = "la contraseña actual no coincide"
	case len([]rune(next)) < 8:
		perr = "la nueva contraseña debe tener al menos 8 caracteres"
	case next != repeat:
		perr = "las contraseñas nuevas no coinciden"
	}
	if perr != "" {
		data, err := s.settingsPage(r, settingsTabCuenta)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.PasswordErr = perr
		s.render(w, r, "settings", data, http.StatusUnprocessableEntity)
		return
	}

	hash, err := auth.HashPassword(next)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// La versión sube de forma atómica en el UPDATE: dos cambios concurrentes
	// no pueden escribir el mismo número y dejar viva una sesión que debía
	// invalidarse (ADR-28).
	if err := s.db.Model(&models.User{}).Where("id = ?", user.ID).
		Updates(map[string]any{
			"password_hash":   hash,
			"session_version": gorm.Expr("session_version + 1"),
		}).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.resignCurrentSession(w, r, user.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?tab="+settingsTabCuenta, http.StatusSeeOther)
}

// handleSettingsSessionsClose cierra las demás sesiones sin tocar la
// contraseña: sube la versión (ADR-28) y re-firma la sesión actual.
func (s *Server) handleSettingsSessionsClose(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	if err := s.db.Model(&models.User{}).Where("id = ?", user.ID).
		Update("session_version", gorm.Expr("session_version + 1")).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.resignCurrentSession(w, r, user.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/settings?tab="+settingsTabCuenta, http.StatusSeeOther)
}

// resignCurrentSession relee la versión de sesión del usuario y re-firma la
// cookie actual con ella: las demás quedan invalidadas al instante (ADR-28).
func (s *Server) resignCurrentSession(w http.ResponseWriter, r *http.Request, userID uint) error {
	var version int64
	if err := s.db.Model(&models.User{}).Where("id = ?", userID).
		Pluck("session_version", &version).Error; err != nil {
		return err
	}
	return s.setSession(w, r, userID, version)
}

func (s *Server) handleSettingsDelete(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	if strings.TrimSpace(r.FormValue("confirmar")) != user.Username {
		data, err := s.settingsPage(r, settingsTabCuenta)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.DeleteErr = "escribí tu usuario (" + user.Username + ") para confirmar"
		s.render(w, r, "settings", data, http.StatusUnprocessableEntity)
		return
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		return deleteAccount(tx, user.ID)
	}); err != nil {
		s.serverError(w, r, err)
		return
	}
	log.Printf("usuario borrado: %s", user.Username)
	s.clearSession(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// deleteAccount borra todo lo del usuario en una transacción. No hay FOREIGN
// KEY (ADR-15), así que la cascada es explícita; los puntos denormalizados de
// posts y comentarios ajenos se ajustan antes de borrar los votos.
func deleteAccount(tx *gorm.DB, uid uint) error {
	var postIDs []uint
	if err := tx.Model(&models.Post{}).Where("author_id = ?", uid).
		Pluck("id", &postIDs).Error; err != nil {
		return err
	}
	var commentIDs []uint
	if err := tx.Model(&models.Comment{}).Where("author_id = ?", uid).
		Pluck("id", &commentIDs).Error; err != nil {
		return err
	}
	// Posts de otros donde comentó: su bump se recalcula sin esos comentarios.
	var commentedPostIDs []uint
	commented := tx.Model(&models.Comment{}).Where("author_id = ?", uid)
	if len(postIDs) > 0 {
		commented = commented.Where("post_id NOT IN ?", postIDs)
	}
	if err := commented.Distinct().Pluck("post_id", &commentedPostIDs).Error; err != nil {
		return err
	}
	// Comentarios de terceros que viven en posts del usuario.
	var postCommentIDs []uint
	if len(postIDs) > 0 {
		if err := tx.Model(&models.Comment{}).Where("post_id IN ?", postIDs).
			Pluck("id", &postCommentIDs).Error; err != nil {
			return err
		}
	}
	allComments := append(commentIDs, postCommentIDs...)

	if err := tx.Exec(`UPDATE posts SET points = points - (
			SELECT value FROM votes WHERE votes.post_id = posts.id AND votes.user_id = ?
		) WHERE id IN (SELECT post_id FROM votes WHERE user_id = ?)`, uid, uid).Error; err != nil {
		return err
	}
	if err := tx.Exec(`UPDATE comments SET points = points - (
			SELECT value FROM comment_votes WHERE comment_votes.comment_id = comments.id AND comment_votes.user_id = ?
		) WHERE id IN (SELECT comment_id FROM comment_votes WHERE user_id = ?)`, uid, uid).Error; err != nil {
		return err
	}

	deletes := []struct {
		query string
		args  []any
	}{
		{"DELETE FROM comment_votes WHERE user_id = ? OR comment_id IN ?", []any{uid, allComments}},
		{"DELETE FROM votes WHERE user_id = ? OR post_id IN ?", []any{uid, postIDs}},
		{"DELETE FROM comments WHERE id IN ?", []any{allComments}},
		{"DELETE FROM posts WHERE author_id = ?", []any{uid}},
		{"DELETE FROM notifications WHERE user_id = ? OR actor_id = ? OR post_id IN ? OR comment_id IN ?",
			[]any{uid, uid, postIDs, allComments}},
		{"DELETE FROM follows WHERE follower_id = ? OR followee_id = ?", []any{uid, uid}},
		{"DELETE FROM community_follows WHERE user_id = ?", []any{uid}},
		{"DELETE FROM saved_posts WHERE user_id = ? OR post_id IN ?", []any{uid, postIDs}},
		{"DELETE FROM hidden_posts WHERE user_id = ? OR post_id IN ?", []any{uid, postIDs}},
		{"DELETE FROM messages WHERE from_id = ? OR to_id = ?", []any{uid, uid}},
		{"DELETE FROM user_prefs WHERE user_id = ?", []any{uid}},
		{"DELETE FROM blocks WHERE blocker_id = ? OR blocked_id = ?", []any{uid, uid}},
		{"DELETE FROM reports WHERE reporter_id = ? OR resolved_by = ? OR post_id IN ? OR comment_id IN ?",
			[]any{uid, uid, postIDs, allComments}},
		{"DELETE FROM users WHERE id = ?", []any{uid}},
	}
	for _, d := range deletes {
		if err := tx.Exec(d.query, d.args...).Error; err != nil {
			return err
		}
	}

	if len(commentedPostIDs) > 0 {
		return tx.Exec(`UPDATE posts SET last_comment_at = COALESCE(
				(SELECT MAX(created_at) FROM comments WHERE comments.post_id = posts.id), created_at
			) WHERE id IN ?`, commentedPostIDs).Error
	}
	return nil
}

// AccountExport es la copia de los datos del usuario (sin el hash de la
// contraseña ni los mensajes recibidos, que son de quien los escribió).
type AccountExport struct {
	Username     string               `json:"username"`
	Bio          string               `json:"bio"`
	CreatedAt    int64                `json:"created_at"`
	Posts        []models.Post        `json:"posts"`
	Comments     []models.Comment     `json:"comments"`
	PostVotes    []models.Vote        `json:"post_votes"`
	CommentVotes []models.CommentVote `json:"comment_votes"`
	Following    []string             `json:"following"`
	Communities  []string             `json:"communities"`
	SavedPosts   []uint               `json:"saved_posts"`
	HiddenPosts  []uint               `json:"hidden_posts"`
	MessagesSent []models.Message     `json:"messages_sent"`
}

func (s *Server) handleSettingsExport(w http.ResponseWriter, r *http.Request) {
	user := s.accountUser(w, r)
	if user == nil {
		return
	}
	data, err := s.accountExport(user)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cdc-`+user.Username+`.json"`)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		log.Printf("exportar datos de %s: %v", user.Username, err)
	}
}

func (s *Server) accountExport(user *models.User) (AccountExport, error) {
	out := AccountExport{Username: user.Username, Bio: user.Bio, CreatedAt: user.CreatedAt}
	if err := s.db.Where("author_id = ?", user.ID).Order("id ASC").Find(&out.Posts).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Where("author_id = ?", user.ID).Order("id ASC").Find(&out.Comments).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Where("user_id = ?", user.ID).Order("post_id ASC").Find(&out.PostVotes).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Where("user_id = ?", user.ID).Order("comment_id ASC").Find(&out.CommentVotes).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Model(&models.SavedPost{}).Where("user_id = ?", user.ID).
		Order("created_at ASC").Pluck("post_id", &out.SavedPosts).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Model(&models.HiddenPost{}).Where("user_id = ?", user.ID).
		Order("created_at ASC").Pluck("post_id", &out.HiddenPosts).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Model(&models.User{}).
		Where("id IN (?)", s.db.Model(&models.Follow{}).Select("followee_id").Where("follower_id = ?", user.ID)).
		Order("username ASC").Pluck("username", &out.Following).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Model(&models.Community{}).
		Where("id IN (?)", s.db.Model(&models.CommunityFollow{}).Select("community_id").Where("user_id = ?", user.ID)).
		Order("slug ASC").Pluck("slug", &out.Communities).Error; err != nil {
		return AccountExport{}, err
	}
	if err := s.db.Where("from_id = ?", user.ID).Order("id ASC").Find(&out.MessagesSent).Error; err != nil {
		return AccountExport{}, err
	}
	return out, nil
}
