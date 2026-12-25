package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathsThroughFilesReturnNotFound(t *testing.T) {
	cfg := testConfig(t)
	if err := os.WriteFile(filepath.Join(cfg.Root, "secret.txt"), []byte("SECRET_MARKER"), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg)

	for _, target := range []string{
		"/assets/site.css/child",
		"/index.html/child",
		"/page.html/child",
		"/secret.txt/child",
		"/missing/child",
	} {
		got := request(t, handler, target)
		if got.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", target, got.Code)
		}
		if strings.Contains(got.Body.String(), "Internal Server Error") {
			t.Errorf("GET %s returned an internal server error body", target)
		}
		if strings.Contains(got.Body.String(), "SECRET_MARKER") {
			t.Errorf("GET %s leaked file contents", target)
		}
		if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s Cache-Control = %q; want no-store", target, cc)
		}
	}
}

func TestNulBytePathReturnsBadRequest(t *testing.T) {
	handler := NewHandler(testConfig(t))

	got := request(t, handler, "/index%00.html")
	if got.Code != http.StatusBadRequest {
		t.Errorf("GET /index%%00.html = %d; want 400", got.Code)
	}
	if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("GET /index%%00.html Cache-Control = %q; want no-store", cc)
	}
}
