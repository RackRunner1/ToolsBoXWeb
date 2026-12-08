package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestMaintenanceServesEveryPath(t *testing.T) {
	cfg := testConfig(t)
	cfg.Maintenance = true
	handler := NewHandler(cfg)

	for _, target := range []string{"/", "/page", "/missing", "/.env", "/.git/config", "/docs/"} {
		got := request(t, handler, target)
		if got.Code != http.StatusServiceUnavailable {
			t.Errorf("GET %s = %d; want 503", target, got.Code)
		}
		if body := got.Body.String(); !strings.Contains(body, "We'll be right back.") {
			t.Errorf("GET %s body does not contain the built-in maintenance page", target)
		}
		if ct := got.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s Content-Type = %q; want text/html", target, ct)
		}
		if cc := got.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET %s Cache-Control = %q; want no-store", target, cc)
		}
		if ra := got.Header().Get("Retry-After"); ra == "" {
			t.Errorf("GET %s missing Retry-After header", target)
		}
	}

	got := requestMethod(t, handler, http.MethodPost, "/page")
	if got.Code != http.StatusServiceUnavailable {
		t.Errorf("POST /page = %d; want 503", got.Code)
	}

	got = requestMethod(t, handler, http.MethodHead, "/page")
	if got.Code != http.StatusServiceUnavailable || got.Body.Len() != 0 {
		t.Errorf("HEAD /page = %d with %d body bytes; want 503 without body", got.Code, got.Body.Len())
	}
}

func TestMaintenanceDisabledServesSite(t *testing.T) {
	handler := NewHandler(testConfig(t))

	got := request(t, handler, "/")
	if got.Code != http.StatusOK || got.Body.String() != "home page" {
		t.Errorf("GET / = %d %q; want normal site", got.Code, got.Body.String())
	}
}
