package security

import (
	"net/http"
	"strings"
)

func pathSegments(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == '\\'
	})
}

func isGitSegment(segment string) bool {
	return segment == ".git"
}

func isDotfileSegment(segment string, allowed map[string]bool) bool {
	return strings.HasPrefix(segment, ".") && !allowed[segment]
}

func isEnvSegment(segment string) bool {
	name := strings.ToLower(strings.Trim(strings.TrimLeft(segment, "."), "~"))
	return name == "env" ||
		strings.HasPrefix(name, "env.") ||
		strings.HasPrefix(name, "env-") ||
		strings.HasPrefix(name, "env_") ||
		strings.HasSuffix(name, ".env") ||
		strings.Contains(name, ".env.") ||
		strings.Contains(name, ".env-") ||
		strings.Contains(name, ".env_")
}

func isSensitiveSegment(segment string) bool {
	name := strings.ToLower(segment)
	for _, suffix := range []string{"~", ".bak", ".key", ".pem", ".sql"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	for _, prefix := range []string{"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func IsBlockedPath(path string, allowed []string) bool {
	allow := make(map[string]bool, len(allowed))
	for _, name := range allowed {
		allow[name] = true
	}
	for _, segment := range pathSegments(path) {
		if isGitSegment(segment) || isEnvSegment(segment) || isSensitiveSegment(segment) || isDotfileSegment(segment, allow) {
			return true
		}
	}
	return false
}

func HideGit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, segment := range pathSegments(r.URL.Path) {
			if isGitSegment(segment) {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func HideDotfiles(next http.Handler, allowed []string) http.Handler {
	allow := make(map[string]bool, len(allowed))
	for _, name := range allowed {
		allow[name] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, segment := range pathSegments(r.URL.Path) {
			if isDotfileSegment(segment, allow) {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func AllowMethods(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func HideEnv(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, segment := range pathSegments(r.URL.Path) {
			if isEnvSegment(segment) {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func HideSensitive(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, segment := range pathSegments(r.URL.Path) {
			if isSensitiveSegment(segment) {
				w.Header().Set("Cache-Control", "no-store")
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// No script or style restrictions: they depend on the hosted site.
		w.Header().Set("Content-Security-Policy", "base-uri 'self'; frame-ancestors 'self'; object-src 'none'")
		w.Header().Set("Permissions-Policy", "camera=(), geolocation=(self), microphone=()")
		next.ServeHTTP(w, r)
	})
}
