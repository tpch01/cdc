package server

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// dummyPasswordHash es un argon2id válido de una contraseña descartada: iguala
// el costo de VerifyPassword cuando el usuario no existe (anti enumeración).
const dummyPasswordHash = "argon2id$m=65536,t=3,p=4$hq3p25WytLZ39DhJYPsBpg$albGiHNHNmarhdUma19THATnXIM76AARCprNnM1hAdw"

func (s *Server) authData(r *http.Request, title string) (AuthData, error) {
	stats, err := s.loadStats()
	if err != nil {
		return AuthData{}, err
	}
	// El layout auth no renderiza el rail del usuario: barePage evita sus
	// queries (y el redirect de una sesión ya logueada no las necesita).
	p := s.barePage(r, title)
	p.Layout = layoutAuth
	return AuthData{Page: p, Stats: stats, Next: nextOf(r)}, nil
}

// nextOf lee el destino de ?next= (o del campo del formulario que se
// re-renderiza) y lo valida.
func nextOf(r *http.Request) string {
	v := r.URL.Query().Get("next")
	if v == "" {
		v = r.FormValue("next")
	}
	return safeNext(v)
}

// safeNext acepta solo rutas internas: un destino externo o protocol-relative
// convertiría el login en un open redirect.
func safeNext(v string) string {
	if v == "" || !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") ||
		strings.Contains(v, `\`) {
		return ""
	}
	return v
}

// loginRedirect manda al login conservando el destino para volver después.
func loginRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
}

// redirectAfterLogin resuelve el destino del PRG: el ?next= validado o la home.
func redirectAfterLogin(w http.ResponseWriter, r *http.Request) {
	if next := nextOf(r); next != "" {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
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
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.serverError(w, r, err)
			return
		}
		// Con usuario inexistente se verifica contra un hash dummy: así el
		// tiempo de respuesta no revela si el username existe.
		u.PasswordHash = dummyPasswordHash
	}
	if !auth.VerifyPassword(u.PasswordHash, password) {
		s.renderLoginError(w, r)
		return
	}
	if err := s.setSession(w, r, u.ID, u.SessionVersion); err != nil {
		s.serverError(w, r, err)
		return
	}
	redirectAfterLogin(w, r)
}

func (s *Server) renderLoginError(w http.ResponseWriter, r *http.Request) {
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

	perr, err := validateRegister(username, password, password2, s.db)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if perr != "" {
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
		// La carrera entre el chequeo previo y el INSERT la resuelve el índice
		// único: gorm.ErrDuplicatedKey no depende del texto del driver.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			data.Error = "ese usuario ya existe"
			s.render(w, r, "register", data, http.StatusUnprocessableEntity)
			return
		}
		log.Printf("registrar %s: %v", username, err)
		data.Error = "no se pudo crear el usuario"
		s.render(w, r, "register", data, http.StatusUnprocessableEntity)
		return
	}
	log.Printf("usuario registrado: %s", username)
	if err := s.setSession(w, r, u.ID, u.SessionVersion); err != nil {
		s.serverError(w, r, err)
		return
	}
	redirectAfterLogin(w, r)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w)
	http.Redirect(
		w, r,
		"/",
		http.StatusSeeOther,
	)
}

// clearSession borra la cookie de sesión (logout y borrado de cuenta).
func (s *Server) clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: "", Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

// setSession firma y emite la cookie. Un error no puede pasar en silencio: el
// usuario creería que entró y quedaría sin sesión.
func (s *Server) setSession(w http.ResponseWriter, r *http.Request, userID uint, version int64) error {
	token, err := auth.SignSession(s.secret, userID, version, auth.SessionTTL)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.isHTTPS(r),
		MaxAge: int(auth.SessionTTL.Seconds()),
	})
	return nil
}

func validateRegister(username, password, password2 string, gdb *gorm.DB) (string, error) {
	if !usernameRe.MatchString(username) {
		return "el usuario debe tener 3-20 caracteres: minúsculas, números y _", nil
	}
	// En runas, como el cambio de contraseña: medir en bytes deja pasar
	// "contraseñas" de 4 caracteres multibyte.
	if len([]rune(password)) < 8 {
		return "la contraseña debe tener al menos 8 caracteres", nil
	}
	if password != password2 {
		return "las contraseñas no coinciden", nil
	}
	var count int64
	if err := gdb.Model(&models.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return "", err
	}
	if count > 0 {
		return "ese usuario ya existe", nil
	}
	return "", nil
}
