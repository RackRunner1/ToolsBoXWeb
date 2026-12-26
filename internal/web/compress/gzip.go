package compress

import (
	"compress/gzip"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

var compressibleTypes = map[string]bool{
	"application/javascript": true,
	"application/json":       true,
	"application/xhtml+xml":  true,
	"application/xml":        true,
	"image/svg+xml":          true,
}

func Gzip(next http.Handler) http.Handler {
	// Bounds the CPU and memory spent compressing on the fly. When every slot
	// is busy, responses are sent uncompressed.
	slots := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)/2))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if !AcceptsGzip(r) || r.Header.Get("Range") != "" {
			next.ServeHTTP(w, r)
			return
		}
		base := w
		if r.Method == http.MethodHead {
			base = headResponseWriter{w}
		}
		gw := &gzipWriter{ResponseWriter: base, slots: slots}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

func AcceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		name = strings.ToLower(strings.TrimSpace(name))
		if name != "gzip" && name != "x-gzip" {
			continue
		}
		q := 1.0
		for _, param := range strings.Split(params, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(param), "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
				continue
			}
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil {
				q = parsed
			}
		}
		if q > 0 {
			return true
		}
	}
	return false
}

type headResponseWriter struct {
	http.ResponseWriter
}

func (w headResponseWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

type gzipWriter struct {
	http.ResponseWriter
	gz      *gzip.Writer
	slots   chan struct{}
	started bool
}

func (w *gzipWriter) WriteHeader(status int) {
	if w.started {
		return
	}
	w.started = true
	if compressible(w.Header(), status) && w.acquire() {
		w.Header().Del("Content-Length")
		w.Header().Set("Content-Encoding", "gzip")
		w.gz, _ = gzip.NewWriterLevel(w.ResponseWriter, gzip.BestSpeed)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *gzipWriter) Write(p []byte) (int, error) {
	if !w.started {
		w.WriteHeader(http.StatusOK)
	}
	if w.gz != nil {
		return w.gz.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

func (w *gzipWriter) close() {
	if w.gz != nil {
		w.gz.Close()
		<-w.slots
	}
}

func (w *gzipWriter) acquire() bool {
	select {
	case w.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func compressible(h http.Header, status int) bool {
	if status < http.StatusOK || status == http.StatusNoContent || status == http.StatusNotModified {
		return false
	}
	if h.Get("Content-Encoding") != "" {
		return false
	}
	mediaType, _, _ := strings.Cut(h.Get("Content-Type"), ";")
	return CompressibleType(mediaType)
}

func CompressibleType(mediaType string) bool {
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	return strings.HasPrefix(mediaType, "text/") || compressibleTypes[mediaType]
}
