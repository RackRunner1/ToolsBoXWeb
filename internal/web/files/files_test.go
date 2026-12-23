package files

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCacheEvictsLeastRecentlyUsedEntry(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("0123456789"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	h := newHandler(root, false, 20)
	get := func(name string) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/"+name, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /%s = %d; want 200", name, rec.Code)
		}
	}

	get("a.txt")
	get("b.txt")
	get("a.txt") // Make a.txt the most recently used entry.
	get("c.txt") // Should evict b.txt, the least recently used entry.

	h.mu.Lock()
	defer h.mu.Unlock()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		_, ok := h.entries[filepath.Join(root, name)]
		want := name != "b.txt"
		if ok != want {
			t.Errorf("cache contains %s = %v; want %v", name, ok, want)
		}
	}
	if h.totalBytes > 20 {
		t.Errorf("totalBytes = %d; want at most 20", h.totalBytes)
	}
	if h.lru.Len() != 2 {
		t.Errorf("LRU length = %d; want 2", h.lru.Len())
	}
}

func TestCacheSkipsFileLargerThanLimit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}

	h := newHandler(root, false, 5)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/big.txt", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "0123456789" {
		t.Fatalf("GET /big.txt = %d %q; want 200 with content", rec.Code, rec.Body.String())
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.entries) != 0 || h.totalBytes != 0 {
		t.Errorf("cache entries = %d, totalBytes = %d; want empty cache", len(h.entries), h.totalBytes)
	}
}
