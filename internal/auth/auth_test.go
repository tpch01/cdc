package auth

import (
	"encoding/base64"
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

func TestVerifyPasswordRejectsBadParams(t *testing.T) {
	// argon2.IDKey paniquea con parámetros fuera de rango (t>=1, p>=1,
	// m>=8*p): un hash corrupto debe devolver false, no paniquear.
	for _, encoded := range []string{
		"argon2id$m=65536,t=0,p=4$c2FsdA$c2FsdA",
		"argon2id$m=1,t=1,p=4$c2FsdA$c2FsdA",
		"argon2id$m=65536,t=3,p=0$c2FsdA$c2FsdA",
	} {
		if VerifyPassword(encoded, "x") {
			t.Fatalf("hash con parámetros inválidos %q no debería verificar", encoded)
		}
	}
}

func TestVerifyPasswordRejectsCorruptHashes(t *testing.T) {
	// Hashes con formato válido pero parámetros o longitudes corruptas: la
	// verificación debe devolver false sin paniquear ni reservar 4 TiB.
	salt := base64.RawStdEncoding.EncodeToString([]byte("0123456789abcdef"))
	shortSalt := base64.RawStdEncoding.EncodeToString([]byte("1234"))
	longSalt := base64.RawStdEncoding.EncodeToString(make([]byte, 72))
	key := base64.RawStdEncoding.EncodeToString(make([]byte, argonKeyLen))
	shortKey := base64.RawStdEncoding.EncodeToString([]byte("clave"))
	longKey := base64.RawStdEncoding.EncodeToString(make([]byte, 65))

	for _, encoded := range []string{
		"argon2id$m=65536,t=3,p=4$" + salt + "$",            // clave vacía
		"argon2id$m=4294967295,t=3,p=4$" + salt + "$" + key, // memoria desmedida
		"argon2id$m=65536,t=100,p=4$" + salt + "$" + key,    // tiempo desmedido
		"argon2id$m=65536,t=3,p=4$" + shortSalt + "$" + key, // sal corta
		"argon2id$m=65536,t=3,p=4$" + longSalt + "$" + key,  // sal larga
		"argon2id$m=65536,t=3,p=4$" + salt + "$" + shortKey, // clave corta
		"argon2id$m=65536,t=3,p=4$" + salt + "$" + longKey,  // clave larga
	} {
		if VerifyPassword(encoded, "x") {
			t.Fatalf("hash corrupto %q no debería verificar", encoded)
		}
	}
}

func TestSessionSignVerify(t *testing.T) {
	secret := []byte("test-secret")
	token, err := SignSession(secret, 42, 0, time.Hour)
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
	token, _ := SignSession(secret, 42, 0, time.Hour)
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
	token, err := SignSession(secret, 1, 0, -time.Minute)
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
