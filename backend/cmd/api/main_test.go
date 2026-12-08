package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

type fakeDatabasePinger struct {
	err   error
	calls int
}

func (f *fakeDatabasePinger) Ping(context.Context) error {
	f.calls++
	return f.err
}

const testDatabaseURL = "postgres://vaultech:secret@localhost:5432/vaultech?sslmode=disable"

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("ADDR", "")
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", testDatabaseURL)

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned an error: %v", err)
	}

	if config.addr != defaultAddr || config.port != defaultPort {
		t.Fatalf("got %s:%s, want %s:%s", config.addr, config.port, defaultAddr, defaultPort)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	t.Setenv("ADDR", "0.0.0.0")
	t.Setenv("PORT", "9000")
	t.Setenv("DATABASE_URL", testDatabaseURL)

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned an error: %v", err)
	}

	if config.addr != "0.0.0.0" || config.port != "9000" {
		t.Fatalf("got %s:%s, want 0.0.0.0:9000", config.addr, config.port)
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		dbURL   string
		port    string
		wantErr string
	}{
		{name: "missing database URL", port: defaultPort, wantErr: "DATABASE_URL is required"},
		{name: "invalid database URL", dbURL: "not-a-database-url", port: defaultPort, wantErr: "DATABASE_URL is invalid"},
		{name: "invalid port", dbURL: testDatabaseURL, port: "70000", wantErr: "PORT must be an integer between 1 and 65535"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDR", defaultAddr)
			t.Setenv("PORT", tt.port)
			t.Setenv("DATABASE_URL", tt.dbURL)

			_, err := loadConfig()
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	// creates an HTTP requests in Memory, it doesn't send anything over the network.
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	// Creates a fake ResponseWriter that records your handler writes
	rec := httptest.NewRecorder()

	// Executes your handler using the fake request and recorder.
	// healthHandler(rec, req)

	mux := newRouter(nil)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestContentTypeHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	mux := newRouter(nil)
	mux.ServeHTTP(rec, req)

	contentType := rec.Result().Header.Get("Content-Type")

	if contentType != "application/json" {
		t.Errorf("Got Content-Type %q, want %q", contentType, "application/json")
	}
}

func TestVerifyStatusHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	mux := newRouter(nil)
	mux.ServeHTTP(rec, req)

	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if body.Status != "ok" {
		t.Errorf("Got JSON status %q, want %q", body.Status, "ok")
	}
}

func TestHealthMethodAllowed(t *testing.T) {
	tests := []struct {
		name   string
		method string
		want   int
	}{
		{
			name:   "POST",
			method: http.MethodPost,
			want:   http.StatusMethodNotAllowed,
		},
		{
			name:   "DELETE",
			method: http.MethodDelete,
			want:   http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/healthz", nil)
			rec := httptest.NewRecorder()

			mux := newRouter(nil)
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestHealthHeadHasNoBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodHead, "/healthz", nil)
	rec := httptest.NewRecorder()

	mux := newRouter(nil)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("got response body %q, want empty body", rec.Body.String())
	}
}

func TestUnknownHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()

	mux := newRouter(nil)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestReadinessHandlerReturnsReadyWhenDatabaseIsAvailable(t *testing.T) {
	db := &fakeDatabasePinger{}
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	newRouter(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if db.calls != 1 {
		t.Fatalf("got %d database pings, want 1", db.calls)
	}

	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if body.Status != "ready" {
		t.Fatalf("got status %q, want ready", body.Status)
	}
}

func TestReadinessHandlerReturnsUnavailableWhenDatabaseIsDown(t *testing.T) {
	db := &fakeDatabasePinger{err: errors.New("database unavailable")}
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	newRouter(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if db.calls != 1 {
		t.Fatalf("got %d database pings, want 1", db.calls)
	}
}

func TestHTTPServerHasBoundedTimeouts(t *testing.T) {
	srv := newHTTPServer("127.0.0.1:0", nil)

	if srv.ReadHeaderTimeout != readHeaderTimeout {
		t.Fatalf("got read-header timeout %s, want %s", srv.ReadHeaderTimeout, readHeaderTimeout)
	}
	if srv.WriteTimeout != writeTimeout {
		t.Fatalf("got write timeout %s, want %s", srv.WriteTimeout, writeTimeout)
	}
	if srv.IdleTimeout != idleTimeout {
		t.Fatalf("got idle timeout %s, want %s", srv.IdleTimeout, idleTimeout)
	}
}

func TestServeHTTPDrainsRequestsAndRejectsNewConnections(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-releaseRequest
		_, _ = io.WriteString(w, "completed")
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(context.Background())
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- serveHTTP(ctx, srv, listener, time.Second)
	}()

	requestDone := make(chan error, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			requestDone <- err
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err == nil && string(body) != "completed" {
			err = errors.New("unexpected response body")
		}
		requestDone <- err
	}()

	select {
	case <-requestStarted:
	case <-time.After(time.Second):
		t.Fatal("slow request did not start")
	}

	cancel()
	if err := waitForConnectionRefused(listener.Addr().String()); err != nil {
		t.Fatal(err)
	}
	close(releaseRequest)

	if err := <-requestDone; err != nil {
		t.Fatalf("in-flight request failed during grace period: %v", err)
	}
	if err := <-serveDone; err != nil {
		t.Fatalf("serveHTTP returned an error: %v", err)
	}
}

func TestServeHTTPForceClosesStuckRequests(t *testing.T) {
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-releaseRequest
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(context.Background())
	serveDone := make(chan error, 1)
	go func() {
		serveDone <- serveHTTP(ctx, srv, listener, 25*time.Millisecond)
	}()

	requestDone := make(chan error, 1)
	go func() {
		_, err := http.Get("http://" + listener.Addr().String())
		requestDone <- err
	}()
	select {
	case <-requestStarted:
	case <-time.After(time.Second):
		t.Fatal("stuck request did not start")
	}

	cancel()
	if err := <-serveDone; err != nil {
		t.Fatalf("serveHTTP returned an error: %v", err)
	}
	close(releaseRequest)
	if err := <-requestDone; err == nil {
		t.Fatal("stuck request unexpectedly completed successfully")
	}
}

func TestServeHTTPHandlesTerminationSignals(t *testing.T) {
	for _, signalValue := range []os.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signalValue.String(), func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("listen: %v", err)
			}
			defer listener.Close()

			ctx, stop := signal.NotifyContext(context.Background(), signalValue)
			defer stop()
			srv := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})}
			serveDone := make(chan error, 1)
			go func() {
				serveDone <- serveHTTP(ctx, srv, listener, time.Second)
			}()

			if err := syscall.Kill(os.Getpid(), signalValue.(syscall.Signal)); err != nil {
				t.Fatalf("send %s: %v", signalValue, err)
			}
			select {
			case err := <-serveDone:
				if err != nil {
					t.Fatalf("serveHTTP returned an error: %v", err)
				}
			case <-time.After(time.Second):
				t.Fatalf("server did not stop after %s", signalValue)
			}
		})
	}
}

func waitForConnectionRefused(address string) error {
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", address, 25*time.Millisecond)
		if err != nil {
			return nil
		}
		_ = conn.Close()
		time.Sleep(10 * time.Millisecond)
	}
	return errors.New("new connection was accepted after shutdown began")
}
