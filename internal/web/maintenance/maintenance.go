package maintenance

import (
	_ "embed"
	"net/http"
	"strconv"
)

//go:embed default503.html
var defaultPage []byte

func Middleware(enabled bool, next http.Handler) http.Handler {
	if !enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Retry-After", "3600")
		w.Header().Set("Content-Length", strconv.Itoa(len(defaultPage)))
		w.WriteHeader(http.StatusServiceUnavailable)
		if r.Method != http.MethodHead {
			w.Write(defaultPage)
		}
	})
}
