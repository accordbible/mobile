package mobilecore

import (
	"os"
	"path/filepath"
	"sync"

	mobileapp "github.com/accordbible/mobile/go"
)

var (
	mu     sync.Mutex
	server *mobileapp.Server
)

// StartServer starts the embedded AccordBible Go HTTP + WebSocket engine on 127.0.0.1
// using baseDir (e.g. /storage/emulated/0/Documents/accordbible on Android or
// app Documents/accordbible on iOS) and returns the base URL (e.g. http://127.0.0.1:54321).
func StartServer(baseDir string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if server != nil {
		if server.IsAlive() {
			return server.BaseURL, nil
		}
		if url, err := server.RestartListener(); err == nil {
			return url, nil
		}
		server.Stop()
		server = nil
	}
	// Android/iOS sandboxes do not set TMPDIR, causing os.TempDir() to fall back
	// to /tmp or /data/local/tmp which are not writable by Play Store apps.
	if baseDir != "" {
		tmpDir := filepath.Join(baseDir, ".tmp")
		if err := os.MkdirAll(tmpDir, 0o755); err == nil {
			_ = os.Setenv("TMPDIR", tmpDir)
		}
	}
	srv, err := mobileapp.StartServer(baseDir, "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	server = srv
	return srv.BaseURL, nil
}

// StopServer cleanly shuts down the embedded Go server and closes SQLite pools.
func StopServer() {
	mu.Lock()
	defer mu.Unlock()
	if server != nil {
		server.Stop()
		server = nil
	}
}

// AcceptDeepLink forwards an incoming accordbible:// URL from Android/iOS into the running engine.
func AcceptDeepLink(rawURL string) {
	mu.Lock()
	s := server
	mu.Unlock()
	if s != nil && s.App != nil {
		s.App.AcceptDeepLink(rawURL)
	}
}
