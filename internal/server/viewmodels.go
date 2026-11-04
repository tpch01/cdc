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

// Prefs son las preferencias de presentación y lectura del dispositivo,
// guardadas en cookies (ADR-27): funcionan sin sesión y no tocan la BD.
type Prefs struct {
	Densidad  string // comoda | compacta
	Ancho     string // fijo | fluido
	Fuente    string // 12 | 13 | 15
	Links     bool   // subrayar links
	Imagenes  bool   // mostrar portadas y avatares
	Rails     bool   // mostrar los rails del tablón
	Historial bool   // mostrar "último visitado"
	Tab       string // tab inicial del feed
	Cita      bool   // precargar >>123 al responder
	PerPage   int    // posts por página
}

type Page struct {
	Title       string
	User        *models.User
	CSRF        string
	Query       string
	Description string
	OGType      string
	Nav         string
	// NoIndex pide a los buscadores que no indexen la página (perfil privado).
	NoIndex   bool
	ThemeMode string
	Palette   string
	Prefs     Prefs
	// Layout elige el esqueleto de base.html: tablón (rail tuyo + contenido +
	// rail del sitio), documento (columna centrada, sin rails) o auth (login,
	// registro y errores, que traen su propio aside).
	Layout string
	Sidebar
}

// SettingsData es el panel de ajustes: presentación (cookies) y, con sesión,
// cuenta, avisos y privacidad.
type SettingsData struct {
	Page
	Tab            string
	Tabs           []TabLink
	PaletteGroups  []PaletteGroup
	PerPageOptions []int
	FeedTabs       []string
	// Bio es la bio enviada (vuelve al formulario si hay error).
	Bio         string
	ProfileErr  string
	PasswordErr string
	DeleteErr   string
	// UserPrefs son las preferencias de cuenta (avisos y privacidad).
	UserPrefs models.UserPrefs
	// Blocked son los usuarios que bloqueé (se pueden desbloquear desde acá).
	Blocked []models.User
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
	// EditedAt aplana el puntero del modelo (0 = nunca editado) para que el
	// template pueda formatearlo.
	EditedAt int64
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
	UnreadNotes    int64
	UnreadMessages int64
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
	AuthorID       uint
	Content        string
	Points         int
	CreatedAt      int64
	AuthorUsername string
	AuthorPoints   int64
	MyVote         int
	Children       []*CommentNode
}

// PostEditData es la página de edición de un post; con el borrador y los
// errores del 422. La zona de borrado pide escribir "borrar" para confirmar.
type PostEditData struct {
	Page
	Post      PostView
	Title     string
	Content   string
	Err       string
	DeleteErr string
}

// commentDraft conserva el comentario rechazado cuando el POST falla: el
// detalle vuelve con el error, el padre y el texto tipeado (422).
type commentDraft struct {
	Err      string
	ParentID uint
	Content  string
}

type PostData struct {
	Page
	Post         PostView
	CommentCount int64
	// CommentsShown es cuántos comentarios entraron en la ventana del detalle:
	// si es menor que CommentCount, el hilo se recortó (ADR-30).
	CommentsShown int64
	Tree          []*CommentNode
	ParentID      uint
	Quote         string
	CommentErr    string
}

type AuthData struct {
	Page
	Stats Stats
	Error string
	// Next es el destino interno al que volver después de entrar (?next=).
	Next string
}

type SearchData struct {
	Page
	TooShort bool
	// Tab es "posts" o "usuarios"; UserTotal es el total de usuarios que
	// matchean (la tab de posts muestra los primeros 10 como pista).
	Tab        string
	UserTotal  int64
	Users      []models.User
	Posts      []PostView
	Pagination Pagination
}

// SearchSuggestion alimenta el dropdown del buscador del header.
type SearchSuggestion struct {
	Query string
	Users []models.User
	Posts []SuggestPost
}

type SuggestPost struct {
	ID    uint
	Title string
}

type CommunityView struct {
	models.Community
	Posts        int64
	Members      int64
	Following    bool
	WeeklyVisits int64
}

type CommunitiesData struct {
	Page
	Tab         string
	Total       int64
	Communities []CommunityView
	Pagination  Pagination
	FormName    string
	FormDesc    string
	FormErr     string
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

// composerDraft conserva lo tipeado en el composer cuando la publicación
// falla: en el 422 el usuario no pierde kind, título ni contenido.
type composerDraft struct {
	Err     string
	Kind    string
	Title   string
	Content string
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
	Composer        composerDraft
}

type ProfileStats struct {
	Posts     int64
	Comments  int64
	Followers int64
	Following int64
}

// TabLink es una pestaña de navegación: la usan el perfil y /popular.
type TabLink struct {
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
	Tabs       []TabLink
	ActiveTab  string
	Posts      []PostView
	Comments   []ProfileComment
	Pagination Pagination
	IsSelf     bool
	Following  bool
	Blocked    bool
}

type NotificationView struct {
	ID            uint
	ActorUsername string
	ActorPoints   int64
	Text          string
	Target        string
	URL           string
	CreatedAt     int64
}

type ConversationView struct {
	PeerUsername string
	PeerPoints   int64
	LastBody     string
	Unread       int64
}

type MessagesData struct {
	Page
	Items      []ConversationView
	Pagination Pagination
}

type MessageView struct {
	ID        uint
	FromMe    bool
	Body      string
	CreatedAt int64
}

// messageDraft conserva el mensaje rechazado: la conversación vuelve con el
// error y el texto tipeado (422).
type messageDraft struct {
	Err     string
	Content string
}

type ConversationData struct {
	Page
	Peer       string
	PeerPoints int64
	Items      []MessageView
	Pagination Pagination
	// CanSend es false cuando la política del destinatario bloquea el mensaje;
	// SendNote explica el motivo y reemplaza al composer.
	CanSend  bool
	SendNote string
	// Draft y SendErr devuelven el mensaje rechazado a la conversación.
	Draft   string
	SendErr string
}

// ReportView es una fila de la cola de moderación.
type ReportView struct {
	ID               uint
	ReporterUsername string
	Reason           string
	CreatedAt        int64
	TargetKind       string
	TargetPreview    string
	TargetURL        string
}

type ModerationData struct {
	Page
	Items      []ReportView
	Pagination Pagination
}

type NotificationsData struct {
	Page
	Items      []NotificationView
	Pagination Pagination
}

type PopularData struct {
	Page
	Tab        string
	Tabs       []TabLink
	Posts      []PostView
	Pagination Pagination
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

type blockButtonData struct {
	Username string
	Me       bool
	IsSelf   bool
	Blocked  bool
	CSRF     string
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
