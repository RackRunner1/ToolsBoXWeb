package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWriteDeadlineFollowsProgress(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range 4 {
			time.Sleep(100 * time.Millisecond)
			w.Write([]byte("chunk"))
			http.NewResponseController(w).Flush()
		}
	})
	get := func(stall, total time.Duration) (string, error) {
		srv := httptest.NewUnstartedServer(extendWriteDeadline(slow, stall, total))
		srv.Config.WriteTimeout = 150 * time.Millisecond
		srv.Start()
		defer srv.Close()
		res, err := http.Get(srv.URL)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		return string(body), err
	}

	if body, err := get(time.Second, time.Minute); err != nil || body != "chunkchunkchunkchunk" {
		t.Errorf("progressing response = %q, %v; want the full body", body, err)
	}
	if body, err := get(time.Second, 150*time.Millisecond); err == nil && body == "chunkchunkchunkchunk" {
		t.Error("response outlived the total limit")
	}
}
