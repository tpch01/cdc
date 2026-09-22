package server

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const (
	communitiesFeedLimit = 10
	communitiesSideLimit = 5
	communityNameMin     = 3
	communityNameMax     = 60
	communityDescMax     = 200
)

// Vistas de /comunidades: el directorio (crear + todas) y la actividad
// (últimos posts y comentarios). Cada vista carga solo lo que muestra.
const (
	communitiesTabDirectorio = "directorio"
	communitiesTabActividad  = "actividad"
)

func isCommunitiesTab(tab string) bool {
	return tab == communitiesTabDirectorio || tab == communitiesTabActividad
}

func (s *Server) handleCommunities(w http.ResponseWriter, r *http.Request) {
	s.renderCommunities(w, r, CommunitiesData{}, http.StatusOK)
}

func (s *Server) renderCommunities(w http.ResponseWriter, r *http.Request, data CommunitiesData, status int) {
	uid := currentUserID(r)
	if !isCommunitiesTab(data.Tab) {
		data.Tab = r.URL.Query().Get("tab")
	}
	if !isCommunitiesTab(data.Tab) {
		data.Tab = communitiesTabDirectorio
	}

	postCounts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// El rail muestra destacadas y recientes en las dos vistas.
	featured, err := s.featuredCommunities(communitiesSideLimit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	recent, err := s.recentCommunities(communitiesSideLimit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Featured = communityViews(featured, postCounts, nil, nil)
	data.RecentCommunities = communityViews(recent, postCounts, nil, nil)

	if data.Tab == communitiesTabActividad {
		posts, err := s.lastPosts(uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		comments, err := s.lastCommentsGlobal(uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.LastPosts, data.LastComments = posts, comments
	} else {
		communities, err := s.communityDirectory()
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		memberCounts, err := s.countByCommunity(&models.CommunityFollow{})
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		following := map[uint]bool{}
		if uid != 0 {
			var cfs []models.CommunityFollow
			if err := s.db.Where("user_id = ?", uid).Find(&cfs).Error; err != nil {
				s.serverError(w, r, err)
				return
			}
			for _, cf := range cfs {
				following[cf.CommunityID] = true
			}
		}
		data.Communities = communityViews(communities, postCounts, memberCounts, following)
	}

	data.Page = s.page(r, "comunidades")
	data.Nav = "comunidades"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "communities", data, status)
}

func (s *Server) handleCommunityCreate(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	desc := strings.TrimSpace(r.FormValue("description"))
	data := CommunitiesData{FormName: name, FormDesc: desc}
	data.FormErr = validateCommunity(name, desc)
	if data.FormErr == "" && slugify(name) == "" {
		data.FormErr = "el nombre necesita letras o números"
	}
	if data.FormErr != "" {
		s.renderCommunities(w, r, data, http.StatusUnprocessableEntity)
		return
	}

	var com models.Community
	err := s.db.Transaction(func(tx *gorm.DB) error {
		slug, err := uniqueSlug(tx, slugify(name))
		if err != nil {
			return err
		}
		com = models.Community{Slug: slug, Name: name, Description: desc, CreatedAt: models.Now()}
		return tx.Create(&com).Error
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/c/"+com.Slug, http.StatusSeeOther)
}

func validateCommunity(name, desc string) string {
	switch {
	case utf8.RuneCountInString(name) < communityNameMin:
		return "el nombre necesita al menos 3 caracteres"
	case utf8.RuneCountInString(name) > communityNameMax:
		return "el nombre supera los 60 caracteres"
	case utf8.RuneCountInString(desc) > communityDescMax:
		return "la descripción supera los 200 caracteres"
	}
	return ""
}

func communityViews(cs []models.Community, postCounts, memberCounts map[uint]int64, following map[uint]bool) []CommunityView {
	views := make([]CommunityView, 0, len(cs))
	for _, c := range cs {
		views = append(views, CommunityView{
			Community: c,
			Posts:     postCounts[c.ID],
			Members:   memberCounts[c.ID],
			Following: following[c.ID],
		})
	}
	return views
}

type activeCommunity struct {
	models.Community
	LastActivity int64
}

// featuredCommunitiesQuery ordena por actividad reciente: el último bump de
// sus posts. Las comunidades sin posts no entran.
func (s *Server) featuredCommunitiesQuery(limit int) *gorm.DB {
	return s.db.Model(&models.Community{}).
		Select("communities.*, MAX(posts.last_comment_at) AS last_activity").
		Joins("JOIN posts ON posts.community_id = communities.id").
		Group("communities.id").
		Order("last_activity DESC, communities.name ASC").
		Limit(limit)
}

func (s *Server) featuredCommunities(limit int) ([]models.Community, error) {
	var rows []activeCommunity
	err := s.featuredCommunitiesQuery(limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]models.Community, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Community)
	}
	return out, nil
}

func (s *Server) recentCommunities(limit int) ([]models.Community, error) {
	var out []models.Community
	err := s.db.Order("created_at DESC, id DESC").Limit(limit).Find(&out).Error
	return out, err
}

// lastPosts trae los últimos posts de todas las comunidades, sin los ocultos.
func (s *Server) lastPosts(uid uint) ([]PostView, error) {
	var posts []models.Post
	q := postsVisibleTo(s.db.Model(&models.Post{}), uid).
		Order("created_at DESC, id DESC").
		Limit(communitiesFeedLimit)
	if err := q.Find(&posts).Error; err != nil {
		return nil, err
	}
	return s.enrich(posts, uid)
}

type commentRow struct {
	ID          uint
	PostID      uint
	AuthorID    uint
	Content     string
	CreatedAt   int64
	PostTitle   string
	PostContent string
	CommunityID *uint
}

// lastCommentsGlobal trae los últimos comentarios de todas las comunidades con el
// contexto mínimo del post (título o preview y comunidad). El CASE evita
// cargar el cuerpo de los posts largos, que ya tienen título.
func (s *Server) lastCommentsGlobal(uid uint) ([]CommentView, error) {
	q := s.db.Model(&models.Comment{}).
		Select("comments.id, comments.post_id, comments.author_id, comments.content, comments.created_at, " +
			"posts.title AS post_title, " +
			"CASE WHEN posts.title = '' THEN posts.content ELSE '' END AS post_content, " +
			"posts.community_id").
		Joins("JOIN posts ON posts.id = comments.post_id").
		Order("comments.created_at DESC, comments.id DESC").
		Limit(communitiesFeedLimit)
	if uid != 0 {
		q = q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
	}
	var rows []commentRow
	if err := q.Scan(&rows).Error; err != nil {
		return nil, err
	}
	authorIDs := make([]uint, 0, len(rows))
	commIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.AuthorID)
		if r.CommunityID != nil {
			commIDs = append(commIDs, *r.CommunityID)
		}
	}
	authors, err := s.authorsByID(authorIDs)
	if err != nil {
		return nil, err
	}
	points, err := s.pointsByUser(authorIDs)
	if err != nil {
		return nil, err
	}
	comms, err := s.communitiesByID(commIDs)
	if err != nil {
		return nil, err
	}
	out := make([]CommentView, 0, len(rows))
	for _, r := range rows {
		title := r.PostTitle
		if title == "" {
			title = preview(r.PostContent, 60)
		}
		v := CommentView{
			ID: r.ID, PostID: r.PostID, PostTitle: title,
			AuthorUsername: authors[r.AuthorID].Username, AuthorPoints: points[r.AuthorID],
			Content: r.Content, CreatedAt: r.CreatedAt,
		}
		if r.CommunityID != nil {
			if c, ok := comms[*r.CommunityID]; ok {
				v.CommunitySlug, v.CommunityName = c.Slug, c.Name
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Server) communitiesByID(ids []uint) (map[uint]models.Community, error) {
	m := make(map[uint]models.Community, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var cs []models.Community
	if err := s.db.Where("id IN ?", ids).Find(&cs).Error; err != nil {
		return nil, err
	}
	for _, c := range cs {
		m[c.ID] = c
	}
	return m, nil
}

func (s *Server) countByCommunity(model any) (map[uint]int64, error) {
	var rows []struct {
		CommunityID uint
		Total       int64
	}
	if err := s.db.Model(model).
		Select("community_id, COUNT(*) AS total").
		Where("community_id IS NOT NULL").
		Group("community_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	m := make(map[uint]int64, len(rows))
	for _, r := range rows {
		m[r.CommunityID] = r.Total
	}
	return m, nil
}
