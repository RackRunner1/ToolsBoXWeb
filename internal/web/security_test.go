package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestrictedPathsAndDirectoryListing(t *testing.T) {
	handler := NewHandler(testConfig(t))
	for _, target := range []string{"/.env", "/.env.local", "/.git/config", "/.DS_Store", "/folder/"} {
		got := request(t, handler, target)
		if got.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", target, got.Code)
		}
		if strings.Contains(got.Body.String(), "must not be listed") {
			t.Errorf("GET %s exposed a directory entry", target)
		}
		if target != "/folder/" && got.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s Cache-Control = %q; want no-store", target, got.Header().Get("Cache-Control"))
		}
	}
}

func TestEnvSuffixFilesAreBlocked(t *testing.T) {
	cfg := testConfig(t)
	blocked := []string{
		"prod.env",
		"database.env",
		"app.env.local",
		"config.env.production",
		"backup.env.bak",
	}
	for _, name := range blocked {
		if err := os.WriteFile(filepath.Join(cfg.Root, name), []byte("SECRET_MARKER"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	allowed := []string{"environment.txt", "my-env-notes.txt", "envoy.txt"}
	for _, name := range allowed {
		if err := os.WriteFile(filepath.Join(cfg.Root, name), []byte("public"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	handler := NewHandler(cfg)
	for _, name := range blocked {
		got := request(t, handler, "/"+name)
		if got.Code != http.StatusNotFound {
			t.Errorf("GET /%s = %d; want 404", name, got.Code)
		}
		if strings.Contains(got.Body.String(), "SECRET_MARKER") {
			t.Errorf("GET /%s leaked env file contents", name)
		}
		if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET /%s Cache-Control = %q; want no-store", name, cc)
		}
	}
	for _, name := range allowed {
		got := request(t, handler, "/"+name)
		if got.Code != http.StatusOK {
			t.Errorf("GET /%s = %d; want 200", name, got.Code)
		}
	}
}

func TestSensitiveFilesAreBlocked(t *testing.T) {
	cfg := testConfig(t)
	blocked := []string{
		"env~", "config.env~", "app.env-old", "prod.env_bak",
		"index.html~", "config.php.bak", "server.key", "cert.PEM",
		"backup.sql", "id_rsa", "id_ed25519.pub",
	}
	allowed := []string{"keys.html", "sql-guide.txt", "monkey.txt"}
	for _, name := range append(append([]string(nil), blocked...), allowed...) {
		if err := os.WriteFile(filepath.Join(cfg.Root, name), []byte("content"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("backup.sql", filepath.Join(cfg.Root, "alias.txt")); err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(cfg)
	for _, name := range append(blocked, "alias.txt") {
		if got := request(t, handler, "/"+name); got.Code != http.StatusNotFound {
			t.Errorf("GET /%s = %d; want 404", name, got.Code)
		}
	}
	for _, name := range []string{"keys", "sql-guide.txt", "monkey.txt"} {
		if got := request(t, handler, "/"+name); got.Code != http.StatusOK {
			t.Errorf("GET /%s = %d; want 200", name, got.Code)
		}
	}
}

func TestDotfilesAllowList(t *testing.T) {
	cfg := testConfig(t)
	cfg.AllowDotfiles = []string{".nojekyll"}
	handler := NewHandler(cfg)

	if got := request(t, handler, "/.nojekyll"); got.Code != http.StatusOK {
		t.Errorf("GET /.nojekyll = %d; want 200", got.Code)
	}
	if got := request(t, handler, "/.well-known/security.txt"); got.Code != http.StatusOK {
		t.Errorf("GET /.well-known/security.txt = %d; want 200", got.Code)
	}
	if got := request(t, handler, "/.DS_Store"); got.Code != http.StatusNotFound {
		t.Errorf("GET /.DS_Store = %d; want 404", got.Code)
	}
}

func TestHardBlockedPathsCannotBeAllowed(t *testing.T) {
	cfg := testConfig(t)
	cfg.AllowDotfiles = []string{".env", ".git"}
	handler := NewHandler(cfg)

	for _, target := range []string{"/.env", "/.git/config"} {
		if got := request(t, handler, target); got.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", target, got.Code)
		}
	}
}

func TestBackslashPathSegmentsAreFiltered(t *testing.T) {
	handler := NewHandler(testConfig(t))
	for _, target := range []string{
		"/assets%5c..%5c.env",
		"/assets%5c..%5c.git%5cconfig",
		"/assets%5c.DS_Store",
	} {
		got := request(t, handler, target)
		if got.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", target, got.Code)
		}
	}
}

func TestSymlinksCannotEscapeRootOrBypassFilters(t *testing.T) {
	cfg := testConfig(t)
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	outsideGit := filepath.Join(outsideDir, ".git", "config")
	if err := os.WriteFile(outsideFile, []byte("OUTSIDE_SECRET_MARKER"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(outsideGit), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outsideGit, []byte("OUTSIDE_GIT_MARKER"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Root, ".env"), []byte("ENV_SECRET_MARKER"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Root, ".git", "config"), []byte("GIT_SECRET_MARKER"), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, target := range map[string]string{
		"leak.txt":        outsideFile,
		"innocent.txt":    ".env",
		"mygit":           ".git",
		"extdir":          outsideDir,
		"cleanlink.html":  ".env",
		"cleanlink2.html": ".git/config",
	} {
		if err := os.Symlink(target, filepath.Join(cfg.Root, name)); err != nil {
			t.Fatal(err)
		}
	}

	handler := NewHandler(cfg)
	for _, target := range []string{
		"/leak.txt",
		"/innocent.txt",
		"/mygit/config",
		"/extdir/secret.txt",
		"/cleanlink",
		"/cleanlink2",
		"/leak.txt/",
		"/innocent.txt/",
		"/mygit/config/",
		"/extdir/secret.txt/",
		"/cleanlink/",
		"/cleanlink2/",
	} {
		got := request(t, handler, target)
		if got.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d; want 404", target, got.Code)
		}
		for _, marker := range []string{"OUTSIDE_SECRET_MARKER", "OUTSIDE_GIT_MARKER", "ENV_SECRET_MARKER", "GIT_SECRET_MARKER"} {
			if strings.Contains(got.Body.String(), marker) {
				t.Errorf("GET %s leaked %q", target, marker)
			}
		}
	}
}

func TestInternalPublicSymlinksStillServe(t *testing.T) {
	cfg := testConfig(t)
	cfg.AllowDotfiles = []string{".nojekyll"}
	for name, target := range map[string]string{
		"alias.html":   "index.html",
		"alias2.html":  "page.html",
		"marker.txt":   ".nojekyll",
		"security.txt": ".well-known/security.txt",
	} {
		if err := os.Symlink(target, filepath.Join(cfg.Root, name)); err != nil {
			t.Fatal(err)
		}
	}

	handler := NewHandler(cfg)
	for _, tc := range []struct {
		target string
		body   string
	}{
		{target: "/alias", body: "home page"},
		{target: "/alias2", body: "clean page"},
		{target: "/marker.txt", body: "marker"},
		{target: "/security.txt", body: "contact"},
	} {
		got := request(t, handler, tc.target)
		if got.Code != http.StatusOK || got.Body.String() != tc.body {
			t.Errorf("GET %s = %d %q; want 200 %q", tc.target, got.Code, got.Body.String(), tc.body)
		}
	}

	got := request(t, handler, "/marker.txt/")
	if got.Code != http.StatusMovedPermanently || got.Header().Get("Location") != "/marker.txt" {
		t.Errorf("GET /marker.txt/ = %d Location %q; want 301 Location /marker.txt", got.Code, got.Header().Get("Location"))
	}
}

func TestNotFoundSymlinkCannotEscapeRoot(t *testing.T) {
	cfg := testConfig(t)
	outside := filepath.Join(t.TempDir(), "outside.html")
	if err := os.WriteFile(outside, []byte("OUTSIDE_SECRET_MARKER"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(cfg.Root, "404.html")); err != nil {
		t.Fatal(err)
	}

	got := request(t, NewHandler(cfg), "/missing")
	if got.Code != http.StatusNotFound {
		t.Errorf("GET /missing = %d; want 404", got.Code)
	}
	if strings.Contains(got.Body.String(), "OUTSIDE_SECRET_MARKER") {
		t.Errorf("GET /missing leaked the symlinked 404 page")
	}
	if !strings.Contains(got.Body.String(), "Oops! Page not found.") {
		t.Errorf("GET /missing body = %q; want built-in 404 page", got.Body.String())
	}
}

func TestPathTraversalCannotEscapeRoot(t *testing.T) {
	cfg := testConfig(t)
	outside := filepath.Join(filepath.Dir(cfg.Root), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside root"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(outside) })

	handler := NewHandler(cfg)
	for _, target := range []string{
		"/../outside.txt",
		"/../../outside.txt",
		"/..%2foutside.txt",
		"/docs/../../outside.txt",
	} {
		got := request(t, handler, target)
		if got.Code == http.StatusOK || strings.Contains(got.Body.String(), "outside root") {
			t.Errorf("GET %s = %d %q; leaked file outside root", target, got.Code, got.Body.String())
		}
	}
}

func TestOnlyGetAndHeadAreAllowed(t *testing.T) {
	handler := NewHandler(testConfig(t))
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		rec := requestMethod(t, handler, method, "/")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s / = %d; want 405", method, rec.Code)
		}
		if rec.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s / Allow = %q; want %q", method, rec.Header().Get("Allow"), "GET, HEAD")
		}
	}
	if got := requestMethod(t, handler, http.MethodHead, "/"); got.Code != http.StatusOK {
		t.Errorf("HEAD / = %d; want 200", got.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	got := request(t, NewHandler(testConfig(t)), "/")
	for name, want := range map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "SAMEORIGIN",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": "base-uri 'self'; frame-ancestors 'self'; object-src 'none'",
		"Permissions-Policy":      "camera=(), geolocation=(self), microphone=()",
	} {
		if got.Header().Get(name) != want {
			t.Errorf("%s = %q; want %q", name, got.Header().Get(name), want)
		}
	}
}
