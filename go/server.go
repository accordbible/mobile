package mobileapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/accordbible/mobile/go/internal/db"

	"github.com/gorilla/websocket"
)

type Server struct {
	mu      sync.Mutex
	App     *App
	BaseURL string
	ln      net.Listener
	srv     *http.Server
}

var blockedRPCMethods = map[string]bool{
	"StartupWithBaseDir": true,
	"Shutdown":           true,
	"SubscribeEvents":    true,
	"SetMediaBaseURL":    true,
}

func StartServer(baseDir string, addr string) (*Server, error) {
	if strings.TrimSpace(addr) == "" {
		addr = "127.0.0.1:0"
	}
	app := NewAppWithBaseDir(baseDir)
	app.StartupWithBaseDir(context.Background(), baseDir)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	baseURL := fmt.Sprintf("http://%s", ln.Addr().String())
	app.SetMediaBaseURL(baseURL)

	s := &Server{
		App:     app,
		BaseURL: baseURL,
		ln:      ln,
	}
	s.srv = &http.Server{
		Handler: s.routes(),
	}
	go func() {
		_ = s.srv.Serve(ln)
	}()
	return s, nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.ln = nil
	s.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
	}
	if s.App != nil {
		s.App.Shutdown(context.Background())
	}
}

// IsAlive checks whether the embedded loopback TCP listener still accepts connections.
// On iOS/iPadOS, suspending the app in the background can cause the OS to reclaim
// listening sockets while the process stays resident in memory.
func (s *Server) IsAlive() bool {
	s.mu.Lock()
	ln := s.ln
	s.mu.Unlock()
	if ln == nil {
		return false
	}
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), 150*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// RestartListener binds a fresh loopback TCP listener on the existing App instance
// (preserving SQLite pools, caches, and event subscribers) and returns the new BaseURL.
func (s *Server) RestartListener() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		_ = s.srv.Close()
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	baseURL := fmt.Sprintf("http://%s", ln.Addr().String())
	s.ln = ln
	s.BaseURL = baseURL
	if s.App != nil {
		s.App.SetMediaBaseURL(baseURL)
	}
	srv := &http.Server{
		Handler: s.routes(),
	}
	s.srv = srv
	go func() {
		_ = srv.Serve(ln)
	}()
	return baseURL, nil
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// routes serves the internal loopback HTTP/WebSocket bridge used by the mobile WebView
// (Mobilecore). Remote AI agents are served separately by github.com/accordbible/agents.
func (s *Server) routes() http.Handler {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	return withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case p == "/health":
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":           true,
				"userDir":      s.App.cfg.UserDir,
				"dataDir":      s.App.cfg.DataDir,
				"mediaBaseURL": s.BaseURL,
			})
		case p == "/events":
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			var writeMu sync.Mutex
			unsub := s.App.SubscribeEvents(func(name string, args ...any) {
				payload, err := json.Marshal(map[string]any{
					"event": name,
					"args":  args,
				})
				if err != nil {
					return
				}
				writeMu.Lock()
				_ = conn.WriteMessage(websocket.TextMessage, payload)
				writeMu.Unlock()
			})
			defer unsub()
			defer conn.Close()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					break
				}
			}
		case strings.HasPrefix(p, "/rpc/"):
			s.handleRPC(w, r, strings.TrimPrefix(p, "/rpc/"))
		case strings.HasPrefix(p, "/exports/"):
			rel := filepath.Base(strings.TrimPrefix(p, "/exports/"))
			if rel == "" || rel == "." || rel == ".." {
				http.NotFound(w, r)
				return
			}
			fp := filepath.Join(s.App.exportsDir(), rel)
			if _, err := os.Stat(fp); err == nil {
				w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rel))
				http.ServeFile(w, r, fp)
				return
			}
			http.NotFound(w, r)
		case p == "/api/data":
			s.handleAPIData(w, r)
		case s.serveMedia(w, r, p):
			return
		case s.serveStaticUI(w, r, p):
			return
		default:
			http.NotFound(w, r)
		}
	}))
}

func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request, methodName string) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if methodName == "" || blockedRPCMethods[methodName] {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown method: " + methodName})
		return
	}
	m := reflect.ValueOf(s.App).MethodByName(methodName)
	if !m.IsValid() {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown method: " + methodName})
		return
	}

	var rawArgs []json.RawMessage
	var envelope struct {
		Args []json.RawMessage `json:"args"`
	}
	dec := json.NewDecoder(r.Body)
	var body json.RawMessage
	if err := dec.Decode(&body); err == nil && len(body) > 0 {
		trimmed := strings.TrimSpace(string(body))
		if strings.HasPrefix(trimmed, "[") {
			_ = json.Unmarshal(body, &rawArgs)
		} else if strings.HasPrefix(trimmed, "{") {
			_ = json.Unmarshal(body, &envelope)
			rawArgs = envelope.Args
		}
	}

	mt := m.Type()
	numIn := mt.NumIn()
	in := make([]reflect.Value, numIn)
	for i := 0; i < numIn; i++ {
		paramType := mt.In(i)
		ptr := reflect.New(paramType)
		if i < len(rawArgs) && len(rawArgs[i]) > 0 && string(rawArgs[i]) != "null" {
			if err := json.Unmarshal(rawArgs[i], ptr.Interface()); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{
					"error": fmt.Sprintf("invalid arg %d for %s: %v", i, methodName, err),
				})
				return
			}
		}
		in[i] = ptr.Elem()
	}

	out := m.Call(in)
	switch len(out) {
	case 0:
		writeJSON(w, http.StatusOK, map[string]any{"result": nil})
	case 1:
		if err, ok := out[0].Interface().(error); ok {
			if err != nil {
				writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"result": nil})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": out[0].Interface()})
	case 2:
		if err, ok := out[1].Interface().(error); ok && err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": out[0].Interface()})
	default:
		vals := make([]any, len(out))
		for i, v := range out {
			vals[i] = v.Interface()
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": vals})
	}
}

func (s *Server) handleAPIData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("query")
	if q == "" {
		q = r.URL.Query().Get("q")
	}
	if strings.TrimSpace(q) == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}
	lang := r.URL.Query().Get("language")
	if lang == "" {
		lang = s.App.cfg.GetSettings().UiLanguage
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"query":   q,
		"custom":  s.App.cfg.IsCustomAuthorized(),
		"content": s.App.apiEngine.Execute(q, lang, s.App.cfg.IsCustomAuthorized()),
	})
}

func (s *Server) serveMedia(w http.ResponseWriter, r *http.Request, p string) bool {
	app := s.App
	switch {
	case strings.HasPrefix(p, "/ahb_audio/"):
		rel := strings.TrimPrefix(p, "/ahb_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "AHB", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/agnt_audio/"):
		rel := strings.TrimPrefix(p, "/agnt_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "AGNT", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/bhs5_audio/"):
		rel := strings.TrimPrefix(p, "/bhs5_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "BHS5", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/ognt_audio/"):
		rel := strings.TrimPrefix(p, "/ognt_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "OGNT", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/arlxx_audio/"):
		rel := strings.TrimPrefix(p, "/arlxx_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/arlxx_a_audio/"):
		rel := strings.TrimPrefix(p, "/arlxx_a_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "ARLXX-a", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/lxx_audio/"):
		rel := strings.TrimPrefix(p, "/lxx_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/lxx_a_audio/"):
		rel := strings.TrimPrefix(p, "/lxx_a_audio/")
		fp := filepath.Join(app.cfg.DataDir, "audio", "bibles", "LXX-a", "default", filepath.FromSlash(rel))
		if _, err := os.Stat(fp); err == nil {
			http.ServeFile(w, r, fp)
			return true
		}
	case strings.HasPrefix(p, "/audio/"):
		rel := strings.TrimPrefix(p, "/audio/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			var base string
			if parts[0] == "AHB" || parts[0] == "AGNT" || parts[0] == "ARLXX" || parts[0] == "ARLXX-a" || parts[0] == "BHS5" || parts[0] == "OGNT" || parts[0] == "LXX" || parts[0] == "LXX-a" {
				base = filepath.Join(app.cfg.DataDir, "audio", "bibles", parts[0], "default")
			} else {
				base = app.cfg.Audio[parts[0]]
				if base == "" {
					base = app.cfg.AudioCustom[parts[0]]
				}
			}
			if base != "" {
				fp := filepath.Join(base, filepath.FromSlash(parts[1]))
				if _, err := os.Stat(fp); err == nil {
					http.ServeFile(w, r, fp)
					return true
				}
			}
		}
	case strings.HasPrefix(p, "/podcast/"):
		rel := strings.TrimPrefix(p, "/podcast/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			base := app.cfg.Podcasts[parts[0]]
			if base != "" {
				fp := filepath.Join(base, filepath.FromSlash(parts[1]))
				if _, err := os.Stat(fp); err == nil {
					http.ServeFile(w, r, fp)
					return true
				}
			}
		}
	case strings.HasPrefix(p, "/timelines/"):
		rel := strings.TrimPrefix(p, "/timelines/")
		if rel != "" && !strings.Contains(rel, "..") {
			var fp string
			if strings.HasPrefix(rel, "books/") {
				fp = filepath.Join(app.cfg.DataDir, "timelines", filepath.FromSlash(rel))
			} else {
				fp = filepath.Join(app.cfg.DataDir, "books", "Timelines", filepath.FromSlash(rel))
			}
			if _, err := os.Stat(fp); err == nil {
				http.ServeFile(w, r, fp)
				return true
			}
		}
	case strings.HasPrefix(p, "/infographics/"):
		rel := strings.TrimPrefix(p, "/infographics/")
		if rel != "" && !strings.Contains(rel, "..") {
			fp := filepath.Join(app.cfg.DataDir, "infographics", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeFile(w, r, fp)
				return true
			}
		}
	case strings.HasPrefix(p, "/atlas/"):
		rel := strings.TrimPrefix(p, "/atlas/")
		if rel != "" && !strings.Contains(rel, "..") {
			fp := filepath.Join(app.cfg.DataDir, "atlas", filepath.FromSlash(rel))
			if _, err := os.Stat(fp); err == nil {
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeFile(w, r, fp)
				return true
			}
		}
	case strings.HasPrefix(p, "/bookmedia/"):
		rel := strings.TrimPrefix(p, "/bookmedia/")
		if rel == "" || strings.Contains(rel, "..") {
			return false
		}
		rel = filepath.Clean(filepath.FromSlash(rel))
		if rel == "." || strings.HasPrefix(rel, "..") {
			return false
		}
		for _, base := range []string{
			filepath.Join(app.cfg.DataDir, "books"),
			filepath.Join(app.cfg.CustomDir, "books"),
		} {
			fp := filepath.Join(base, rel)
			if !strings.HasPrefix(fp, base+string(os.PathSeparator)) {
				continue
			}
			info, err := os.Stat(fp)
			if err == nil && !info.IsDir() {
				http.ServeFile(w, r, fp)
				return true
			}
		}
	case strings.HasPrefix(p, "/print/"):
		token := strings.TrimPrefix(p, "/print/")
		if html, ok := app.getPrintHTML(token); ok {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(html))
			return true
		}
	case strings.HasPrefix(p, "/maptile/"):
		return app.serveMapTile(w, r)
	case strings.HasPrefix(p, "/dbimage/"):
		rel := strings.TrimPrefix(p, "/dbimage/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			imgDB := filepath.Join(app.cfg.DataDir, "images.sqlite")
			if blob, err := db.FetchImageBlob(imgDB, parts[0], parts[1]); err == nil && len(blob) > 0 {
				w.Header().Set("Content-Type", http.DetectContentType(blob))
				_, _ = w.Write(blob)
				return true
			}
		}
	}
	return false
}

func (s *Server) serveStaticUI(w http.ResponseWriter, r *http.Request, p string) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	for _, dir := range []string{"../frontend/dist", "frontend/dist"} {
		index := filepath.Join(dir, "index.html")
		if _, err := os.Stat(index); err != nil {
			continue
		}
		clean := strings.TrimPrefix(filepath.Clean(p), "/")
		if clean == "" || clean == "." {
			http.ServeFile(w, r, index)
			return true
		}
		fp := filepath.Join(dir, clean)
		if info, err := os.Stat(fp); err == nil && !info.IsDir() {
			http.ServeFile(w, r, fp)
			return true
		}
		http.ServeFile(w, r, index)
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
