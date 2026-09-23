package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// adminUserRe valida los nombres de CDC_ADMIN (el username del sitio).
var adminUserRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type Config struct {
	Port       string
	DBPath     string
	Secret     []byte
	Dev        bool
	TrustProxy bool
	BaseURL    string
	// Admins son los usuarios con moderación; en dev el seed crea "admin".
	Admins []string
}

func Load() Config {
	port := envOr("CDC_PORT", "8080")
	dbPath := envOr("CDC_DB_PATH", "data/cdc.db")
	dev := os.Getenv("CDC_DEV") == "1"
	secret := os.Getenv("CDC_SECRET")
	if secret == "" && dev {
		log.Println("AVISO: CDC_DEV activo; usando secreto de desarrollo")
		secret = devSecretFallback
	}
	admins := parseAdmins(os.Getenv("CDC_ADMIN"))
	if len(admins) == 0 && dev {
		// En dev el seed crea la cuenta "admin": moderación a mano para probar.
		admins = []string{"admin"}
	}
	return Config{
		Port:       port,
		DBPath:     dbPath,
		Secret:     []byte(secret),
		Dev:        dev,
		TrustProxy: os.Getenv("CDC_TRUST_PROXY") == "1",
		BaseURL:    os.Getenv("CDC_BASE_URL"),
		Admins:     admins,
	}
}

// parseAdmins normaliza la lista de CDC_ADMIN (separada por comas): minúsculas,
// sin repetidos y sin nombres inválidos.
func parseAdmins(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			continue
		}
		if !adminUserRe.MatchString(name) {
			log.Printf("AVISO: CDC_ADMIN ignora %q: no es un usuario válido", name)
			continue
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// devSecretFallback es un secreto público, forjable: solo debe usarse con CDC_DEV=1.
const devSecretFallback = "dev-only-secret-cambiar-en-produccion"

// minSecretLen es el mínimo de CDC_SECRET: con menos, la firma de sesiones y
// CSRF es forzable por fuerza bruta.
const minSecretLen = 16

func (c Config) Validate() error {
	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("CDC_PORT inválido: %q", c.Port)
	}
	if c.DBPath == "" {
		return fmt.Errorf("CDC_DB_PATH no puede estar vacío")
	}
	if len(c.Secret) < minSecretLen {
		return fmt.Errorf("CDC_SECRET debe tener al menos %d caracteres", minSecretLen)
	}
	if c.BaseURL != "" {
		u, err := url.Parse(c.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("CDC_BASE_URL inválida: %q (se espera http(s)://host)", c.BaseURL)
		}
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
