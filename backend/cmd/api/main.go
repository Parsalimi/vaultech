package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"vaultech/internal/auth"
	"vaultech/internal/config"
	"vaultech/internal/database"
	"vaultech/internal/transport/httpserver"
)

func main() {
	if err := run(); err != nil {
		log.Printf("application stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// Migrations are intentionally a separate deployment/development step.
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	pool, err := database.NewPool(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connection ready")
	serverAddr := net.JoinHostPort(cfg.Addr, cfg.Port)
	// Academic capability routes are not mounted until authentication and
	// authorization middleware is available; they remain test-harness ready.
	security := auth.DefaultSecurityConfig(os.Getenv("APP_ENV") == "production")
	authService := auth.NewService(auth.NewPostgresStore(pool), security, nil, auth.NewDeliveryFromEnv())
	srv := httpserver.New(serverAddr, pool, auth.NewHandler(authService).Router())
	listener, err := net.Listen("tcp", serverAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", serverAddr, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Printf("HTTP server listening on %s", serverAddr)
	if err := httpserver.Serve(ctx, srv, listener, httpserver.ShutdownTimeout); err != nil {
		return err
	}

	log.Println("Application shutdown complete")
	return nil
}
