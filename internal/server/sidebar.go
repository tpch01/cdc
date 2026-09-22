package server

import (
	"net/http"

	"cdc/internal/models"
)

// userSidebarData arma el rail izquierdo: puntos, siguiendo, comunidades y
// sugerencias del usuario logueado. Sin sesión no se consulta nada.
func (s *Server) userSidebarData(uid uint, sb *Sidebar) error {
	if uid == 0 {
		return nil
	}
	points, err := s.userPoints(uid)
	if err != nil {
		return err
	}
	sb.MePoints = points
	unread, err := s.unreadNotifications(uid)
	if err != nil {
		return err
	}
	sb.UnreadNotes = unread
	unreadMsgs, err := s.unreadMessages(uid)
	if err != nil {
		return err
	}
	sb.UnreadMessages = unreadMsgs
	if err := s.db.Model(&models.User{}).
		Where("id IN (?)", s.db.Model(&models.Follow{}).
			Select("followee_id").
			Where("follower_id = ?", uid).
			Order("created_at DESC").
			Limit(8)).
		Order("username ASC").
		Find(&sb.FollowingUsers).Error; err != nil {
		return err
	}
	if err := s.db.Model(&models.Community{}).
		Where("id IN (?)", s.db.Model(&models.CommunityFollow{}).
			Select("community_id").
			Where("user_id = ?", uid).
			Order("created_at DESC").
			Limit(8)).
		Order("name ASC").
		Find(&sb.MyCommunities).Error; err != nil {
		return err
	}
	return visibleUsers(s.db.Model(&models.User{}).
		Select("users.*, COUNT(posts.id) AS post_count").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Where("users.id <> ?", uid).
		Where("users.id NOT IN (?)", s.db.Model(&models.Follow{}).
			Select("followee_id").
			Where("follower_id = ?", uid)), uid).
		Group("users.id").
		Order("post_count DESC, users.id ASC").
		Limit(5).
		Find(&sb.Suggestions).Error
}

// siteSidebarData completa el rail derecho: estadísticas, top usuarios,
// comunidades del directorio y último visitado. Con los rails ocultos
// (preferencia del dispositivo) no consulta nada.
func (s *Server) siteSidebarData(r *http.Request, p *Page) error {
	if !p.Prefs.Rails {
		return nil
	}
	stats, err := s.loadStats()
	if err != nil {
		return err
	}
	p.SiteStats = stats
	top, err := s.topUsers(5, currentUserID(r))
	if err != nil {
		return err
	}
	p.TopUsers = top
	communities, err := s.communityDirectory()
	if err != nil {
		return err
	}
	counts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		return err
	}
	p.TopCommunities = communitiesByActivity(communities, counts, 8)
	if p.Prefs.Historial {
		visited, err := s.lastVisitedPosts(r)
		if err != nil {
			return err
		}
		p.LastVisited = visited
	}
	return nil
}
