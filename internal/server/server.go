package server

import (
	"html/template"
	"net/http"
	"strings"
	"sync"

	"gorm.io/gorm"

	"cdc/internal/models"
)

type ctxKey int

const ctxKeyUser ctxKey = iota

type Server struct {
	db           *gorm.DB
	tmpls        map[string]*template.Template
	secret       []byte
	handler      http.Handler
	authLimit    *ipLimiter
	createLimit  *ipLimiter
	searchLimit  *ipLimiter
	messageLimit *ipLimiter
	accountLimit *ipLimiter
	contentLimit *ipLimiter
	actionLimit  *ipLimiter
	trustProxy   bool
	baseURL      string
	// Caché del sitemap por URL base: genera 3 consultas de hasta 5000 filas.
	sitemapMu    sync.Mutex
	sitemapCache map[string]sitemapEntry
}

// Options ajusta el comportamiento del servidor según el deploy.
type Options struct {
	TrustProxy bool   // confiar en X-Forwarded-For (detrás de un proxy propio)
	BaseURL    string // URL pública para robots/sitemap (vacío: se deriva del request)
}

func NewServer(gdb *gorm.DB, secret []byte, opts Options) *Server {
	tmpls, err := newTemplates()
	if err != nil {
		panic(err)
	}
	s := &Server{
		db:           gdb,
		tmpls:        tmpls,
		secret:       secret,
		authLimit:    newIPLimiter(authLimitMax, authLimitWindow),
		createLimit:  newIPLimiter(createLimitMax, createLimitWindow),
		searchLimit:  newIPLimiter(searchLimitMax, searchLimitWindow),
		messageLimit: newIPLimiter(messageLimitMax, messageLimitWindow),
		accountLimit: newIPLimiter(accountLimitMax, accountLimitWindow),
		contentLimit: newIPLimiter(contentLimitMax, contentLimitWindow),
		actionLimit:  newIPLimiter(actionLimitMax, actionLimitWindow),
		trustProxy:   opts.TrustProxy,
		baseURL:      strings.TrimRight(opts.BaseURL, "/"),
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.handleFeed)
	mux.HandleFunc("GET /buscar", s.handleSearch)
	mux.HandleFunc("GET /buscar/sugerencias", s.withSearchRateLimit(s.handleSearchSuggestions))
	mux.HandleFunc("GET /popular", s.handlePopular)
	mux.HandleFunc("GET /tops", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/popular", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /comunidades", s.handleCommunities)
	mux.HandleFunc("POST /comunidades", s.withCreateRateLimit(s.handleCommunityCreate))
	mux.HandleFunc("GET /login", s.handleLoginForm)
	mux.HandleFunc("POST /login", s.withAuthRateLimit(s.handleLogin))
	mux.HandleFunc("GET /register", s.handleRegisterForm)
	mux.HandleFunc("POST /register", s.withAuthRateLimit(s.handleRegister))
	mux.HandleFunc("POST /logout", s.handleLogout)
	mux.HandleFunc("GET /notificaciones", s.handleNotifications)
	mux.HandleFunc("GET /mensajes", s.handleMessages)
	mux.HandleFunc("GET /mensajes/{username}", s.handleConversation)
	mux.HandleFunc("POST /mensajes/{username}", s.withMessageRateLimit(s.handleMessageSend))
	mux.HandleFunc("GET /settings", s.handleSettingsForm)
	mux.HandleFunc("POST /settings", s.handleSettingsSave)
	mux.HandleFunc("POST /settings/historial", s.handleSettingsHistoryClear)
	mux.HandleFunc("POST /settings/perfil", s.handleSettingsProfile)
	mux.HandleFunc("POST /settings/password", s.withAccountRateLimit(s.handleSettingsPassword))
	mux.HandleFunc("POST /settings/sesiones", s.handleSettingsSessionsClose)
	mux.HandleFunc("POST /settings/cuenta", s.withAccountRateLimit(s.handleSettingsDelete))
	mux.HandleFunc("POST /settings/avisos", s.handleSettingsNotifications)
	mux.HandleFunc("POST /settings/privacidad", s.handleSettingsPrivacy)
	mux.HandleFunc("GET /settings/datos", s.handleSettingsExport)
	mux.HandleFunc("POST /posts", s.withContentRateLimit(s.handlePostCreate))
	mux.HandleFunc("GET /posts/{id}", s.handlePost)
	mux.HandleFunc("POST /posts/{id}/vote", s.withActionRateLimit(s.handlePostVote))
	mux.HandleFunc("POST /posts/{id}/save", s.withActionRateLimit(s.handlePostSave))
	mux.HandleFunc("POST /posts/{id}/hide", s.withActionRateLimit(s.handlePostHide))
	mux.HandleFunc("POST /posts/{id}/comments", s.withContentRateLimit(s.handleCommentCreate))
	mux.HandleFunc("GET /posts/{id}/edit", s.handlePostEditForm)
	mux.HandleFunc("POST /posts/{id}/edit", s.withActionRateLimit(s.handlePostEdit))
	mux.HandleFunc("POST /posts/{id}/delete", s.withActionRateLimit(s.handlePostDelete))
	mux.HandleFunc("POST /posts/{id}/report", s.withActionRateLimit(s.handlePostReport))
	mux.HandleFunc("POST /comments/{id}/delete", s.withActionRateLimit(s.handleCommentDelete))
	mux.HandleFunc("POST /comments/{id}/report", s.withActionRateLimit(s.handleCommentReport))
	mux.HandleFunc("GET /moderacion", s.handleModeration)
	mux.HandleFunc("POST /moderacion/reportes/{id}/descartar", s.withActionRateLimit(s.handleReportDiscard))
	mux.HandleFunc("POST /moderacion/reportes/{id}/borrar", s.withActionRateLimit(s.handleReportDeleteContent))
	mux.HandleFunc("POST /comments/{id}/vote", s.withActionRateLimit(s.handleCommentVote))
	mux.HandleFunc("GET /u/{username}", s.handleProfile)
	mux.HandleFunc("POST /u/{username}/follow", s.withActionRateLimit(s.handleUserFollow))
	mux.HandleFunc("POST /u/{username}/block", s.withActionRateLimit(s.handleUserBlock))
	mux.HandleFunc("GET /c/{slug}", s.handleCommunity)
	mux.HandleFunc("POST /c/{slug}/follow", s.withActionRateLimit(s.handleCommunityFollow))
	mux.HandleFunc("GET /avatars/{username}", s.handleAvatar)
	mux.HandleFunc("GET /covers/{id}", s.handleCover)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	s.registerInfoRoutes(mux)
	mux.Handle("GET /static/", s.staticHandler())
	mux.HandleFunc("/", s.notFound)

	s.handler = s.withMiddleware(mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func ctxUser(r *http.Request) *models.User {
	u, _ := r.Context().Value(ctxKeyUser).(*models.User)
	return u
}
