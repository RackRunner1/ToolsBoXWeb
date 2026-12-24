package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileCacheInvalidatesWhenSizeChanges(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)
	file := filepath.Join(cfg.Root, "index.html")

	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, handler, "/"); got.Body.String() != "home page" {
		t.Fatalf("first GET / body = %q; want %q", got.Body.String(), "home page")
	}

	if err := os.WriteFile(file, []byte("home page updated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}

	if got := request(t, handler, "/"); got.Body.String() != "home page updated" {
		t.Errorf("GET / after size-only change = %q; want updated content", got.Body.String())
	}
}

func TestFileCacheInvalidatesWhenModTimeChanges(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)
	file := filepath.Join(cfg.Root, "index.html")

	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := request(t, handler, "/"); got.Body.String() != "home page" {
		t.Fatalf("first GET / body = %q; want %q", got.Body.String(), "home page")
	}

	if err := os.WriteFile(file, []byte("HOME PAGE"), 0o644); err != nil {
		t.Fatal(err)
	}
	newTime := info.ModTime().Add(2 * time.Second)
	if err := os.Chtimes(file, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	if got := request(t, handler, "/"); got.Body.String() != "HOME PAGE" {
		t.Errorf("GET / after mtime-only change = %q; want updated content", got.Body.String())
	}
}

func TestCacheDoesNotBypassRemovedReadPermission(t *testing.T) {
	cfg := testConfig(t)
	handler := NewHandler(cfg)
	file := filepath.Join(cfg.Root, "assets", "site.css")

	if got := request(t, handler, "/assets/site.css"); got.Code != http.StatusOK {
		t.Fatalf("first GET /assets/site.css = %d; want 200", got.Code)
	}
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(file, 0o644) })
	if os.Geteuid() == 0 {
		t.Skip("root can read files regardless of mode bits")
	}

	got := request(t, handler, "/assets/site.css")
	if got.Code != http.StatusForbidden {
		t.Errorf("GET /assets/site.css after chmod 000 = %d; want 403", got.Code)
	}
	if strings.Contains(got.Body.String(), "body { color: black }") {
		t.Error("GET /assets/site.css served cached content after permissions were removed")
	}
}

func TestCachedGzipInvalidatesWhenFileChanges(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)
	file := filepath.Join(cfg.Root, "assets", "site.css")

	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Accept-Encoding": "gzip"}
	got := getWithHeaders(t, handler, "/assets/site.css", headers)
	if body := gunzip(t, got.Body.Bytes()); body != "body { color: black }" {
		t.Fatalf("first gzip body = %q; want original css", body)
	}

	if err := os.WriteFile(file, []byte("body { color: red }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}

	got = getWithHeaders(t, handler, "/assets/site.css", headers)
	if enc := got.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Errorf("Content-Encoding after change = %q; want gzip", enc)
	}
	if body := gunzip(t, got.Body.Bytes()); body != "body { color: red }" {
		t.Errorf("gzip body after change = %q; want updated css", body)
	}
}

func TestGzipQualityParsing(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	got := getWithHeaders(t, handler, "/assets/site.css", map[string]string{"Accept-Encoding": "gzip;q=0.5"})
	if enc := got.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Errorf("gzip;q=0.5 Content-Encoding = %q; want gzip", enc)
	}

	got = getWithHeaders(t, handler, "/assets/site.css", map[string]string{"Accept-Encoding": "gzip;q=0"})
	if enc := got.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("gzip;q=0 Content-Encoding = %q; want none", enc)
	}
}
