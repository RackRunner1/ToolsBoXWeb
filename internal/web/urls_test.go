package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanURLsServeAndRedirect(t *testing.T) {
	handler := NewHandler(testConfig(t))

	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{name: "root index", path: "/", body: "home page"},
		{name: "clean URL", path: "/page", body: "clean page"},
		{name: "directory index", path: "/docs/", body: "docs page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := request(t, handler, tc.path)
			if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), tc.body) {
				t.Fatalf("GET %s = %d %q; want body containing %q", tc.path, got.Code, got.Body.String(), tc.body)
			}
		})
	}

	for _, tc := range []struct {
		path     string
		location string
	}{
		{path: "/page.html?lang=fr", location: "/page?lang=fr"},
		{path: "/index.html", location: "/"},
		{path: "/docs/index.html", location: "/docs/"},
		{path: "/fooindex.html", location: "/fooindex"},
	} {
		got := request(t, handler, tc.path)
		if got.Code != http.StatusMovedPermanently || got.Header().Get("Location") != tc.location {
			t.Errorf("GET %s = %d Location %q; want %d Location %q", tc.path, got.Code, got.Header().Get("Location"), http.StatusMovedPermanently, tc.location)
		}
	}
}

func TestTrailingSlashFileURLsRedirectToCanonical(t *testing.T) {
	handler := NewHandler(testConfig(t))
	for _, tc := range []struct {
		path     string
		location string
	}{
		{path: "/page.html/", location: "/page"},
		{path: "/page.html/?lang=fr", location: "/page?lang=fr"},
		{path: "/index.html/", location: "/"},
		{path: "/docs/index.html/", location: "/docs/"},
		{path: "/assets/site.css/", location: "/assets/site.css"},
		{path: "/assets/site.css/?v=1", location: "/assets/site.css?v=1"},
		{path: "/assets/site.css//", location: "/assets/site.css"},
		{path: "/page/", location: "/page"},
		{path: "/page//", location: "/page"},
	} {
		got := request(t, handler, tc.path)
		if got.Code != http.StatusMovedPermanently || got.Header().Get("Location") != tc.location {
			t.Errorf("GET %s = %d Location %q; want %d Location %q",
				tc.path, got.Code, got.Header().Get("Location"), http.StatusMovedPermanently, tc.location)
		}
	}

	for _, target := range []string{"/", "/page", "/docs/", "/assets/site.css"} {
		if got := request(t, handler, target); got.Code != http.StatusOK {
			t.Errorf("GET %s = %d; want 200", target, got.Code)
		}
	}
	if got := request(t, handler, "/missing/"); got.Code != http.StatusNotFound {
		t.Errorf("GET /missing/ = %d; want 404", got.Code)
	}
}

func TestDirectoryRedirectEscapesLocation(t *testing.T) {
	cfg := testConfig(t)
	for _, name := range []string{"q?mark", "hash#tag", `back\slash`, "space name"} {
		if err := os.Mkdir(filepath.Join(cfg.Root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	handler := NewHandler(cfg)

	for _, tc := range []struct {
		path     string
		location string
	}{
		{path: "/q%3Fmark", location: "q%3Fmark/"},
		{path: "/q%3Fmark?lang=fr", location: "q%3Fmark/?lang=fr"},
		{path: "/hash%23tag", location: "hash%23tag/"},
		{path: "/back%5Cslash", location: "back%5Cslash/"},
		{path: "/space%20name", location: "space%20name/"},
	} {
		got := request(t, handler, tc.path)
		if got.Code != http.StatusMovedPermanently || got.Header().Get("Location") != tc.location {
			t.Errorf("GET %s = %d Location %q; want %d Location %q", tc.path, got.Code, got.Header().Get("Location"), http.StatusMovedPermanently, tc.location)
		}
	}
}
