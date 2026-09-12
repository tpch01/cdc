package config

import (
	"log"
	"os"
)

type Config struct {
	Port   string
	DBPath string
	Secret []byte
}

func Load() Config {
	port := envOr("CDC_PORT", "8080")
	dbPath := envOr("CDC_DB_PATH", "data/cdc.db")
	secret := os.Getenv("CDC_SECRET")
	if secret == "" {
		log.Println("AVISO: CDC_SECRET no está definido; usando secreto de desarrollo")
		secret = "dev-only-secret-cambiar-en-produccion"
	}
	return Config{Port: port, DBPath: dbPath, Secret: []byte(secret)}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}