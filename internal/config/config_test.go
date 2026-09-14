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
		err := tc.cfg.Validate()
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", tc.name, err, tc.wantErr)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("CDC_PORT", "")
	t.Setenv("CDC_DB_PATH", "")
	t.Setenv("CDC_SECRET", "")
	cfg := Load()
	if cfg.Port != "8080" || cfg.DBPath != "data/cdc.db" || len(cfg.Secret) == 0 {
		t.Fatalf("defaults inesperados: %+v", cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("los defaults deberían validar: %v", err)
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
