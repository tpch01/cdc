package server

import "cdc/internal/models"

type Page struct {
	Title       string
	User        *models.User
	CSRF        string
	Query       string
	Description string
	OGType      string
	Nav         string
	Theme       string
	Tema        string
	Temas       []string
	Sidebar
	HideSidebar bool
}

type FeedPost struct {
	models.Post
	AuthorUsername string
	AuthorKarma    int64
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
	Karma int64
}

type RecentView struct {
	ID    uint
	Title string
}

type Sidebar struct {
	MeKarma        int64
	FollowingUsers []models.User
	MyCommunities  []models.Community
	Suggestions    []models.User
	Stats          Stats
	TopUsers       []UserWithPoints
	Boards         []CommunityView
	Recent         []RecentView
}

type FeedData struct {
	Page
	Tab        string
	Posts      []FeedPost
	Pagination Pagination
}

type CommentView struct {
	ID             uint
	ParentID       *uint
	Content        string
	Points         int
	CreatedAt      int64
	AuthorUsername string
	AuthorKarma    int64
	MyVote         int
	Children       []*CommentView
}

type PostData struct {
	Page
	Post         FeedPost
	CommentCount int64
	Tree         []*CommentView
	ReplyTo      uint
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
	Posts      []FeedPost
	Pagination Pagination
}

type CommunityView struct {
	models.Community
	Posts     int64
	Members   int64
	Following bool
}

type ReplyView struct {
	ID             uint
	PostID         uint
	PostTitle      string
	CommunitySlug  string
	CommunityName  string
	AuthorUsername string
	Content        string
	CreatedAt      int64
}

type CommunitiesData struct {
	Page
	Communities       []CommunityView
	Featured          []CommunityView
	RecentCommunities []CommunityView
	LastTopics        []FeedPost
	LastReplies       []ReplyView
	CreateName        string
	CreateDesc        string
	CreateErr         string
}

type CommentPreview struct {
	ID             uint
	AuthorUsername string
	Content        string
}

type ThreadView struct {
	FeedPost
	LastReplies []CommentPreview
}

type CommunityData struct {
	Page
	Community       *models.Community
	Total           int64
	Members         int64
	Following       bool
	Vista           string
	Threads         []ThreadView
	Pagination      Pagination
	TopContributors []UserWithPoints
	PostErr         string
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
	Karma      int64
	Stats      ProfileStats
	Tabs       []ProfileTab
	ActiveTab  string
	Posts      []FeedPost
	Comments   []ProfileComment
	Pagination Pagination
	IsSelf     bool
	Following  bool
}

type TopsPost struct {
	FeedPost
	Score int64
}

type TopsFavorite struct {
	FeedPost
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
	Periodo    string
	Periodos   []PeriodTab
	Posts      []TopsPost
	Favorites  []TopsFavorite
	Categories []CommunityRank
	Users      []UserWithPoints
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

type saveButtonData struct {
	PostID uint
	Saved  bool
}

type hideButtonData struct {
	PostID uint
	Hidden bool
}
