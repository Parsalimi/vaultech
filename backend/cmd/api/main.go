package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// The root run script starts the binary from the repository root, where .env
	// lives. Existing process environment variables take precedence.
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to load .env: %v", err)
	}

	config, err := loadConfig()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	// Initialize database
	pool, err := newDatabasePool(config.databaseURL)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connection ready")

	// Create the Server Address
	serverAddr := net.JoinHostPort(config.addr, config.port)

	// Configure HTTP Server
	srv := &http.Server{
		Addr:    serverAddr,
		Handler: newRouter(pool),
	}

	// Listen for termination signal
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP Server concurently
	serverErr := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on %s\n", serverAddr)
		serverErr <- srv.ListenAndServe()
	}()

	// Main go routine waits for shutdown or server failure
	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped: %v", err)
			pool.Close()
			os.Exit(1)
		}
		return
	}

	stop()

	// Gracefully stop HTTP Server
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	log.Println("Graceful shutdown started")

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
		if closeErr := srv.Close(); closeErr != nil {
			log.Printf("Force close failed: %v", closeErr)
		}
	}

	if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("HTTP server error: %v", err)
	}

	log.Println("Application shutdown complete")
}

const (
	defaultAddr = "localhost"
	defaultPort = "8000"
)

type appConfig struct {
	addr        string
	port        string
	databaseURL string
}

func loadConfig() (appConfig, error) {
	config := appConfig{
		addr:        strings.TrimSpace(os.Getenv("ADDR")),
		port:        strings.TrimSpace(os.Getenv("PORT")),
		databaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}

	if config.addr == "" {
		config.addr = defaultAddr
	}
	if config.port == "" {
		config.port = defaultPort
	}
	if config.databaseURL == "" {
		return appConfig{}, errors.New("DATABASE_URL is required")
	}

	port, err := strconv.Atoi(config.port)
	if err != nil || port < 1 || port > 65535 {
		return appConfig{}, errors.New("PORT must be an integer between 1 and 65535")
	}

	if _, err := pgxpool.ParseConfig(config.databaseURL); err != nil {
		return appConfig{}, errors.New("DATABASE_URL is invalid")
	}

	return config, nil
}

type databasePinger interface {
	Ping(context.Context) error
}

func newRouter(pool databasePinger) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /readyz", readinessHandler(pool))
	return mux
}

func newDatabasePool(databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("DATABASE_URL is invalid")
	}

	config.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return pool, nil
}

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodHead {
		return
	}

	rsp := healthResponse{Status: "ok"}

	if err := json.NewEncoder(w).Encode(rsp); err != nil {
		log.Print(err)
	}
}

func readinessHandler(pool databasePinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if pool == nil {
			writeReadinessResponse(w, r, http.StatusServiceUnavailable)
			return
		}

		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			writeReadinessResponse(w, r, http.StatusServiceUnavailable)
			return
		}

		writeReadinessResponse(w, r, http.StatusOK)
	}
}

func writeReadinessResponse(w http.ResponseWriter, r *http.Request, status int) {
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}

	response := healthResponse{Status: "ready"}
	if status != http.StatusOK {
		response.Status = "not ready"
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Print(err)
	}
}
