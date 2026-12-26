package files

import (
	"bytes"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
)

func TestFileErrorsAreLoggedWithoutPaths(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	lastErrorLog.Store(0)

	err := &fs.PathError{Op: "open", Path: "private/visitor-page.html", Err: syscall.EACCES}
	for range 3 {
		serveFileError(httptest.NewRecorder(), err)
	}

	got := logs.String()
	if strings.Count(got, "cannot serve file") != 1 {
		t.Errorf("logs = %q; want exactly one entry", got)
	}
	if !strings.Contains(got, "permission denied") || !strings.Contains(got, "status=403") {
		t.Errorf("logs = %q; want the cause and status", got)
	}
	if strings.Contains(got, "visitor-page") {
		t.Errorf("logs = %q; leaked the requested path", got)
	}

	logs.Reset()
	lastErrorLog.Store(0)
	rec := httptest.NewRecorder()
	serveFileError(rec, fs.ErrNotExist)
	if rec.Code != http.StatusNotFound || logs.Len() != 0 {
		t.Errorf("not found = %d, logs %q; want 404 and no log", rec.Code, logs.String())
	}
}
