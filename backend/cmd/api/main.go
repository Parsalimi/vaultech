package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Read .env
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env loaded, using process environment only")
	}

	addr := os.Getenv("ADDR")
	port := os.Getenv("PORT")

	// Initialize database
	pool, err := newDatabasePool()
	if err != nil {
		log.Fatalf("Database initialization FAILED: %v", err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connection SUCCESFUL")

	// Create the Server Address
	if addr != "" {
		addr = "localhost"
	}

	if port != "" {
		port = "8000"
	}

	serverAddr := net.JoinHostPort(addr, port)

	// Configure HTTP Server
	srv := &http.Server{
		Addr:    serverAddr,
		Handler: newRouter(),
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
		log.Printf("HTTP server listening on :%s\n", port)
		serverErr <- srv.ListenAndServe()
	}()

	// Main go routine waits for shutdown or server failure
	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped: %v", err)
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

func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler)
	return mux
}

func newDatabasePool() (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return pool, nil
}

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rsp := healthResponse{Status: "ok"}

	if err := json.NewEncoder(w).Encode(rsp); err != nil {
		log.Print(err)
	}
}
