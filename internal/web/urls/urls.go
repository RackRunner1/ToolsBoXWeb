package urls

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"tbxm/internal/web/security"
)

type resolver struct {
	rootReal        string
	rootFS          *os.Root
	allowedDotfiles []string
	err             error
}

func newResolver(root string, allowedDotfiles []string) *resolver {
	r := &resolver{allowedDotfiles: append([]string(nil), allowedDotfiles...)}
	realRoot, err := filepath.Abs(root)
	if err == nil {
		realRoot, err = filepath.EvalSymlinks(realRoot)
	}
	if err == nil {
		r.rootReal = realRoot
		r.rootFS, err = os.OpenRoot(realRoot)
	}
	r.err = err
	return r
}

func (r *resolver) resolve(rel string) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	fullPath := filepath.Join(r.rootReal, filepath.FromSlash(rel))
	resolved, err := filepath.EvalSymlinks(fullPath)
	if err != nil {
		return "", err
	}
	resolvedRel, err := filepath.Rel(r.rootReal, resolved)
	if err != nil {
		return "", err
	}
	if resolvedRel == ".." || strings.HasPrefix(resolvedRel, ".."+string(filepath.Separator)) || filepath.IsAbs(resolvedRel) {
		return "", errors.New("path escapes root")
	}
	if resolvedRel != "." && security.IsBlockedPath(filepath.ToSlash(resolvedRel), r.allowedDotfiles) {
		return "", errors.New("hidden path")
	}
	return resolvedRel, nil
}

func (r *resolver) isMissing(rel string) bool {
	resolvedRel, err := r.resolve(rel)
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	_, err = r.rootFS.Stat(resolvedRel)
	return errors.Is(err, fs.ErrNotExist)
}

func (r *resolver) resolvesToRegularFile(rel string) bool {
	resolvedRel, err := r.resolve(rel)
	if err != nil {
		return false
	}
	info, err := r.rootFS.Stat(resolvedRel)
	return err == nil && info.Mode().IsRegular()
}

func relativePath(urlPath string) string {
	rel := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if rel == "" {
		return "."
	}
	return rel
}

func Clean(root string, next http.Handler, allowedDotfiles ...string) http.Handler {
	res := newResolver(root, allowedDotfiles)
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
			clean := path.Clean("/" + trimmed)
			rel := relativePath(clean)
			if res.resolvesToRegularFile(rel) || res.resolvesToRegularFile(rel+".html") {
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

		rel := relativePath(p)
		if res.isMissing(rel) && res.resolvesToRegularFile(rel+".html") {
			r.URL.Path = path.Clean("/"+p) + ".html"
			r.URL.RawPath = ""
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
