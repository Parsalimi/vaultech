package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"vaultech/internal/httpapi"
)

const (
	ShutdownTimeout   = 10 * time.Second
	ReadHeaderTimeout = 5 * time.Second
	WriteTimeout      = 10 * time.Second
	IdleTimeout       = 60 * time.Second
)

func New(addr string, pool httpapi.Pinger) *http.Server {
	router := httpapi.NewRouter()
	router.HandleGET("/healthz", http.HandlerFunc(httpapi.HealthHandler))
	router.HandleGET("/readyz", httpapi.ReadinessHandler(pool))

	return &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: ReadHeaderTimeout,
		WriteTimeout:      WriteTimeout,
		IdleTimeout:       IdleTimeout,
	}
}

func Serve(ctx context.Context, srv *http.Server, listener net.Listener, gracePeriod time.Duration) error {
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
