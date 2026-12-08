package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	CookieName = "cdc_session"
	SessionTTL = 30 * 24 * time.Hour
)

const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16

	// Topes de verificación: un hash corrupto o manipulado no debe reservar
	// memoria desmedida ni colgar el request (argon2.IDKey no valida keyLen y
	// acepta m hasta uint32).
	maxArgonMemory  = 256 * 1024 // KiB: 256 MiB, 4× los parámetros de hash
	maxArgonTime    = 10
	maxArgonThreads = 16
	minKeyLen       = 16
	maxKeyLen       = 64
	minSaltLen      = 8
)

// semArgon limita la concurrencia de argon2: cada operación reserva
// argonMemory (64 MiB), así que un flood de logins/registros concurrentes
// no puede agotar la memoria del proceso.
var semArgon = make(chan struct{}, 4)

func HashPassword(password string) (string, error) {
	semArgon <- struct{}{}
	defer func() { <-semArgon }()
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

func VerifyPassword(encoded, password string) bool {
	semArgon <- struct{}{}
	defer func() { <-semArgon }()
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "argon2id" {
		return false
	}
	var m, t, p uint64
	if _, err := fmt.Sscanf(parts[1], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	// argon2.IDKey paniquea con parámetros fuera de rango o de tamaño
	// inválido: un hash corrupto debe devolver false, no tumbar el request.
	if t < 1 || t > maxArgonTime ||
		p < 1 || p > maxArgonThreads ||
		m < 8*p || m > maxArgonMemory {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) < minSaltLen || len(salt) > maxKeyLen {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	// La longitud derivada decide el largo del hash esperado: sin clave no
	// hay nada que comparar (y blake2b.New(0) paniquea).
	if err != nil || len(want) < minKeyLen || len(want) > maxKeyLen {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, uint32(t), uint32(m), uint8(p), uint32(len(want)))
	return hmac.Equal(got, want)
}

type Session struct {
	UserID  uint
	Version int64
	Expires int64
}

func SignSession(secret []byte, userID uint, version int64, ttl time.Duration) (string, error) {
	raw, err := json.Marshal(Session{UserID: userID, Version: version, Expires: time.Now().Add(ttl).Unix()})
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmacSHA256(secret, []byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac), nil
}

func VerifySession(secret []byte, token string) (Session, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Session{}, false
	}
	want := base64.RawURLEncoding.EncodeToString(hmacSHA256(secret, []byte(parts[0])))
	if !hmac.Equal([]byte(want), []byte(parts[1])) {
		return Session{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Session{}, false
	}
	var s Session
	if err := json.Unmarshal(raw, &s); err != nil {
		return Session{}, false
	}
	if s.Expires < time.Now().Unix() {
		return Session{}, false
	}
	return s, true
}

func CSRFToken(secret []byte, userID uint) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(userID))
	return hex.EncodeToString(hmacSHA256(secret, buf[:]))
}

// AnonymousCSRFToken vincula el formulario al nonce del navegador.
func AnonymousCSRFToken(secret []byte, nonce string) string {
	return hex.EncodeToString(hmacSHA256(secret, []byte("csrf:anonymous:"+nonce)))
}

func ValidCSRF(secret []byte, userID uint, token string) bool {
	return hmac.Equal([]byte(CSRFToken(secret, userID)), []byte(token))
}

func hmacSHA256(secret []byte, data []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write(data)
	return m.Sum(nil)
}
