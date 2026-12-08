package server

import (
	"log"
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleCommunity(w http.ResponseWriter, r *http.Request) {
	s.renderCommunity(w, r, r.PathValue("slug"), r.URL.Query().Get("vista"), parsePage(r), composerDraft{}, http.StatusOK)
}

func (s *Server) renderCommunity(w http.ResponseWriter, r *http.Request, slug, view string, page int, composer composerDraft, status int) {
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		s.notFound(w, r)
		return
	}
	uid := currentUserID(r)
	limit := limitOf(r)
	following := false
	if uid != 0 {
		var n int64
		if err := s.db.Model(&models.CommunityFollow{}).
			Where("user_id = ? AND community_id = ?", uid, com.ID).Count(&n).Error; err != nil {
			s.serverError(w, r, err)
			return
		}
		following = n > 0
	}
	posts, total, err := s.communityPosts(com.ID, page, uid, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if view != "catalogo" {
		view = "lista"
	}
	p := pagination(page, total, limit, communityURL(slug, view))
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	// Una vista válida suma una visita del día; los 404 y los re-render de
	// error (422 del composer) no cuentan. El contador no debe tumbar la
	// página si falla.
	if status == http.StatusOK {
		if err := s.registerCommunityVisit(com.ID); err != nil {
			log.Printf("visita comunidad %s: %v", com.Slug, err)
		}
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	comments, err := s.lastComments(postIDs(posts), uid, 3)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	views := make([]CommunityPost, 0, len(enriched))
	for _, fp := range enriched {
		views = append(views, CommunityPost{
			PostView: fp, LastComments: comments[fp.ID],
		})
	}
	members, err := s.communityMembers(com.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	contribs, err := s.topCommunityContributors(com.ID, uid, 5)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := CommunityData{
		Page:            s.page(r, "#"+com.Name),
		Community:       &com,
		Total:           total,
		Members:         members,
		Following:       following,
		View:            view,
		Posts:           views,
		Pagination:      p,
		TopContributors: contribs,
		Composer:        composer,
	}
	data.Nav = "comunidades"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "community", data, status)
}

func (s *Server) communityMembers(communityID uint) (int64, error) {
	var n int64
	err := s.db.Model(&models.CommunityFollow{}).
		Where("community_id = ?", communityID).
		Count(&n).Error
	return n, err
}

func (s *Server) topCommunityContributors(communityID, viewer uint, limit int) ([]UserWithPoints, error) {
	var out []UserWithPoints
	err := visibleUsers(s.db.Model(&models.User{}), viewer).
		Select("users.*, COALESCE(SUM(posts.points), 0) AS points").
		Joins("JOIN posts ON posts.author_id = users.id").
		Where("posts.community_id = ?", communityID).
		Group("users.id").
		Order("points DESC, users.id ASC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}

func (s *Server) handleCommunityFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		s.notFound(w, r)
		return
	}
	var following bool
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		following, err = toggleRow(tx,
			"user_id = ? AND community_id = ?", []any{user.ID, com.ID},
			func() *models.CommunityFollow {
				return &models.CommunityFollow{UserID: user.ID, CommunityID: com.ID, CreatedAt: models.Now()}
			})
		return err
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := followCommunityData{
		Slug:      com.Slug,
		Me:        true,
		Following: following,
		CSRF:      tokenOf(s.secret, user.ID),
	}
	s.renderPartial(w, r, "follow_community_button", data, http.StatusOK)
}

// communityURL es la base del pager: conserva la vista para que paginar el
// catálogo no vuelva a la lista.
func communityURL(slug, vista string) string {
	if vista == "catalogo" {
		return "/c/" + slug + "?vista=catalogo"
	}
	return "/c/" + slug
}
