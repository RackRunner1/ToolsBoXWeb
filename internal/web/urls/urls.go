package urls

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func Clean(root string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "" {
			p = "/"
		}
		if p == "/" {
			next.ServeHTTP(w, r)
			return
		}
		if strings.ContainsRune(p, '\x00') {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}

		if strings.HasSuffix(p, "/") {
			trimmed := strings.TrimRight(p, "/")
			if strings.HasSuffix(trimmed, ".html") {
				redirectCleanHTML(w, r, trimmed)
				return
			}
			if clean := path.Clean("/" + trimmed); resolvesToFile(root, clean) {
				redirectToPath(w, r, clean)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		if strings.HasSuffix(p, ".html") {
			redirectCleanHTML(w, r, p)
			return
		}

		fp := filepath.Join(root, filepath.Clean("/"+p))
		if _, err := os.Stat(fp); errors.Is(err, fs.ErrNotExist) {
			if info, err := os.Stat(fp + ".html"); err == nil && info.Mode().IsRegular() {
				r.URL.Path = path.Clean("/"+p) + ".html"
				r.URL.RawPath = ""
			}
		}
		next.ServeHTTP(w, r)
	})
}

func redirectCleanHTML(w http.ResponseWriter, r *http.Request, p string) {
	target := strings.TrimSuffix(p, ".html")
	if path.Base(p) == "index.html" {
		target = strings.TrimSuffix(p, "index.html")
	}
	target = path.Clean(target)
	if path.Base(p) == "index.html" && target != "/" {
		target += "/"
	}
	redirectToPath(w, r, target)
}

func redirectToPath(w http.ResponseWriter, r *http.Request, target string) {
	u := *r.URL
	u.Path = target
	u.RawPath = ""
	http.Redirect(w, r, u.String(), http.StatusMovedPermanently)
}

func resolvesToFile(root, cleanPath string) bool {
	fp := filepath.Join(root, filepath.FromSlash(cleanPath))
	if info, err := os.Stat(fp); err == nil {
		return !info.IsDir()
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	info, err := os.Stat(fp + ".html")
	return err == nil && info.Mode().IsRegular()
}
