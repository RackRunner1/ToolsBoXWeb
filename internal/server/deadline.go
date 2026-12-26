package server

import (
	"net/http"
	"time"
)

const (
	writeStallTimeout = 60 * time.Second
	maxResponseTime   = time.Hour
)

// extendWriteDeadline replaces a fixed limit on the whole response with a limit
// on each write, so large downloads can finish while stalled clients are still
// dropped. The total limit keeps very slow clients from holding a connection.
func extendWriteDeadline(next http.Handler, stall, total time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&deadlineWriter{
			ResponseWriter: w,
			controller:     http.NewResponseController(w),
			stall:          stall,
			end:            time.Now().Add(total),
		}, r)
	})
}

type deadlineWriter struct {
	http.ResponseWriter
	controller *http.ResponseController
	stall      time.Duration
	end        time.Time
}

func (w *deadlineWriter) Write(p []byte) (int, error) {
	deadline := time.Now().Add(w.stall)
	if deadline.After(w.end) {
		deadline = w.end
	}
	// Unsupported writers keep the server-wide WriteTimeout.
	_ = w.controller.SetWriteDeadline(deadline)
	return w.ResponseWriter.Write(p)
}

func (w *deadlineWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
