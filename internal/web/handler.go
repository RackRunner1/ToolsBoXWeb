package web

import (
	"net/http"

	"tbxm/internal/config"
	"tbxm/internal/web/cache"
	"tbxm/internal/web/compress"
	"tbxm/internal/web/files"
	"tbxm/internal/web/maintenance"
	"tbxm/internal/web/security"
	"tbxm/internal/web/urls"
)

func NewHandler(cfg config.Config) http.Handler {
	allowedDotfiles := append([]string(nil), cfg.AllowDotfiles...)
	if cfg.AllowWellKnown {
		allowedDotfiles = append(allowedDotfiles, ".well-known")
	}

	handler := files.NewHandler(cfg.Root, cfg.Compression)
	handler = cache.Middleware(handler)
	if cfg.Compression {
		handler = compress.Gzip(handler)
	}
	handler = urls.Clean(cfg.Root, handler)
	handler = security.HideDotfiles(handler, allowedDotfiles)
	handler = security.HideEnv(handler)
	handler = security.HideGit(handler)
	handler = security.AllowMethods(handler)
	handler = maintenance.Middleware(cfg.Maintenance, handler)
	handler = security.Headers(handler)
	return handler
}
