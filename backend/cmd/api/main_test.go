package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
