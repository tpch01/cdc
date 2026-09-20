package config

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"ok", Config{Port: "8080", DBPath: "data/cdc.db", Secret: []byte("x")}, false},
		{"puerto no numérico", Config{Port: "http", DBPath: "data/cdc.db", Secret: []byte("x")}, true},
		{"puerto fuera de rango", Config{Port: "70000", DBPath: "data/cdc.db", Secret: []byte("x")}, true},
		{"puerto cero", Config{Port: "0", DBPath: "data/cdc.db", Secret: []byte("x")}, true},
		{"db path vacío", Config{Port: "8080", DBPath: "", Secret: []byte("x")}, true},
		{"secret vacío", Config{Port: "8080", DBPath: "data/cdc.db", Secret: nil}, true},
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
