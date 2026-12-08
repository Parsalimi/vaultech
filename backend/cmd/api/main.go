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

const (
	defaultAddr = "localhost"
	defaultPort = "8000"

	shutdownTimeout   = 10 * time.Second
	readHeaderTimeout = 5 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Printf("application stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// The root run script starts the binary from the repository root, where .env
	// lives. Existing process environment variables take precedence.
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	config, err := loadConfig()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	// Initialize database
	pool, err := newDatabasePool(config.databaseURL)
	if err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connection ready")

	// Create the Server Address
	serverAddr := net.JoinHostPort(config.addr, config.port)

	// Configure HTTP Server
	srv := newHTTPServer(serverAddr, pool)
	listener, err := net.Listen("tcp", serverAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", serverAddr, err)
	}

	// Listen for termination signal
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Printf("HTTP server listening on %s\n", serverAddr)
	if err := serveHTTP(ctx, srv, listener, shutdownTimeout); err != nil {
		return err
	}

	log.Println("Application shutdown complete")
	return nil
}

func serveHTTP(ctx context.Context, srv *http.Server, listener net.Listener, gracePeriod time.Duration) error {
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Serve(listener)
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = srv.Close()
			return fmt.Errorf("HTTP server stopped: %w", err)
		}
		return nil

	case <-ctx.Done():
		log.Println("Shutdown signal received")
		log.Println("Graceful shutdown started")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), gracePeriod)
		shutdownErr := srv.Shutdown(shutdownCtx)
		cancel()

		if shutdownErr != nil {
			log.Printf("Graceful shutdown failed: %v", shutdownErr)
			if closeErr := srv.Close(); closeErr != nil {
				log.Printf("Force close failed: %v", closeErr)
			}
		}

		if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server error during shutdown: %w", err)
		}
		return nil
	}
}

func newHTTPServer(serverAddr string, pool databasePinger) *http.Server {
	return &http.Server{
		Addr:              serverAddr,
		Handler:           newRouter(pool),
		ReadHeaderTimeout: readHeaderTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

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
