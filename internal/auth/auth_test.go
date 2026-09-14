package auth

import (
	"testing"
	"time"
)

func TestPasswordRoundtrip(t *testing.T) {
	h, err := HashPassword("supersecreto")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(h, "supersecreto") {
		t.Fatal("debería verificar la contraseña correcta")
	}
	if VerifyPassword(h, "incorrecta") {
		t.Fatal("no debería verificar una contraseña distinta")
	}
	if VerifyPassword("hash inválido", "x") {
		t.Fatal("no debería aceptar hashes inválidos")
	}
}

func TestSessionSignVerify(t *testing.T) {
	secret := []byte("test-secret")
	token, err := SignSession(secret, 42, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := VerifySession(secret, token)
	if !ok || s.UserID != 42 {
		t.Fatalf("sesión inválida: %+v ok=%v", s, ok)
	}
}

func TestSessionTamperDetected(t *testing.T) {
	secret := []byte("test-secret")
	token, _ := SignSession(secret, 42, time.Hour)
	tampered := token[:len(token)-3] + "abc"
	if _, ok := VerifySession(secret, tampered); ok {
		t.Fatal("un token manipulado no debería verificar")
	}
	if _, ok := VerifySession([]byte("otro-secret"), token); ok {
		t.Fatal("un secreto distinto no debería verificar")
	}
}

func TestSessionExpired(t *testing.T) {
	secret := []byte("test-secret")
	token, err := SignSession(secret, 1, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := VerifySession(secret, token); ok {
		t.Fatal("una sesión vencida no debería verificar")
	}
}

func TestCSRF(t *testing.T) {
	secret := []byte("test-secret")
	if !ValidCSRF(secret, 7, CSRFToken(secret, 7)) {
		t.Fatal("token válido debería pasar")
	}
	if ValidCSRF(secret, 7, CSRFToken(secret, 8)) {
		t.Fatal("token de otro usuario no debería pasar")
	}
	if ValidCSRF(secret, 7, "basura") {
		t.Fatal("basura no debería pasar")
	}
}
