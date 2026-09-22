package server

import "cdc/internal/models"

// Layouts de base.html. Toda página elige uno; el default de los handlers es
// el tablón (rails + contenido), y los documentos y la autenticación se
// marcan explícitamente.
const (
	layoutTablon    = "tablon"
	layoutDocumento = "documento"
	layoutAuth      = "auth"
)

type Page struct {
	Title       string
	User        *models.User
	CSRF        string
	Query       string
	Description string
	OGType      string
	Nav         string
	ThemeMode   string
	Palette     string
	Palettes    []string
	// Layout elige el esqueleto de base.html: tablón (rail tuyo + contenido +
	// rail del sitio), documento (columna centrada, sin rails) o auth (login,
	// registro y errores, que traen su propio aside).
	Layout string
	Sidebar
}

type PostView struct {
	models.Post
	AuthorUsername string
	AuthorPoints   int64
	CommunitySlug  string
	CommunityName  string
	CommentCount   int64
	MyVote         int
	Saved          bool
	Hidden         bool
}

type Stats struct {
	Members  int64
	Posts    int64
	Comments int64
	Online   int64
}

type UserWithPoints struct {
	models.User
	Points int64
}

type VisitedPost struct {
	ID    uint
	Title string
}

type Sidebar struct {
	MePoints       int64
	FollowingUsers []models.User
	MyCommunities  []models.Community
	Suggestions    []models.User
	SiteStats      Stats
	TopUsers       []UserWithPoints
	TopCommunities []CommunityView
	LastVisited    []VisitedPost
}

type FeedData struct {
	Page
	Tab        string
	Posts      []PostView
	Pagination Pagination
}

type CommentNode struct {
	ID             uint
	ParentID       *uint
	Content        string
	Points         int
	CreatedAt      int64
	AuthorUsername string
	AuthorPoints   int64
	MyVote         int
	Children       []*CommentNode
}

type PostData struct {
	Page
	Post         PostView
	CommentCount int64
	Tree         []*CommentNode
	ParentID     uint
	Quote        string
}

type AuthData struct {
	Page
	Stats Stats
	Error string
}

type SearchData struct {
	Page
	TooShort   bool
	Users      []models.User
	Posts      []PostView
	Pagination Pagination
}

type CommunityView struct {
	models.Community
	Posts     int64
	Members   int64
	Following bool
}

type CommentView struct {
	ID             uint
	PostID         uint
	PostTitle      string
	CommunitySlug  string
	CommunityName  string
	AuthorUsername string
	AuthorPoints   int64
	Content        string
	CreatedAt      int64
}

type CommunitiesData struct {
	Page
	Tab               string
	Communities       []CommunityView
	Featured          []CommunityView
	RecentCommunities []CommunityView
	LastPosts         []PostView
	LastComments      []CommentView
	FormName          string
	FormDesc          string
	FormErr           string
}

type CommentPreview struct {
	ID             uint
	AuthorUsername string
	Content        string
}

type CommunityPost struct {
	PostView
	LastComments []CommentPreview
}

type CommunityData struct {
	Page
	Community       *models.Community
	Total           int64
	Members         int64
	Following       bool
	View            string
	Posts           []CommunityPost
	Pagination      Pagination
	TopContributors []UserWithPoints
	ComposerErr     string
}

type ProfileStats struct {
	Posts     int64
	Comments  int64
	Followers int64
	Following int64
}

type ProfileTab struct {
	Key    string
	Label  string
	URL    string
	Active bool
}

type ProfileComment struct {
	ID            uint
	PostID        uint
	Content       string
	Points        int
	CreatedAt     int64
	PostTitle     string
	PostKind      models.PostKind
	PostContent   string
	CommunitySlug string
	CommunityName string
}

type ProfileData struct {
	Page
	Profile    *models.User
	Points     int64
	Stats      ProfileStats
	Tabs       []ProfileTab
	ActiveTab  string
	Posts      []PostView
	Comments   []ProfileComment
	Pagination Pagination
	IsSelf     bool
	Following  bool
}

type TopsPost struct {
	PostView
	Score int64
}

type TopsSaved struct {
	PostView
	Saves int64
}

type CommunityRank struct {
	models.Community
	Posts int64
}

type PeriodTab struct {
	Key    string
	Label  string
	URL    string
	Active bool
}

type TopsData struct {
	Page
	Period      string
	Periods     []PeriodTab
	Posts       []TopsPost
	Saved       []TopsSaved
	Communities []CommunityRank
	Users       []UserWithPoints
}

type ErrorData struct {
	Page
	Code    int
	Message string
}

// Datos tipados de los partials de acción (votos, seguir, guardar/ocultar):
// un campo mal escrito falla al compilar en vez de al renderizar.
type postVoteData struct {
	Post voteView
	CSRF string
	Me   bool
}

type commentVoteData struct {
	Comment voteView
	CSRF    string
	Me      bool
}

type followButtonData struct {
	Username  string
	Me        bool
	IsSelf    bool
	Following bool
	CSRF      string
}

type followCommunityData struct {
	Slug      string
	Me        bool
	Following bool
	CSRF      string
}

type postSaveData struct {
	PostID uint
	Saved  bool
}

type postHideData struct {
	PostID uint
	Hidden bool
}
