package mobileapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

func TestMobileUnifiedRemoteAgentClient(t *testing.T) {
	var (
		mu          sync.Mutex
		savedFiles  = map[string]string{"studies/romans8.md": "# Romans 8 Study\n"}
		wsClients   = map[*websocket.Conn]struct{}{}
		cleared     bool
		cancelled   bool
	)

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			auth := r.Header.Get("Authorization")
			qTok := r.URL.Query().Get("token")
			if auth != "Bearer secret-tok" && qTok != "secret-tok" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}

		switch {
		case r.URL.Path == "/events":
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			mu.Lock()
			wsClients[conn] = struct{}{}
			mu.Unlock()
			defer func() {
				mu.Lock()
				delete(wsClients, conn)
				mu.Unlock()
				conn.Close()
			}()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		case r.URL.Path == "/api/server":
			writeJSON(w, http.StatusOK, map[string]any{
				"name":    "AccordBible Test Server",
				"version": "0.1.0",
				"backends": []map[string]any{
					{"id": "agy", "label": "Antigravity", "available": true},
					{"id": "claude", "label": "Claude Code", "available": true},
				},
				"workspaces": []map[string]any{
					{"id": "accordbible", "name": "AccordBible", "icon": "📖"},
				},
			})
		case r.URL.Path == "/api/workspaces/accordbible/backends":
			writeJSON(w, http.StatusOK, []map[string]any{
				{"id": "agy", "label": "Antigravity", "available": true},
				{"id": "claude", "label": "Claude Code", "available": true},
			})
		case r.URL.Path == "/api/workspaces/accordbible/catalog":
			writeJSON(w, http.StatusOK, map[string]any{
				"backend":  "claude",
				"personas": []map[string]string{{"name": "Biblical Scholar", "description": "Exegesis"}},
				"skills":   []string{"Auto", "bible"},
				"commands": []string{"bible", "devotion"},
			})
		case r.URL.Path == "/api/workspaces/accordbible/files":
			writeJSON(w, http.StatusOK, map[string]any{
				"workspaceId": "accordbible",
				"nodes": []map[string]any{
					{
						"id":    "studies",
						"label": "studies",
						"dir":   true,
						"children": []map[string]any{
							{"id": "studies/romans8.md", "label": "romans8.md", "dir": false},
						},
					},
				},
			})
		case r.URL.Path == "/api/workspaces/accordbible/file" && r.Method == http.MethodGet:
			p := r.URL.Query().Get("path")
			mu.Lock()
			content, ok := savedFiles[p]
			mu.Unlock()
			if !ok {
				http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"path": p,
				"name": filepath.Base(p),
				"kind": "markdown",
				"text": content,
			})
		case r.URL.Path == "/api/workspaces/accordbible/file" && r.Method == http.MethodPut:
			var body struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			savedFiles[body.Path] = body.Content
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": body.Path})
		case r.URL.Path == "/api/workspaces/accordbible/lookup" && r.Method == http.MethodPost:
			var body struct {
				Query string `json:"query"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if strings.HasPrefix(body.Query, "/bible") {
				writeJSON(w, http.StatusOK, map[string]any{"direct": true, "text": "John 3:16 — For God so loved the world"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"direct": false, "text": ""})
		case r.URL.Path == "/api/workspaces/accordbible/chat/stream":
			var body struct {
				StreamID string `json:"streamId"`
				Prompt   string `json:"prompt"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			for c := range wsClients {
				_ = c.WriteJSON(map[string]any{
					"event": "workspace:event",
					"payload": map[string]any{
						"workspaceId": "accordbible",
						"tabId":       "mobile",
						"streamId":    body.StreamID,
						"kind":        "text",
						"content":     "Echo: " + body.Prompt,
					},
				})
				_ = c.WriteJSON(map[string]any{
					"event": "workspace:event",
					"payload": map[string]any{
						"workspaceId": "accordbible",
						"tabId":       "mobile",
						"streamId":    body.StreamID,
						"kind":        "done",
						"content":     "",
					},
				})
			}
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case r.URL.Path == "/api/workspaces/accordbible/chat/cancel":
			mu.Lock()
			cancelled = true
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case r.URL.Path == "/api/workspaces/accordbible/chat/clear":
			mu.Lock()
			cleared = true
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()

	baseDir := t.TempDir()
	localStudyDir := filepath.Join(baseDir, "agentic-workspace", "studies")
	if err := os.MkdirAll(localStudyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localStudyDir, "offline_local.md"), []byte("# Local Study"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewAppWithBaseDir(baseDir)
	app.StartupWithBaseDir(context.Background(), baseDir)
	defer app.Shutdown(context.Background())

	s := app.cfg.GetSettings()
	s.RemoteAgentURL = mock.URL
	s.RemoteAgentToken = "secret-tok"
	s.RemoteAgentWorkspace = "accordbible"
	if err := app.cfg.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	// 1. Server info & workspace discovery
	info, err := app.GetRemoteServerInfo(mock.URL, "secret-tok")
	if err != nil || info.Name != "AccordBible Test Server" || len(info.Workspaces) != 1 {
		t.Fatalf("GetRemoteServerInfo = %+v %v", info, err)
	}

	// 2. Catalog
	cat := app.GetAgentCatalog("claude")
	if len(cat.Personas) == 0 || cat.Personas[0].Name != "Biblical Scholar" {
		t.Fatalf("GetAgentCatalog = %+v", cat)
	}

	// 2b. Remote slash-command lookup (direct answer + graceful CLI fallthrough)
	gotLookup := app.RunAgentLookup("/bible John 3:16")
	if !gotLookup.Direct || !strings.Contains(gotLookup.Text, "John 3:16") {
		t.Fatalf("remote RunAgentLookup(/bible) = %+v", gotLookup)
	}
	missLookup := app.RunAgentLookup("/sermon John 3:16")
	if missLookup.Direct {
		t.Fatalf("expected non-lookup slash command to fall through to CLI, got %+v", missLookup)
	}

	// 3. Remote workspace file tree, read, save, and remote link resolution
	tree := app.ListWorkspaceFiles()
	if len(tree) != 1 || tree[0].ID != "studies" || len(tree[0].Children) != 1 || tree[0].Children[0].ID != "studies/romans8.md" {
		t.Fatalf("remote ListWorkspaceFiles = %+v", tree)
	}
	doc, err := app.ReadWorkspaceFile("studies/romans8.md")
	if err != nil || !strings.Contains(doc.Text, "Romans 8 Study") {
		t.Fatalf("remote ReadWorkspaceFile = %+v %v", doc, err)
	}
	if err := app.SaveWorkspaceFile("studies/new.md", "# Saved Remotely"); err != nil {
		t.Fatalf("remote SaveWorkspaceFile: %v", err)
	}
	link, err := app.ResolveAgentLink("studies/new.md", "studies/new.md")
	if err != nil || link.Kind != "file" || !strings.Contains(link.Text, "Saved Remotely") {
		t.Fatalf("remote ResolveAgentLink(file) = %+v %v", link, err)
	}
	// A file link whose display label contains a Bible reference must still open the file, not jump to the verse.
	verseLabeledFile, err := app.ResolveAgentLink("studies/romans8.md", "Romans 8:1 Study")
	if err != nil || verseLabeledFile.Kind != "file" || !strings.Contains(verseLabeledFile.Text, "Romans 8 Study") {
		t.Fatalf("remote ResolveAgentLink(verse-labeled file) = %+v %v", verseLabeledFile, err)
	}
	refLink, err := app.ResolveAgentLink("", "John 3:16")
	if err != nil || refLink.Kind != "bible" || refLink.Book != 43 || refLink.Chapter != 3 || refLink.Verse != 16 {
		t.Fatalf("ResolveAgentLink(scripture) = %+v %v", refLink, err)
	}

	// 4. Local file toggle
	app.SetWorkspaceFileSource("local")
	localTree := app.ListWorkspaceFiles()
	if len(localTree) < 1 || localTree[0].ID != "studies" || len(localTree[0].Children) != 1 || localTree[0].Children[0].ID != "studies/offline_local.md" {
		t.Fatalf("local ListWorkspaceFiles = %+v", localTree)
	}
	app.SetWorkspaceFileSource("remote")

	// 5. Streaming over /events WS + /chat/stream
	var received []string
	unsub := app.SubscribeEvents(func(name string, args ...any) {
		if name == "workspace:event" && len(args) > 0 {
			if m, ok := args[0].(map[string]string); ok {
				received = append(received, m["kind"]+":"+m["content"])
			}
		}
	})
	defer unsub()

	if err := app.StreamWorkspacePrompt("stream-42", "claude", "Explain Romans 8", "Auto", "Auto"); err != nil {
		t.Fatalf("StreamWorkspacePrompt: %v", err)
	}
	joined := strings.Join(received, "|")
	if !strings.Contains(joined, "text:Echo: Explain Romans 8") || !strings.Contains(joined, "done:") {
		t.Fatalf("unexpected stream events: %v", received)
	}

	// 6. Cancel & Clear
	app.remoteCancelChat(mock.URL, "secret-tok", "accordbible")
	app.remoteClearSession(mock.URL, "secret-tok", "accordbible", "claude")
	mu.Lock()
	if !cancelled || !cleared {
		t.Fatalf("expected cancelled=%v cleared=%v both true", cancelled, cleared)
	}
	mu.Unlock()
}
