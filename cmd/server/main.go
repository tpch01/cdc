package main

import (
	"context"
	"errors"
	"log"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cdc/internal/config"
	"cdc/internal/db"
	"cdc/internal/server"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}
	gdb, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("base de datos: %v", err)
	}
	if cfg.Dev {
		if err := db.Seed(gdb); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &stdhttp.Server{
		Addr: ":" + cfg.Port,
		Handler: server.NewServer(gdb, cfg.Secret, server.Options{
			TrustProxy: cfg.TrustProxy,
			BaseURL:    cfg.BaseURL,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	log.Printf("cdc escuchando en http://localhost:%s", cfg.Port)

	select {
	case <-ctx.Done():
		log.Println("apagando servidor…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			log.Fatalf("servidor: %v", err)
		}
	}

	if err := db.Close(gdb); err != nil {
		log.Printf("cerrar base de datos: %v", err)
	}
	log.Println("chau")
}
