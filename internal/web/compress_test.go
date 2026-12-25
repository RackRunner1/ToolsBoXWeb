package web

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func getWithHeaders(t *testing.T, handler http.Handler, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	handler.ServeHTTP(rec, req)
	return rec
}

func gunzip(t *testing.T, body []byte) string {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip: %v", err)
	}
	return string(out)
}

func TestGzipCompressesTextResponses(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	got := getWithHeaders(t, handler, "/assets/site.css", map[string]string{"Accept-Encoding": "gzip, br"})
	if got.Code != http.StatusOK {
		t.Fatalf("GET /assets/site.css = %d; want 200", got.Code)
	}
	if enc := got.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Errorf("Content-Encoding = %q; want gzip", enc)
	}
	if vary := got.Header().Get("Vary"); vary != "Accept-Encoding" {
		t.Errorf("Vary = %q; want Accept-Encoding", vary)
	}
	if body := gunzip(t, got.Body.Bytes()); body != "body { color: black }" {
		t.Errorf("decompressed body = %q; want original css", body)
	}
}

func TestGzipSkipsWhenNotAccepted(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	got := getWithHeaders(t, handler, "/assets/site.css", nil)
	if enc := got.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("Content-Encoding = %q; want none without Accept-Encoding", enc)
	}
	if got.Body.String() != "body { color: black }" {
		t.Errorf("body = %q; want plain css", got.Body.String())
	}
}

func TestGzipSkipsNonTextAndRangeRequests(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	if err := os.WriteFile(filepath.Join(cfg.Root, "image.png"), []byte("not really a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(cfg)

	got := getWithHeaders(t, handler, "/image.png", map[string]string{"Accept-Encoding": "gzip"})
	if enc := got.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("image Content-Encoding = %q; want none", enc)
	}

	got = getWithHeaders(t, handler, "/assets/site.css", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-3"})
	if enc := got.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("range Content-Encoding = %q; want none", enc)
	}
	if got.Code != http.StatusPartialContent || got.Body.String() != "body" {
		t.Errorf("range GET = %d %q; want 206 %q", got.Code, got.Body.String(), "body")
	}
}

func TestGzipPreservesContentTypeForExtensionlessFiles(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	files := map[string]string{
		"CNAME":            "hello plain text file",
		"data.webmanifest": `{"name":"x"}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(cfg.Root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for name, content := range files {
		target := "/" + name
		identity := getWithHeaders(t, handler, target, nil)
		if identity.Code != http.StatusOK || identity.Body.String() != content {
			t.Fatalf("identity GET %s = %d %q; want 200 %q", target, identity.Code, identity.Body.String(), content)
		}
		wantType := identity.Header().Get("Content-Type")
		if wantType == "" || strings.Contains(strings.ToLower(wantType), "gzip") {
			t.Fatalf("identity GET %s Content-Type = %q; want a text content type", target, wantType)
		}

		compressed := getWithHeaders(t, handler, target, map[string]string{"Accept-Encoding": "gzip"})
		if compressed.Code != http.StatusOK {
			t.Fatalf("gzip GET %s = %d; want 200", target, compressed.Code)
		}
		if ct := compressed.Header().Get("Content-Type"); ct != wantType {
			t.Errorf("gzip GET %s Content-Type = %q; want %q", target, ct, wantType)
		}
		if ce := compressed.Header().Get("Content-Encoding"); ce != "gzip" {
			t.Errorf("gzip GET %s Content-Encoding = %q; want gzip", target, ce)
		}
		if body := gunzip(t, compressed.Body.Bytes()); body != content {
			t.Errorf("gzip GET %s body = %q; want %q", target, body, content)
		}

		headReq := httptest.NewRequest(http.MethodHead, target, nil)
		headReq.Header.Set("Accept-Encoding", "gzip")
		head := httptest.NewRecorder()
		handler.ServeHTTP(head, headReq)
		if head.Code != http.StatusOK || head.Body.Len() != 0 {
			t.Errorf("HEAD %s = %d with %d bytes; want 200 without body", target, head.Code, head.Body.Len())
		}
		if ct := head.Header().Get("Content-Type"); ct != wantType {
			t.Errorf("HEAD %s Content-Type = %q; want %q", target, ct, wantType)
		}
		if ce := head.Header().Get("Content-Encoding"); ce != "gzip" {
			t.Errorf("HEAD %s Content-Encoding = %q; want gzip", target, ce)
		}
	}
}

func TestHeadMatchesGetGzipHeaders(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = true
	handler := NewHandler(cfg)

	large := bytes.Repeat([]byte("compressible text "), 1<<17)
	if err := os.WriteFile(filepath.Join(cfg.Root, "large.txt"), large, 0o644); err != nil {
		t.Fatal(err)
	}

	headers := map[string]string{"Accept-Encoding": "gzip"}
	for _, target := range []string{"/assets/site.css", "/large.txt"} {
		get := getWithHeaders(t, handler, target, headers)

		headReq := httptest.NewRequest(http.MethodHead, target, nil)
		headReq.Header.Set("Accept-Encoding", "gzip")
		head := httptest.NewRecorder()
		handler.ServeHTTP(head, headReq)

		if get.Code != http.StatusOK || head.Code != http.StatusOK {
			t.Errorf("%s GET = %d, HEAD = %d; want 200", target, get.Code, head.Code)
		}
		if enc := get.Header().Get("Content-Encoding"); enc != "gzip" {
			t.Errorf("%s GET Content-Encoding = %q; want gzip", target, enc)
		}
		for _, name := range []string{"Content-Encoding", "Content-Type", "Cache-Control", "Vary", "Last-Modified"} {
			if got, want := head.Header().Get(name), get.Header().Get(name); got != want {
				t.Errorf("%s HEAD %s = %q; want %q", target, name, got, want)
			}
		}
		if head.Body.Len() != 0 {
			t.Errorf("%s HEAD body length = %d; want 0", target, head.Body.Len())
		}
	}
}

func TestGzipDisabled(t *testing.T) {
	cfg := testConfig(t)
	cfg.Compression = false
	handler := NewHandler(cfg)

	got := getWithHeaders(t, handler, "/assets/site.css", map[string]string{"Accept-Encoding": "gzip"})
	if enc := got.Header().Get("Content-Encoding"); enc != "" {
		t.Errorf("Content-Encoding = %q; want none when compression is disabled", enc)
	}
}
