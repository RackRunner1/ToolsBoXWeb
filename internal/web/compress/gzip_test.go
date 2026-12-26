package compress

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

func TestGzipFallsBackToIdentityWhenBusy(t *testing.T) {
	slots := max(1, runtime.GOMAXPROCS(0)/2)
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := Gzip(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("body"))
		if r.URL.Path == "/slow" {
			entered <- struct{}{}
			<-release
		}
	}))
	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		handler.ServeHTTP(rec, req)
		return rec
	}

	done := make(chan struct{})
	for range slots {
		go func() {
			get("/slow")
			done <- struct{}{}
		}()
		<-entered
	}

	busy := get("/")
	if enc := busy.Header().Get("Content-Encoding"); enc != "" || busy.Body.String() != "body" {
		t.Errorf("busy response = %q %q; want identity", enc, busy.Body.String())
	}

	close(release)
	for range slots {
		<-done
	}
	if enc := get("/").Header().Get("Content-Encoding"); enc != "gzip" {
		t.Errorf("Content-Encoding after release = %q; want gzip", enc)
	}
}
