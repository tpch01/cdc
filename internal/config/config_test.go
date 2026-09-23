package config

import (
	"slices"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"ok", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234")}, false},
		{"ok con base url", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234"), BaseURL: "https://cdc.example"}, false},
		{"puerto no numérico", Config{Port: "http", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234")}, true},
		{"puerto fuera de rango", Config{Port: "70000", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234")}, true},
		{"puerto cero", Config{Port: "0", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234")}, true},
		{"db path vacío", Config{Port: "8080", DBPath: "", Secret: []byte("secreto-de-prueba-1234")}, true},
		{"secret vacío", Config{Port: "8080", DBPath: "data/cdc.db", Secret: nil}, true},
		{"secret corto", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("corto")}, true},
		{"base url sin esquema", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234"), BaseURL: "cdc.example"}, true},
		{"base url con esquema raro", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("secreto-de-prueba-1234"), BaseURL: "ftp://cdc.example"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("CDC_PORT", "")
	t.Setenv("CDC_DB_PATH", "")
	t.Setenv("CDC_SECRET", "")
	t.Setenv("CDC_DEV", "1")
	cfg := Load()
	if cfg.Port != "8080" || cfg.DBPath != "data/cdc.db" || len(cfg.Secret) == 0 {
		t.Fatalf("defaults inesperados: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("los defaults deberían validar: %v", err)
	}
}

func TestParseAdmins(t *testing.T) {
	got := parseAdmins(" Ana, beto ,ana,, inválido!,carlos")
	want := []string{"ana", "beto", "carlos"}
	if !slices.Equal(got, want) {
		t.Fatalf("parseAdmins = %v, se esperaba %v", got, want)
	}
	if got := parseAdmins(""); got != nil {
		t.Fatalf("sin CDC_ADMIN no debería haber admins, hay %v", got)
	}
}

// En dev el seed crea "admin": se usa como moderador por defecto.
func TestLoadDevDefaultAdmin(t *testing.T) {
	t.Setenv("CDC_SECRET", "secreto-de-prueba-1234")
	t.Setenv("CDC_DEV", "1")
	t.Setenv("CDC_ADMIN", "")
	cfg := Load()
	if !slices.Equal(cfg.Admins, []string{"admin"}) {
		t.Fatalf("en dev el admin por defecto debería ser admin, es %v", cfg.Admins)
	}

	t.Setenv("CDC_DEV", "")
	cfg = Load()
	if len(cfg.Admins) != 0 {
		t.Fatalf("fuera de dev no hay admin por defecto, es %v", cfg.Admins)
	}
}

func TestLoadRequiresSecret(t *testing.T) {
	t.Setenv("CDC_SECRET", "")
	t.Setenv("CDC_DEV", "")
	cfg := Load()
	if err := cfg.Validate(); err == nil {
		t.Fatal("sin CDC_SECRET ni CDC_DEV la config debería fallar")
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("CDC_PORT", "9090")
	t.Setenv("CDC_DB_PATH", "/tmp/x.db")
	t.Setenv("CDC_SECRET", "secreto-de-prueba")
	cfg := Load()
	if cfg.Port != "9090" || cfg.DBPath != "/tmp/x.db" || string(cfg.Secret) != "secreto-de-prueba" {
		t.Fatalf("config inesperada: %+v", cfg)
	}
}

func TestLoadFlags(t *testing.T) {
	t.Setenv("CDC_SECRET", "x")
	t.Setenv("CDC_DEV", "1")
	t.Setenv("CDC_TRUST_PROXY", "1")
	t.Setenv("CDC_BASE_URL", "https://cdc.example")
	cfg := Load()
	if !cfg.Dev || !cfg.TrustProxy || cfg.BaseURL != "https://cdc.example" {
		t.Fatalf("CDC_DEV, CDC_TRUST_PROXY y CDC_BASE_URL deberían quedar activos: %+v", cfg)
	}

	t.Setenv("CDC_DEV", "")
	t.Setenv("CDC_TRUST_PROXY", "")
	t.Setenv("CDC_BASE_URL", "")
	if cfg := Load(); cfg.Dev || cfg.TrustProxy || cfg.BaseURL != "" {
		t.Fatalf("sin las env vars los flags deberían quedar apagados: %+v", cfg)
	}
}
