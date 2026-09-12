package main

import (
	"log"
	stdhttp "net/http"

	"cdc/internal/config"
	"cdc/internal/db"
	apphttp "cdc/internal/http"
)

func main() {
	cfg := config.Load()
	gdb, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("base de datos: %v", err)
	}
	if err := db.Seed(gdb); err != nil {
		log.Fatalf("seed: %v", err)
	}
	addr := ":" + cfg.Port
	log.Printf("cdc escuchando en http://localhost%s", addr)
	if err := stdhttp.ListenAndServe(addr, apphttp.NewServer(gdb, cfg.Secret)); err != nil {
		log.Fatal(err)
	}
}