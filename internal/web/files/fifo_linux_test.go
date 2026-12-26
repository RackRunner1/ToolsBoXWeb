package files

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFIFONotFoundPageDoesNotBlock(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "404.html"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(root, false)

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("request blocked on a FIFO 404.html")
	}
	if rec.Code != http.StatusNotFound || rec.Body.String() != string(defaultNotFoundPage) {
		t.Errorf("GET /missing = %d; want the built-in 404 page", rec.Code)
	}
}
