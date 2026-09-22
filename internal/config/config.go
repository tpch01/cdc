package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Port       string
	DBPath     string
	Secret     []byte
	Dev        bool
	TrustProxy bool
	BaseURL    string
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
	return Config{
		Port:       port,
		DBPath:     dbPath,
		Secret:     []byte(secret),
		Dev:        dev,
		TrustProxy: os.Getenv("CDC_TRUST_PROXY") == "1",
		BaseURL:    os.Getenv("CDC_BASE_URL"),
	}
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
