package mobileapp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	remoteCacheDirName    = ".remote-cache"
	remoteSyncManifest    = ".sync-manifest.json"
	remoteCacheMaxBytes   = 12 << 20 // 12 MB per cached file
	remoteSyncConcurrency = 4
)

// RemoteOfflineSyncReport summarizes one SyncRemoteWorkspaceOffline run.
type RemoteOfflineSyncReport struct {
	Downloaded int    `json:"downloaded"`
	Skipped    int    `json:"skipped"`
	Removed    int    `json:"removed"`
	Failed     int    `json:"failed"`
	TotalFiles int    `json:"total_files"`
	LastSync   string `json:"last_sync"`
}

type remoteCacheManifest struct {
	Workspace string `json:"workspace"`
	LastSync  string `json:"last_sync"`
}

func (a *App) remoteCacheDir() string {
	dir := filepath.Join(a.workspaceDir(), remoteCacheDirName)
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func cleanCacheRelPath(rel string) (string, bool) {
	clean := normalizeRemoteRelPath(rel)
	clean = strings.ReplaceAll(clean, "\\", "/")
	clean = strings.TrimPrefix(clean, "/")
	clean = filepath.ToSlash(filepath.Clean(clean))
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return "", false
	}
	parts := strings.Split(clean, "/")
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || strings.HasPrefix(p, ".") {
			return "", false
		}
	}
	return clean, true
}

func (a *App) cacheFullPath(rel string) (string, string, bool) {
	clean, ok := cleanCacheRelPath(rel)
	if !ok {
		return "", "", false
	}
	root := filepath.Clean(a.remoteCacheDir())
	full := filepath.Clean(filepath.Join(root, filepath.FromSlash(clean)))
	if !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", "", false
	}
	return clean, full, true
}

func (a *App) cacheRemoteBytes(rel string, data []byte, modTime int64) {
	if len(data) > remoteCacheMaxBytes {
		return
	}
	_, full, ok := a.cacheFullPath(rel)
	if !ok {
		return
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return
	}
	if modTime > 0 {
		t := time.Unix(modTime, 0)
		_ = os.Chtimes(full, t, t)
	}
}

func (a *App) cacheRemoteDoc(rel string, doc WorkspaceDoc, modTime int64) {
	targetRel := strings.TrimSpace(doc.Path)
	if targetRel == "" {
		targetRel = rel
	}
	switch doc.Kind {
	case "md":
		a.cacheRemoteBytes(targetRel, []byte(doc.Text), modTime)
	case "image":
		if idx := strings.Index(doc.Image, ";base64,"); idx >= 0 {
			if raw, err := base64.StdEncoding.DecodeString(doc.Image[idx+len(";base64,"):]); err == nil {
				a.cacheRemoteBytes(targetRel, raw, modTime)
			}
		}
	}
}

func (a *App) removeCachedRemoteFile(rel string) {
	_, full, ok := a.cacheFullPath(rel)
	if !ok {
		return
	}
	_ = os.Remove(full)
}

func (a *App) renameCachedRemoteFile(oldRel, newRel string) {
	_, oldFull, ok1 := a.cacheFullPath(oldRel)
	_, newFull, ok2 := a.cacheFullPath(newRel)
	if !ok1 || !ok2 {
		return
	}
	if _, err := os.Stat(oldFull); err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(newFull), 0o755)
	_ = os.Rename(oldFull, newFull)
}

func (a *App) countCachedRemoteFiles() int {
	root := filepath.Join(a.workspaceDir(), remoteCacheDirName)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return 0
	}
	count := 0
	_ = filepath.Walk(root, func(p string, fi os.FileInfo, werr error) error {
		if werr != nil || fi.IsDir() {
			return nil
		}
		if strings.HasPrefix(fi.Name(), ".") {
			return nil
		}
		count++
		return nil
	})
	return count
}

func isOfflineCacheableExt(path string) bool {
	lower := strings.ToLower(strings.TrimSpace(path))
	for _, ext := range []string{".md", ".markdown", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".docx", ".txt", ".csv", ".tsv", ".json"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func (a *App) readCachedRemoteDoc(href string) (WorkspaceDoc, error) {
	root := filepath.Join(a.workspaceDir(), remoteCacheDirName)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return WorkspaceDoc{}, fmt.Errorf("file not found")
	}

	// 1. Direct normalized path lookup inside .remote-cache
	clean, ok := cleanCacheRelPath(href)
	if ok {
		full := filepath.Join(root, filepath.FromSlash(clean))
		if fi, serr := os.Stat(full); serr == nil && !fi.IsDir() && fi.Size() <= remoteCacheMaxBytes {
			if data, rerr := os.ReadFile(full); rerr == nil {
				if doc, derr := docFromCacheFile(full, data); derr == nil {
					doc.Path = clean
					return doc, nil
				}
			}
		}
	}

	// 2. Fallback: extract suffix after common workspace root or match by bare filename
	norm := strings.ReplaceAll(normalizeRemoteRelPath(href), "\\", "/")
	for _, marker := range []string{"/studies/", "/images/", "/export/", "/preferences/", "/notes/", "/bibles/", "/docs/"} {
		if idx := strings.Index(norm, marker); idx >= 0 {
			candidate := strings.TrimPrefix(norm[idx+1:], "/")
			if c2, ok2 := cleanCacheRelPath(candidate); ok2 {
				full := filepath.Join(root, filepath.FromSlash(c2))
				if fi, serr := os.Stat(full); serr == nil && !fi.IsDir() && fi.Size() <= remoteCacheMaxBytes {
					if data, rerr := os.ReadFile(full); rerr == nil {
						if doc, derr := docFromCacheFile(full, data); derr == nil {
							doc.Path = c2
							return doc, nil
						}
					}
				}
			}
		}
	}

	base := filepath.Base(norm)
	if base != "" && base != "." && base != "/" && !strings.HasPrefix(base, ".") && isOfflineCacheableExt(base) {
		var matchedFull, matchedRel string
		_ = filepath.Walk(root, func(p string, fi os.FileInfo, werr error) error {
			if werr != nil || fi.IsDir() || matchedFull != "" {
				return nil
			}
			if strings.EqualFold(fi.Name(), base) {
				if rel, rerr := filepath.Rel(root, p); rerr == nil {
					matchedFull = p
					matchedRel = filepath.ToSlash(rel)
				}
			}
			return nil
		})
		if matchedFull != "" {
			if fi, serr := os.Stat(matchedFull); serr == nil && fi.Size() <= remoteCacheMaxBytes {
				if data, rerr := os.ReadFile(matchedFull); rerr == nil {
					if doc, derr := docFromCacheFile(matchedFull, data); derr == nil {
						doc.Path = matchedRel
						return doc, nil
					}
				}
			}
		}
	}
	return WorkspaceDoc{}, fmt.Errorf("file not found")
}

func docFromCacheFile(full string, data []byte) (WorkspaceDoc, error) {
	if doc, err := docFromFile(full, data); err == nil {
		return doc, nil
	}
	name := filepath.Base(full)
	lower := strings.ToLower(name)
	for _, ext := range []string{".txt", ".csv", ".tsv", ".json", ".markdown"} {
		if strings.HasSuffix(lower, ext) {
			return WorkspaceDoc{
				Kind: "md",
				Name: name,
				Text: string(data),
			}, nil
		}
	}
	return WorkspaceDoc{}, fmt.Errorf("this file cannot be opened here")
}

func (a *App) listOfflineWorkspaceTree() []WorkspaceNode {
	cacheRoot := filepath.Join(a.workspaceDir(), remoteCacheDirName)
	cached := listCacheTree(cacheRoot)
	local := listWorkspaceTree(a.workspaceDir())
	if len(cached) == 0 {
		return local
	}
	if len(local) == 0 {
		return cached
	}
	return mergeWorkspaceTrees(cached, local)
}

func listCacheTree(root string) []WorkspaceNode {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var nodes []WorkspaceNode
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if entry.IsDir() {
			if node, ok := cacheTreeNode(root, name); ok {
				nodes = append(nodes, node)
			}
		} else if isOfflineCacheableExt(name) {
			fi, _ := entry.Info()
			var nano int64
			if fi != nil {
				nano = fi.ModTime().UnixNano()
			}
			nodes = append(nodes, WorkspaceNode{
				ID:         name,
				Label:      name,
				latestNano: nano,
			})
		}
	}
	sortWorkspaceNodesByMtime(nodes)
	return nodes
}

func cacheTreeNode(root, rel string) (WorkspaceNode, bool) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return WorkspaceNode{}, false
	}
	name := filepath.Base(rel)
	if info.IsDir() {
		entries, err := os.ReadDir(full)
		if err != nil {
			return WorkspaceNode{}, false
		}
		var children []WorkspaceNode
		var maxChildNano int64
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			childRel := filepath.ToSlash(filepath.Join(rel, entry.Name()))
			if child, ok := cacheTreeNode(root, childRel); ok {
				if child.latestNano > maxChildNano {
					maxChildNano = child.latestNano
				}
				children = append(children, child)
			}
		}
		sortWorkspaceNodesByMtime(children)
		return WorkspaceNode{
			ID:         filepath.ToSlash(rel),
			Label:      name,
			Dir:        true,
			Children:   children,
			latestNano: maxChildNano,
		}, true
	}
	if !isOfflineCacheableExt(rel) {
		return WorkspaceNode{}, false
	}
	return WorkspaceNode{
		ID:         filepath.ToSlash(rel),
		Label:      name,
		latestNano: info.ModTime().UnixNano(),
	}, true
}

func mergeWorkspaceTrees(primary, secondary []WorkspaceNode) []WorkspaceNode {
	byID := make(map[string]int, len(primary))
	out := make([]WorkspaceNode, len(primary))
	copy(out, primary)
	for i, n := range out {
		byID[n.ID] = i
	}
	for _, s := range secondary {
		idx, exists := byID[s.ID]
		if !exists {
			byID[s.ID] = len(out)
			out = append(out, s)
			continue
		}
		if out[idx].Dir && s.Dir {
			out[idx].Children = mergeWorkspaceTrees(out[idx].Children, s.Children)
			if s.latestNano > out[idx].latestNano {
				out[idx].latestNano = s.latestNano
			}
		}
	}
	sortWorkspaceNodesByMtime(out)
	return out
}

type remoteSyncItem struct {
	Rel     string
	Size    int64
	ModTime int64
}

func collectRemoteSyncItems(nodes []remoteTreeNode, out *[]remoteSyncItem) {
	for _, n := range nodes {
		id := n.ID
		if id == "" {
			id = n.Path
		}
		isDir := n.Dir || n.IsDir
		if isDir {
			collectRemoteSyncItems(n.Children, out)
			continue
		}
		clean, ok := cleanCacheRelPath(id)
		if !ok || !isOfflineCacheableExt(clean) {
			continue
		}
		if n.Size > remoteCacheMaxBytes {
			continue
		}
		*out = append(*out, remoteSyncItem{
			Rel:     clean,
			Size:    n.Size,
			ModTime: n.ModTime,
		})
	}
}

// SyncRemoteWorkspaceOffline mirrors remote agent workspace files into the local
// .remote-cache directory so studies, images, exports, preferences, and remote notes
// remain readable offline without colliding with local notes or Google Drive sync.
func (a *App) SyncRemoteWorkspaceOffline() (RemoteOfflineSyncReport, error) {
	baseURL, token, ws := a.hasRemoteAgent()
	if baseURL == "" {
		return RemoteOfflineSyncReport{}, fmt.Errorf("remote agent server is not configured")
	}

	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()

	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	treePath := fmt.Sprintf("/api/workspaces/%s/files", url.PathEscape(wsID))
	tree, err := remoteHTTPJSON[remoteTreeResponse](ctx, 15*time.Second, http.MethodGet, baseURL, token, treePath, nil)
	if err != nil {
		return RemoteOfflineSyncReport{}, err
	}

	var items []remoteSyncItem
	collectRemoteSyncItems(tree.Nodes, &items)

	cacheRoot := a.remoteCacheDir()
	keepSet := make(map[string]bool, len(items))
	var toDownload []remoteSyncItem
	report := RemoteOfflineSyncReport{TotalFiles: len(items)}

	for _, it := range items {
		keepSet[it.Rel] = true
		_, full, ok := a.cacheFullPath(it.Rel)
		if !ok {
			continue
		}
		if fi, serr := os.Stat(full); serr == nil && !fi.IsDir() {
			sameSize := it.Size == 0 || fi.Size() == it.Size
			sameTime := it.ModTime > 0 && absInt64(fi.ModTime().Unix()-it.ModTime) <= 1
			if sameSize && sameTime {
				report.Skipped++
				continue
			}
		}
		toDownload = append(toDownload, it)
	}

	var mu sync.Mutex
	sem := make(chan struct{}, remoteSyncConcurrency)
	var wg sync.WaitGroup
	for _, it := range toDownload {
		it := it
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			rawPath := fmt.Sprintf("/api/workspaces/%s/raw?path=%s", url.PathEscape(wsID), url.QueryEscape(it.Rel))
			data, _, derr := remoteHTTPBytes(ctx, 25*time.Second, baseURL, token, rawPath)
			if derr != nil {
				// Fallback to /file JSON endpoint if server doesn't expose /raw
				doc, ferr := a.remoteReadWorkspaceFile(ctx, baseURL, token, wsID, it.Rel)
				if ferr != nil {
					mu.Lock()
					report.Failed++
					mu.Unlock()
					return
				}
				a.cacheRemoteDoc(it.Rel, doc, it.ModTime)
				mu.Lock()
				report.Downloaded++
				mu.Unlock()
				return
			}
			a.cacheRemoteBytes(it.Rel, data, it.ModTime)
			mu.Lock()
			report.Downloaded++
			mu.Unlock()
		}()
	}
	wg.Wait()

	// Prune stale cached files that no longer exist on the remote server.
	var staleDirs []string
	_ = filepath.Walk(cacheRoot, func(p string, fi os.FileInfo, werr error) error {
		if werr != nil || p == cacheRoot {
			return nil
		}
		if fi.IsDir() {
			if !strings.HasPrefix(fi.Name(), ".") {
				staleDirs = append(staleDirs, p)
			}
			return nil
		}
		if strings.HasPrefix(fi.Name(), ".") {
			return nil
		}
		rel, rerr := filepath.Rel(cacheRoot, p)
		if rerr != nil {
			return nil
		}
		slash := filepath.ToSlash(rel)
		if !keepSet[slash] {
			if os.Remove(p) == nil {
				report.Removed++
			}
		}
		return nil
	})
	for i := len(staleDirs) - 1; i >= 0; i-- {
		_ = os.Remove(staleDirs[i])
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)
	report.LastSync = nowStr
	if rawManifest, merr := json.MarshalIndent(remoteCacheManifest{Workspace: wsID, LastSync: nowStr}, "", "  "); merr == nil {
		_ = os.WriteFile(filepath.Join(cacheRoot, remoteSyncManifest), rawManifest, 0o644)
	}

	a.fileSourceMu.Lock()
	a.remoteOffline = false
	a.fileSourceMu.Unlock()

	return report, nil
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
