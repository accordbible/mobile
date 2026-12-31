package mobileapp

import (
	"net/http"
	"testing"
)

func TestServerIsAliveAndRestartListener(t *testing.T) {
	srv, err := StartServer(t.TempDir(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartServer failed: %v", err)
	}
	defer srv.Stop()

	if !srv.IsAlive() {
		t.Fatalf("expected server to be alive immediately after start")
	}

	// Simulate iOS reclaiming the TCP listening socket during background suspension.
	srv.mu.Lock()
	_ = srv.ln.Close()
	srv.mu.Unlock()

	if srv.IsAlive() {
		t.Fatalf("expected IsAlive() to return false after listener closed")
	}

	nextURL, err := srv.RestartListener()
	if err != nil {
		t.Fatalf("RestartListener failed: %v", err)
	}
	if nextURL == "" {
		t.Fatalf("expected non-empty BaseURL after RestartListener")
	}
	if !srv.IsAlive() {
		t.Fatalf("expected server to be alive after RestartListener")
	}

	resp, err := http.Get(nextURL + "/health")
	if err != nil {
		t.Fatalf("GET /health after RestartListener failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from /health, got %d", resp.StatusCode)
	}
}
