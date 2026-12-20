package files

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"tbxm/internal/web/compress"
)

//go:embed default404.html
var defaultNotFoundPage []byte

const (
	// Files larger than this are streamed from disk instead of cached in memory.
	maxCachedFileSize = 1 << 20
	// Upper bound for the total memory used by the file cache.
	maxCacheBytes = 32 << 20
)

type cacheEntry struct {
	modTime time.Time
	size    int64
	data    []byte
	gzip    []byte
	bytes   int64
}

type handler struct {
	root        string
	compression bool

	mu         sync.RWMutex
	entries    map[string]*cacheEntry
	totalBytes int64
}

func NewHandler(root string, compression bool) http.Handler {
	return &handler{
		root:        root,
		compression: compression,
		entries:     make(map[string]*cacheEntry),
	}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	urlPath := r.URL.Path
	if urlPath == "" {
		urlPath = "/"
	}

	fsPath := filepath.Join(h.root, filepath.FromSlash(path.Clean("/"+urlPath)))
	info, err := os.Stat(fsPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			h.remove(fsPath)
			h.serveNotFound(w, r)
			return
		}
		serveFileError(w, err)
		return
	}

	if info.IsDir() {
		if !strings.HasSuffix(urlPath, "/") {
			redirectToSlash(w, r)
			return
		}
		indexPath := filepath.Join(fsPath, "index.html")
		indexInfo, err := os.Stat(indexPath)
		if err != nil || !indexInfo.Mode().IsRegular() {
			h.serveNotFound(w, r)
			return
		}
		fsPath = indexPath
		info = indexInfo
	} else if !info.Mode().IsRegular() {
		h.serveNotFound(w, r)
		return
	}

	h.serveFile(w, r, fsPath, info)
}

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, fsPath string, info os.FileInfo) {
	if info.Size() <= maxCachedFileSize {
		// A cached entry stays valid only while both mtime and size match:
		// if either one changes, the entry is invalidated.
		if entry := h.lookup(fsPath, info); entry != nil {
			h.writeEntry(w, r, info.Name(), entry)
			return
		}
	} else {
		h.remove(fsPath)
	}

	f, err := os.Open(fsPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			h.remove(fsPath)
			h.serveNotFound(w, r)
			return
		}
		serveFileError(w, err)
		return
	}
	defer f.Close()

	liveInfo, err := f.Stat()
	if err != nil {
		serveFileError(w, err)
		return
	}
	if !liveInfo.Mode().IsRegular() {
		h.serveNotFound(w, r)
		return
	}
	if liveInfo.Size() > maxCachedFileSize {
		h.remove(fsPath)
		http.ServeContent(w, r, liveInfo.Name(), liveInfo.ModTime(), f)
		return
	}

	data, err := io.ReadAll(io.LimitReader(f, maxCachedFileSize+1))
	if err != nil {
		serveFileError(w, err)
		return
	}
	if int64(len(data)) > maxCachedFileSize {
		h.remove(fsPath)
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			serveFileError(w, err)
			return
		}
		http.ServeContent(w, r, liveInfo.Name(), liveInfo.ModTime(), f)
		return
	}

	entry := &cacheEntry{
		modTime: liveInfo.ModTime(),
		size:    int64(len(data)),
		data:    data,
		bytes:   int64(len(data)),
	}
	if h.compression && compressibleContent(liveInfo.Name(), data) {
		if gz, err := gzipBytes(data); err == nil {
			entry.gzip = gz
			entry.bytes += int64(len(gz))
		}
	}

	h.store(fsPath, entry)
	h.writeEntry(w, r, liveInfo.Name(), entry)
}

func (h *handler) lookup(fsPath string, info os.FileInfo) *cacheEntry {
	h.mu.RLock()
	entry := h.entries[fsPath]
	h.mu.RUnlock()
	if entry == nil {
		return nil
	}
	if !entry.modTime.Equal(info.ModTime()) || entry.size != info.Size() {
		h.removeIfSame(fsPath, entry)
		return nil
	}
	return entry
}

func (h *handler) store(fsPath string, entry *cacheEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old, ok := h.entries[fsPath]; ok {
		h.totalBytes -= old.bytes
		delete(h.entries, fsPath)
	}
	if entry.bytes > maxCacheBytes || h.totalBytes+entry.bytes > maxCacheBytes {
		return
	}
	h.entries[fsPath] = entry
	h.totalBytes += entry.bytes
}

func (h *handler) remove(fsPath string) {
	h.mu.Lock()
	if old, ok := h.entries[fsPath]; ok {
		h.totalBytes -= old.bytes
		delete(h.entries, fsPath)
	}
	h.mu.Unlock()
}

func (h *handler) removeIfSame(fsPath string, entry *cacheEntry) {
	h.mu.Lock()
	if h.entries[fsPath] == entry {
		h.totalBytes -= entry.bytes
		delete(h.entries, fsPath)
	}
	h.mu.Unlock()
}

func (h *handler) writeEntry(w http.ResponseWriter, r *http.Request, name string, entry *cacheEntry) {
	content := entry.data
	if entry.gzip != nil && r.Method != http.MethodHead && r.Header.Get("Range") == "" && compress.AcceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		content = entry.gzip
	}
	http.ServeContent(w, r, name, entry.modTime, bytes.NewReader(content))
}

func (h *handler) serveNotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if page, err := os.Open(filepath.Join(h.root, "404.html")); err == nil {
		defer page.Close()
		if info, err := page.Stat(); err == nil && info.Mode().IsRegular() {
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
			w.WriteHeader(http.StatusNotFound)
			if r.Method != http.MethodHead {
				io.Copy(w, page)
			}
			return
		}
	}

	w.Header().Set("Content-Length", strconv.Itoa(len(defaultNotFoundPage)))
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		w.Write(defaultNotFoundPage)
	}
}

func redirectToSlash(w http.ResponseWriter, r *http.Request) {
	target := path.Base(r.URL.Path) + "/"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusMovedPermanently)
}

func serveFileError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, fs.ErrPermission):
		status = http.StatusForbidden
	case errors.Is(err, fs.ErrNotExist):
		status = http.StatusNotFound
	}
	http.Error(w, http.StatusText(status), status)
}

func compressibleContent(name string, data []byte) bool {
	contentType := mime.TypeByExtension(filepath.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	mediaType, _, _ := strings.Cut(contentType, ";")
	return compress.CompressibleType(mediaType)
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := gz.Write(data); err != nil {
		gz.Close()
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
