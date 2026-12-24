package mobileapp

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestMobileRemoteOfflineReadThroughAndSync(t *testing.T) {
	var mu sync.Mutex
	// Tiny valid PNG header bytes
	pngBytes := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	remoteFiles := map[string]struct {
		data    []byte
		modTime int64
	}{
		"studies/romans8.md":   {data: []byte("# Romans 8\nNo condemnation."), modTime: 1700000100},
		"studies/genesis1.md":  {data: []byte("# Genesis 1\nIn the beginning."), modTime: 1700000200},
		"images/timeline.png":  {data: pngBytes, modTime: 1700000300},
		"preferences/bible.md": {data: []byte("BSB\n"), modTime: 1700000400},
		"notes/remote_note.md": {data: []byte("# Remote Note\nSynced safely into cache."), modTime: 1700000500},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/server", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(RemoteServerInfo{
			Name:    "Test Server",
			Version: "1.0",
			Workspaces: []RemoteWorkspaceSummary{
				{ID: "accordbible", Name: "AccordBible"},
			},
		})
	})
	mux.HandleFunc("/api/workspaces/accordbible/files", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		dirs := map[string][]remoteTreeNode{}
		for p, entry := range remoteFiles {
			parts := strings.SplitN(p, "/", 2)
			dirs[parts[0]] = append(dirs[parts[0]], remoteTreeNode{
				ID:      p,
				Label:   parts[1],
				Dir:     false,
				Size:    int64(len(entry.data)),
				ModTime: entry.modTime,
			})
		}
		var nodes []remoteTreeNode
		for d, kids := range dirs {
			nodes = append(nodes, remoteTreeNode{ID: d, Label: d, Dir: true, Children: kids})
		}
		_ = json.NewEncoder(w).Encode(remoteTreeResponse{WorkspaceID: "accordbible", Nodes: nodes})
	})
	mux.HandleFunc("/api/workspaces/accordbible/file", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Query().Get("path"), "/")
		mu.Lock()
		entry, ok := remoteFiles[p]
		mu.Unlock()
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		doc := remoteFileDoc{
			Path:    p,
			Name:    filepath.Base(p),
			Size:    int64(len(entry.data)),
			ModTime: entry.modTime,
		}
		if strings.HasSuffix(p, ".png") {
			doc.Kind = "image"
			doc.DataURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(entry.data)
		} else {
			doc.Kind = "markdown"
			doc.Text = string(entry.data)
		}
		_ = json.NewEncoder(w).Encode(doc)
	})
	mux.HandleFunc("/api/workspaces/accordbible/raw", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Query().Get("path"), "/")
		mu.Lock()
		entry, ok := remoteFiles[p]
		mu.Unlock()
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if strings.HasSuffix(p, ".png") {
			w.Header().Set("Content-Type", "image/png")
		} else {
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		}
		_, _ = w.Write(entry.data)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	baseDir := t.TempDir()
	app := NewAppWithBaseDir(baseDir)
	s := app.cfg.GetSettings()
	s.RemoteAgentURL = srv.URL
	s.RemoteAgentWorkspace = "accordbible"
	if err := app.cfg.SaveSettings(s); err != nil {
		t.Fatal(err)
	}

	// Create a local-only note in ~/accordbible/agentic-workspace/notes/ that must never be clobbered.
	localNotePath := filepath.Join(app.cfg.NotesDir, "local_only.md")
	if err := os.WriteFile(localNotePath, []byte("# My Local Note"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Read-through cache: open one markdown file and one image online.
	doc, err := app.ReadWorkspaceFile("studies/romans8.md")
	if err != nil || !strings.Contains(doc.Text, "No condemnation") {
		t.Fatalf("online ReadWorkspaceFile(md) = %+v %v", doc, err)
	}
	imgDoc, err := app.ReadWorkspaceFile("images/timeline.png")
	if err != nil || imgDoc.Kind != "image" || !strings.HasPrefix(imgDoc.Image, "data:image/png;base64,") {
		t.Fatalf("online ReadWorkspaceFile(png) = %+v %v", imgDoc, err)
	}
	if cnt := app.countCachedRemoteFiles(); cnt != 2 {
		t.Fatalf("expected 2 read-through cached files, got %d", cnt)
	}

	// 2. Sync Offline: downloads remaining 3 files, skips the 2 already cached with matching size & modTime.
	rep1, err := app.SyncRemoteWorkspaceOffline()
	if err != nil {
		t.Fatalf("SyncRemoteWorkspaceOffline #1 failed: %v", err)
	}
	if rep1.TotalFiles != 5 || rep1.Downloaded != 3 || rep1.Skipped != 2 || rep1.Failed != 0 {
		t.Fatalf("unexpected sync #1 report: %+v", rep1)
	}

	// Second sync immediately after: all 5 skipped!
	rep2, err := app.SyncRemoteWorkspaceOffline()
	if err != nil {
		t.Fatalf("SyncRemoteWorkspaceOffline #2 failed: %v", err)
	}
	if rep2.Downloaded != 0 || rep2.Skipped != 5 || rep2.Removed != 0 {
		t.Fatalf("unexpected sync #2 report: %+v", rep2)
	}

	// Delete one file on remote and sync again -> pruned from cache.
	mu.Lock()
	delete(remoteFiles, "studies/genesis1.md")
	mu.Unlock()
	rep3, err := app.SyncRemoteWorkspaceOffline()
	if err != nil {
		t.Fatalf("SyncRemoteWorkspaceOffline #3 failed: %v", err)
	}
	if rep3.Removed != 1 || rep3.Skipped != 4 {
		t.Fatalf("unexpected sync #3 report: %+v", rep3)
	}

	// Local notes directory must remain completely untouched by remote sync.
	if _, err := os.Stat(filepath.Join(app.cfg.NotesDir, "remote_note.md")); !os.IsNotExist(err) {
		t.Fatalf("remote_note.md must NOT overwrite local NotesDir")
	}
	if gotLocal, err := os.ReadFile(localNotePath); err != nil || string(gotLocal) != "# My Local Note" {
		t.Fatalf("local_only.md corrupted: %q %v", string(gotLocal), err)
	}

	// 3. Simulate offline (no internet): shut down the remote server!
	srv.Close()

	offlineTree := app.ListWorkspaceFiles()
	src := app.GetWorkspaceFileSource()
	if src["offline"] != true {
		t.Fatalf("expected fileSource.offline = true when server is down, got %+v", src)
	}

	// Tree must contain cached remote studies/images AND local notes.
	foundIDs := map[string]bool{}
	var walk func([]WorkspaceNode)
	walk = func(ns []WorkspaceNode) {
		for _, n := range ns {
			foundIDs[n.ID] = true
			walk(n.Children)
		}
	}
	walk(offlineTree)
	for _, want := range []string{"studies/romans8.md", "images/timeline.png", "preferences/bible.md", "notes/remote_note.md", "notes/local_only.md"} {
		if !foundIDs[want] {
			t.Fatalf("expected %q in offline tree, got %+v", want, foundIDs)
		}
	}
	if foundIDs["studies/genesis1.md"] {
		t.Fatalf("pruned file studies/genesis1.md must not appear in offline tree")
	}

	// Reading cached remote files and resolving agent links must work offline!
	offDoc, err := app.ReadWorkspaceFile("studies/romans8.md")
	if err != nil || !strings.Contains(offDoc.Text, "No condemnation") {
		t.Fatalf("offline ReadWorkspaceFile(md) = %+v %v", offDoc, err)
	}
	offImg, err := app.ReadWorkspaceFile("images/timeline.png")
	if err != nil || offImg.Kind != "image" || !strings.HasPrefix(offImg.Image, "data:image/png;base64,") {
		t.Fatalf("offline ReadWorkspaceFile(png) = %+v %v", offImg, err)
	}
	offLink, err := app.ResolveAgentLink("studies/romans8.md", "Romans 8:1 Study")
	if err != nil || offLink.Kind != "file" || !strings.Contains(offLink.Text, "No condemnation") {
		t.Fatalf("offline ResolveAgentLink = %+v %v", offLink, err)
	}
	offLocal, err := app.ReadWorkspaceFile("notes/local_only.md")
	if err != nil || !strings.Contains(offLocal.Text, "My Local Note") {
		t.Fatalf("offline ReadWorkspaceFile(local_only.md) = %+v %v", offLocal, err)
	}
}
