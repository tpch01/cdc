package http

import (
	"log"
	"net/http"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type AuthData struct {
	Page
	Error string
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "login", AuthData{Page: s.page(w, r, "ingresar")}, http.StatusOK)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	var u models.User
	err := s.db.Where("username = ?", username).First(&u).Error
	if err != nil || !auth.VerifyPassword(u.PasswordHash, password) {
		s.render(w, r, "login", AuthData{
			Page:  s.page(w, r, "ingresar"),
			Error: "usuario o contraseña incorrectos",
		}, http.StatusUnprocessableEntity)
		return
	}
	s.setSession(w, u.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleRegisterForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "register", AuthData{Page: s.page(w, r, "registrarse")}, http.StatusOK)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	password2 := r.FormValue("password2")
	page := s.page(w, r, "registrarse")

	if perr := validateRegister(username, password, password2, s.db); perr != "" {
		s.render(w, r, "register", AuthData{Page: page, Error: perr}, http.StatusUnprocessableEntity)
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	u := models.User{Username: username, PasswordHash: hash, CreatedAt: models.Now()}
	if err := s.db.Create(&u).Error; err != nil {
		msg := "no se pudo crear el usuario"
		if strings.Contains(err.Error(), "UNIQUE") {
			msg = "ese usuario ya existe"
		}
		s.render(w, r, "register", AuthData{Page: page, Error: msg}, http.StatusUnprocessableEntity)
		return
	}
	log.Printf("usuario registrado: %s", username)
	s.setSession(w, u.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: "", Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) setSession(w http.ResponseWriter, userID uint) {
	token, err := auth.SignSession(s.secret, userID, auth.SessionTTL)
	if err != nil {
		log.Printf("error firmando sesión: %v", err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: int(auth.SessionTTL.Seconds()),
	})
}

func validateRegister(username, password, password2 string, gdb *gorm.DB) string {
	if !usernameRe.MatchString(username) {
		return "el usuario debe tener 3-20 caracteres: minúsculas, números y _"
	}
	if len(password) < 8 {
		return "la contraseña debe tener al menos 8 caracteres"
	}
	if password != password2 {
		return "las contraseñas no coinciden"
	}
	var count int64
	gdb.Model(&models.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return "ese usuario ya existe"
	}
	return ""
}