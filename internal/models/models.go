package models

import "time"

type User struct {
	ID             uint   `gorm:"primaryKey"`
	Username       string `gorm:"uniqueIndex;not null;size:20"`
	PasswordHash   string `gorm:"not null"`
	Bio            string `gorm:"not null;default:''"`
	SessionVersion int64  `gorm:"not null;default:0"`
	LastSeen       int64  `gorm:"not null;default:0"`
	CreatedAt      int64  `gorm:"not null"`
	// IsAdmin lo define CDC_ADMIN al arrancar (ADR-33): puede borrar
	// contenido ajeno y ver la cola de reportes.
	IsAdmin bool `gorm:"not null;default:false"`
}

type Community struct {
	ID          uint   `gorm:"primaryKey"`
	Slug        string `gorm:"uniqueIndex;not null;size:40"`
	Name        string `gorm:"not null;size:60"`
	Description string `gorm:"not null;default:''"`
	CreatedAt   int64  `gorm:"not null"`
}

// CommunityVisit acumula visitas por comunidad y día: es un contador agregado
// (no guarda quién visitó) para el "popular" de /comunidades.
type CommunityVisit struct {
	CommunityID uint   `gorm:"primaryKey"`
	Day         string `gorm:"primaryKey;size:10"`
	Visits      int64  `gorm:"not null;default:0"`
}

// PostKind distingue posts cortos (sin título) de largos (título + cuerpo).
type PostKind string

const (
	KindShort PostKind = "short"
	KindLong  PostKind = "long"
)

type Post struct {
	ID            uint     `gorm:"primaryKey"`
	AuthorID      uint     `gorm:"not null"`
	Kind          PostKind `gorm:"not null;size:5;check:kind_chk,kind IN ('short','long')"`
	Title         string   `gorm:"size:120"`
	Content       string   `gorm:"not null"`
	CommunityID   *uint
	Points        int   `gorm:"not null;default:0"`
	LastCommentAt int64 `gorm:"not null;default:0"`
	CreatedAt     int64 `gorm:"not null"`
	// EditedAt es la última edición del autor; nil si nunca se editó.
	EditedAt *int64
}

type Vote struct {
	PostID    uint  `gorm:"primaryKey"`
	UserID    uint  `gorm:"primaryKey"`
	Value     int   `gorm:"not null;check:value_chk,value IN (-1,1)"`
	CreatedAt int64 `gorm:"not null"`
}

type Follow struct {
	FollowerID uint  `gorm:"primaryKey;check:self_chk,follower_id <> followee_id"`
	FolloweeID uint  `gorm:"primaryKey"`
	CreatedAt  int64 `gorm:"not null"`
}

type CommunityFollow struct {
	UserID      uint  `gorm:"primaryKey"`
	CommunityID uint  `gorm:"primaryKey"`
	CreatedAt   int64 `gorm:"not null"`
}

type Comment struct {
	ID        uint `gorm:"primaryKey"`
	PostID    uint `gorm:"not null"`
	AuthorID  uint `gorm:"not null"`
	ParentID  *uint
	Content   string `gorm:"not null;check:content_len,length(content) <= 1000"`
	Points    int    `gorm:"not null;default:0"`
	CreatedAt int64  `gorm:"not null"`
}

type CommentVote struct {
	CommentID uint  `gorm:"primaryKey"`
	UserID    uint  `gorm:"primaryKey"`
	Value     int   `gorm:"not null;check:comment_value_chk,value IN (-1,1)"`
	CreatedAt int64 `gorm:"not null"`
}

type SavedPost struct {
	UserID    uint  `gorm:"primaryKey"`
	PostID    uint  `gorm:"primaryKey"`
	CreatedAt int64 `gorm:"not null"`
}

// Message es un mensaje privado entre dos usuarios.
type Message struct {
	ID        uint   `gorm:"primaryKey"`
	FromID    uint   `gorm:"not null"`
	ToID      uint   `gorm:"not null"`
	Body      string `gorm:"not null"`
	CreatedAt int64  `gorm:"not null"`
	ReadAt    *int64
}

// NotificationKind distingue el motivo del aviso.
type NotificationKind string

const (
	NotifyPostVote    NotificationKind = "post_vote"
	NotifyCommentVote NotificationKind = "comment_vote"
	NotifyComment     NotificationKind = "comment"
	NotifyReply       NotificationKind = "reply"
	NotifyFollow      NotificationKind = "follow"
)

// Notification es un aviso para el autor de un post/comentario o para un
// usuario seguido; nunca se genera para uno mismo.
type Notification struct {
	ID        uint             `gorm:"primaryKey"`
	UserID    uint             `gorm:"not null"`
	ActorID   uint             `gorm:"not null"`
	Kind      NotificationKind `gorm:"not null;size:20"`
	PostID    *uint
	CommentID *uint
	CreatedAt int64 `gorm:"not null"`
	ReadAt    *int64
}

// Report es un reporte de un post o un comentario (uno de los dos es no nulo)
// para la cola de moderación. ResolvedAt nil = pendiente.
type Report struct {
	ID         uint `gorm:"primaryKey"`
	ReporterID uint `gorm:"not null"`
	PostID     *uint
	CommentID  *uint
	Reason     string `gorm:"not null;size:200"`
	CreatedAt  int64  `gorm:"not null"`
	ResolvedAt *int64
	ResolvedBy *uint
}

type HiddenPost struct {
	UserID    uint  `gorm:"primaryKey"`
	PostID    uint  `gorm:"primaryKey"`
	CreatedAt int64 `gorm:"not null"`
}

// Block es un bloqueo entre usuarios (ADR-29). Es dirigido en la fila pero de
// efecto mutuo: ni el que bloquea ve al bloqueado ni al revés. La PK cubre las
// consultas "a quién bloqueé"; idx_blocks_blocked cubre "quién me bloqueó".
type Block struct {
	BlockerID uint  `gorm:"primaryKey;check:block_self_chk,blocker_id <> blocked_id"`
	BlockedID uint  `gorm:"primaryKey"`
	CreatedAt int64 `gorm:"not null"`
}

// WhoCanMessage limita quién puede iniciar una conversación con el usuario.
const (
	MsgTodos    = "todos"    // cualquiera con sesión
	MsgSeguidos = "seguidos" // solo a quienes el usuario sigue
	MsgNadie    = "nadie"
)

// UserPrefs son las preferencias de cuenta que siguen al usuario (ADR-27):
// avisos por tipo, quién puede mandarle mensajes y privacidad. No se crea fila
// al registrarse: sin fila rigen los defaults de la aplicación
// (defaultUserPrefs), por eso las columnas no llevan DEFAULT en el esquema.
type UserPrefs struct {
	UserID            uint   `gorm:"primaryKey"`
	NotifyPostVote    bool   `gorm:"not null"`
	NotifyCommentVote bool   `gorm:"not null"`
	NotifyComment     bool   `gorm:"not null"`
	NotifyReply       bool   `gorm:"not null"`
	NotifyFollow      bool   `gorm:"not null"`
	WhoCanMessage     string `gorm:"not null;size:10;check:who_can_message_chk,who_can_message IN ('todos','seguidos','nadie')"`
	ProfileNoindex    bool   `gorm:"not null"`
	HideOnline        bool   `gorm:"not null"`
}

// Notifies dice si el usuario quiere recibir este tipo de aviso.
func (p UserPrefs) Notifies(kind NotificationKind) bool {
	switch kind {
	case NotifyPostVote:
		return p.NotifyPostVote
	case NotifyCommentVote:
		return p.NotifyCommentVote
	case NotifyComment:
		return p.NotifyComment
	case NotifyReply:
		return p.NotifyReply
	case NotifyFollow:
		return p.NotifyFollow
	}
	return true
}

func Now() int64 { return time.Now().Unix() }
