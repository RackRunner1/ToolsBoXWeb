package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConditionalRequestsWithETag(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	large := bytes.Repeat([]byte("etag test "), 1<<17)
	if err := os.WriteFile(filepath.Join(cfg.Root, "large.txt"), large, 0o644); err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{"/", "/assets/site.css", "/large.txt"} {
		t.Run(target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, target, nil)
			req.Header.Set("Accept-Encoding", "gzip")
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d; want 200", target, rec.Code)
			}
			etag := rec.Header().Get("Etag")
			if etag == "" {
				t.Fatalf("GET %s has no ETag", target)
			}

			rec = httptest.NewRecorder()
			req = httptest.NewRequest(http.MethodGet, target, nil)
			req.Header.Set("Accept-Encoding", "gzip")
			req.Header.Set("If-None-Match", etag)
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotModified {
				t.Errorf("conditional GET %s = %d; want 304", target, rec.Code)
			}
			if rec.Body.Len() != 0 {
				t.Errorf("conditional GET %s body length = %d; want 0", target, rec.Body.Len())
			}
			if got := rec.Header().Get("Etag"); got != etag {
				t.Errorf("conditional GET %s ETag = %q; want %q", target, got, etag)
			}
		})
	}
}

func TestETagIsOpaque(t *testing.T) {
	handler := NewHandler(testConfig(t))
	for _, target := range []string{"/", "/assets/site.css"} {
		got := request(t, handler, target)
		etag := got.Header().Get("Etag")
		if !strings.HasPrefix(etag, `W/"`) || !strings.HasSuffix(etag, `"`) {
			t.Errorf("GET %s ETag = %q; want weak ETag", target, etag)
			continue
		}
		value := strings.TrimSuffix(strings.TrimPrefix(etag, `W/"`), `"`)
		if len(value) != 32 {
			t.Errorf("GET %s ETag value length = %d; want 32 opaque hex characters", target, len(value))
		}
		if strings.Trim(value, "0123456789abcdef") != "" {
			t.Errorf("GET %s ETag = %q; want opaque lowercase hex", target, etag)
		}
	}
}

func TestETagChangesWhenFileChanges(t *testing.T) {
	cfg := testConfig(t)
	handler := NewHandler(cfg)
	file := filepath.Join(cfg.Root, "index.html")
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}

	first := request(t, handler, "/")
	etag := first.Header().Get("Etag")
	if etag == "" {
		t.Fatal("GET / has no ETag")
	}

	if err := os.WriteFile(file, []byte("home page updated"), 0o644); err != nil {
		t.Fatal(err)
	}
	newTime := info.ModTime().Add(2 * time.Second)
	if err := os.Chtimes(file, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	second := request(t, handler, "/")
	if got := second.Header().Get("Etag"); got == etag {
		t.Errorf("ETag after edit = %q; want a new value", got)
	}
}
