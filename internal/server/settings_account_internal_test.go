package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

func TestRotateSessionRejectsStaleVersion(t *testing.T) {
	db := dbtest.OpenTest(t)
	s := NewServer(db, []byte("test-secret"), Options{})
	user := models.User{Username: "lectora", PasswordHash: "hash-original"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/settings/sesiones", nil)
	first := httptest.NewRecorder()
	s.rotateSession(first, req, &user, map[string]any{})
	if first.Code != http.StatusSeeOther {
		t.Fatalf("rotar sesión: status=%d", first.Code)
	}

	stale := httptest.NewRecorder()
	s.rotateSession(stale, req, &user, map[string]any{"password_hash": "hash-obsoleto"})
	if stale.Code != http.StatusConflict || stale.Header().Get("Set-Cookie") != "" {
		t.Fatalf("una versión obsoleta debe devolver 409 sin firmar cookies, status=%d", stale.Code)
	}
	var stored models.User
	if err := db.First(&stored, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.PasswordHash != user.PasswordHash || stored.SessionVersion != user.SessionVersion+1 {
		t.Fatal("la escritura obsoleta no debe cambiar la contraseña ni la versión")
	}
}
