package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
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
	if err := run(); err != nil {
		log.Fatalf("cdc: %v", err)
	}
}

func run() error {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	gdb, err := db.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("base de datos: %w", err)
	}
	// El cierre corre también en los caminos de error; con el patrón de
	// log.Fatalf en main los defers no se ejecutan.
	defer func() {
		if err := db.Close(gdb); err != nil {
			log.Printf("cerrar base de datos: %v", err)
		}
	}()
	if cfg.Dev {
		if err := db.Seed(gdb); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	// CDC_ADMIN es la fuente de verdad de los roles: se sincroniza al arrancar.
	if err := db.SyncAdmins(gdb, cfg.Admins); err != nil {
		return fmt.Errorf("admins: %w", err)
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
	// El bind se hace antes del primer log: con el puerto ocupado no hay que
	// anunciar un servidor que no está escuchando.
	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return fmt.Errorf("escuchar en :%s: %w", cfg.Port, err)
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	log.Printf("cdc escuchando en http://localhost:%s", cfg.Port)

	select {
	case <-ctx.Done():
		log.Println("apagando servidor…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			// Si el drenaje no termina a tiempo, se cierran las conexiones
			// antes de que el defer cierre la base: si no, los requests en
			// vuelo verían "database is closed".
			log.Printf("shutdown: %v; cerrando conexiones", err)
			_ = srv.Close()
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			return fmt.Errorf("servidor: %w", err)
		}
	}

	log.Println("chau")
	return nil
}
