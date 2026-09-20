package server

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

func (s *Server) authData(r *http.Request, title string) (AuthData, error) {
	stats, err := s.loadStats()
	if err != nil {
		return AuthData{}, err
	}
	p := s.page(r, title)
	p.HideSidebar = true
	return AuthData{Page: p, Stats: stats}, nil
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	data, err := s.authData(r, "ingresar")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "login", data, http.StatusOK)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	var u models.User
	err := s.db.Where("username = ?", username).First(&u).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		s.renderInvalidLogin(w, r)
		return
	case err != nil:
		s.serverError(w, r, err)
		return
	}
	if !auth.VerifyPassword(u.PasswordHash, password) {
		s.renderInvalidLogin(w, r)
		return
	}
	s.setSession(w, r, u.ID)
	http.Redirect(
		w, r,
		"/",
		http.StatusSeeOther,
	)
}

func (s *Server) renderInvalidLogin(w http.ResponseWriter, r *http.Request) {
	data, err := s.authData(r, "ingresar")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Error = "usuario o contraseña incorrectos"
	s.render(w, r, "login", data, http.StatusUnprocessableEntity)
}

func (s *Server) handleRegisterForm(w http.ResponseWriter, r *http.Request) {
	data, err := s.authData(r, "registrarse")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "register", data, http.StatusOK)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	password2 := r.FormValue("password2")
	data, err := s.authData(r, "registrarse")
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if perr := validateRegister(username, password, password2, s.db); perr != "" {
		data.Error = perr
		s.render(w, r, "register", data, http.StatusUnprocessableEntity)
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	u := models.User{Username: username, PasswordHash: hash, CreatedAt: models.Now()}
	if err := s.db.Create(&u).Error; err != nil {
		log.Printf("registrar %s: %v", username, err)
		msg := "no se pudo crear el usuario"
		if strings.Contains(err.Error(), "UNIQUE") {
			msg = "ese usuario ya existe"
		}
		data.Error = msg
		s.render(w, r, "register", data, http.StatusUnprocessableEntity)
		return
	}
	log.Printf("usuario registrado: %s", username)
	s.setSession(w, r, u.ID)
	http.Redirect(
		w, r,
		"/",
		http.StatusSeeOther,
	)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: "", Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	http.Redirect(
		w, r,
		"/",
		http.StatusSeeOther,
	)
}

func (s *Server) setSession(w http.ResponseWriter, r *http.Request, userID uint) {
	token, err := auth.SignSession(s.secret, userID, auth.SessionTTL)
	if err != nil {
		log.Printf("error firmando sesión: %v", err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: isHTTPS(r),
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
