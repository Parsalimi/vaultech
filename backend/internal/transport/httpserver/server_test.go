package httpserver

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestNewConfiguresBoundedTimeouts(t *testing.T) {
	srv := New("127.0.0.1:0", nil)
	if srv.ReadHeaderTimeout != ReadHeaderTimeout || srv.WriteTimeout != WriteTimeout || srv.IdleTimeout != IdleTimeout {
		t.Fatalf("unexpected server timeouts: read=%s write=%s idle=%s", srv.ReadHeaderTimeout, srv.WriteTimeout, srv.IdleTimeout)
	}
}

func TestServeGracefullyDrainsInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "complete")
	})}
	listener := listenTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	serveDone := make(chan error, 1)
	go func() { serveDone <- Serve(ctx, srv, listener, time.Second) }()

	requestDone := make(chan error, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			requestDone <- err
			return
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err == nil && string(body) != "complete" {
			err = errors.New("unexpected response body")
		}
		requestDone <- err
	}()
	<-started

	cancel()
	close(release)
	if err := <-requestDone; err != nil {
		t.Fatalf("in-flight request failed: %v", err)
	}
	if err := <-serveDone; err != nil {
		t.Fatalf("Serve returned an error: %v", err)
	}
}

func TestServeForceClosesStuckRequestAfterGracePeriod(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(started)
		<-release
	})}
	listener := listenTest(t)

	ctx, cancel := context.WithCancel(context.Background())
	serveDone := make(chan error, 1)
	go func() { serveDone <- Serve(ctx, srv, listener, 25*time.Millisecond) }()
	requestDone := make(chan error, 1)
	go func() {
		_, err := http.Get("http://" + listener.Addr().String())
		requestDone <- err
	}()
	<-started

	cancel()
	if err := <-serveDone; err != nil {
		t.Fatalf("Serve returned an error: %v", err)
	}
	close(release)
	if err := <-requestDone; err == nil {
		t.Fatal("stuck request unexpectedly succeeded")
	}
}

func listenTest(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}
