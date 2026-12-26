package files

import (
	"bytes"
	"compress/gzip"
	"container/list"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"tbxm/internal/web/compress"
	"tbxm/internal/web/security"
)

//go:embed default404.html
var defaultNotFoundPage []byte

const (
	maxCachedFileSize    = 1 << 20
	defaultMaxCacheBytes = 32 << 20
)

type cacheEntry struct {
	key         string
	modTime     time.Time
	size        int64
	mode        fs.FileMode
	version     fileVersion
	contentType string
	data        []byte
	gzip        []byte
	bytes       int64
	element     *list.Element
}

type handler struct {
	root            string
	rootReal        string
	rootFS          *os.Root
	rootErr         error
	allowedDotfiles []string
	compression     bool
	maxCacheBytes   int64

	mu         sync.Mutex
	entries    map[string]*cacheEntry
	lru        *list.List
	totalBytes int64
}

var (
	errHiddenPath   = errors.New("hidden path")
	errPathEscape   = errors.New("path escapes root")
	errOpenedChange = errors.New("opened file changed")
)

func NewHandler(root string, compression bool, allowedDotfiles ...string) http.Handler {
	return newHandler(root, compression, defaultMaxCacheBytes, allowedDotfiles...)
}

func newHandler(root string, compression bool, maxCacheBytes int64, allowedDotfiles ...string) *handler {
	h := &handler{
		root:            root,
		allowedDotfiles: append([]string(nil), allowedDotfiles...),
		compression:     compression,
		maxCacheBytes:   maxCacheBytes,
		entries:         make(map[string]*cacheEntry),
		lru:             list.New(),
	}

	realRoot, err := filepath.Abs(root)
	if err == nil {
		realRoot, err = filepath.EvalSymlinks(realRoot)
	}
	if err == nil {
		h.rootReal = realRoot
		h.rootFS, err = os.OpenRoot(realRoot)
	}
	h.rootErr = err
	return h
}

func (h *handler) validateResolved(resolved string) (string, error) {
	resolvedRel, err := filepath.Rel(h.rootReal, resolved)
	if err != nil {
		return "", err
	}
	if resolvedRel == ".." || strings.HasPrefix(resolvedRel, ".."+string(filepath.Separator)) || filepath.IsAbs(resolvedRel) {
		return "", errPathEscape
	}
	if resolvedRel != "." && security.IsBlockedPath(filepath.ToSlash(resolvedRel), h.allowedDotfiles) {
		return "", errHiddenPath
	}
	return resolvedRel, nil
}

func (h *handler) resolvePath(rel string) (string, error) {
	fullPath := filepath.Join(h.rootReal, filepath.FromSlash(rel))
	resolved, err := filepath.EvalSymlinks(fullPath)
	if err != nil {
		return "", err
	}
	return h.validateResolved(resolved)
}

func (h *handler) openValidated(rel string) (*os.File, string, error) {
	// O_NONBLOCK keeps a FIFO from blocking the request until a writer shows up.
	f, err := h.rootFS.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, "", err
	}
	realPath, err := openedFilePath(f)
	if err != nil {
		f.Close()
		return nil, "", err
	}
	resolvedRel, err := h.validateResolved(realPath)
	if err != nil {
		f.Close()
		return nil, "", err
	}
	return f, resolvedRel, nil
}

func isNotFoundError(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, errHiddenPath) || errors.Is(err, errPathEscape) || errors.Is(err, errOpenedChange)
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	urlPath := r.URL.Path
	if urlPath == "" {
		urlPath = "/"
	}
	if strings.ContainsRune(urlPath, '\x00') {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if h.rootErr != nil {
		serveFileError(w, h.rootErr)
		return
	}

	rel := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if rel == "" {
		rel = "."
	}

	resolvedRel, err := h.resolvePath(rel)
	if err != nil {
		if isNotFoundError(err) {
			h.remove(filepath.Join(h.root, filepath.FromSlash(rel)))
			h.serveNotFound(w, r)
			return
		}
		serveFileError(w, err)
		return
	}

	info, err := h.rootFS.Stat(resolvedRel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			h.remove(filepath.Join(h.root, filepath.FromSlash(resolvedRel)))
			h.serveNotFound(w, r)
			return
		}
		serveFileError(w, err)
		return
	}

	if !info.IsDir() && strings.HasSuffix(urlPath, "/") {
		h.serveNotFound(w, r)
		return
	}

	if info.IsDir() {
		if !strings.HasSuffix(urlPath, "/") {
			redirectToSlash(w, r)
			return
		}
		indexPath := path.Join(rel, "index.html")
		resolvedIndex, err := h.resolvePath(indexPath)
		if err != nil {
			if isNotFoundError(err) {
				h.serveNotFound(w, r)
				return
			}
			serveFileError(w, err)
			return
		}
		indexInfo, err := h.rootFS.Stat(resolvedIndex)
		if err != nil || !indexInfo.Mode().IsRegular() {
			h.serveNotFound(w, r)
			return
		}
		resolvedRel = resolvedIndex
		info = indexInfo
	} else if !info.Mode().IsRegular() {
		h.serveNotFound(w, r)
		return
	}

	h.serveFile(w, r, resolvedRel)
}

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, resolvedRel string) {
	f, resolvedRel, err := h.openValidated(resolvedRel)
	if err != nil {
		if isNotFoundError(err) {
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

	fsPath := filepath.Join(h.root, filepath.FromSlash(resolvedRel))
	if liveInfo.Size() > maxCachedFileSize {
		h.remove(fsPath)
		serveDiskFile(w, r, liveInfo, f)
		return
	}

	if entry := h.lookup(fsPath, liveInfo); entry != nil {
		h.writeEntry(w, r, liveInfo.Name(), entry)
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
		serveDiskFile(w, r, liveInfo, f)
		return
	}

	contentType := contentTypeFor(liveInfo.Name(), data)
	entry := &cacheEntry{
		modTime:     liveInfo.ModTime(),
		size:        int64(len(data)),
		mode:        liveInfo.Mode(),
		version:     versionOf(liveInfo),
		contentType: contentType,
		data:        data,
		bytes:       int64(len(data)),
	}
	if h.compression && compress.CompressibleType(mediaType(contentType)) {
		if gz, err := gzipBytes(data); err == nil {
			entry.gzip = gz
			entry.bytes += int64(len(gz))
		}
	}

	h.store(fsPath, entry)
	h.writeEntry(w, r, liveInfo.Name(), entry)
}

func (h *handler) lookup(fsPath string, info os.FileInfo) *cacheEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry := h.entries[fsPath]
	if entry == nil {
		return nil
	}
	if !entry.modTime.Equal(info.ModTime()) || entry.size != info.Size() || entry.mode != info.Mode() || entry.version != versionOf(info) {
		h.removeLocked(fsPath)
		return nil
	}
	h.lru.MoveToFront(entry.element)
	return entry
}

func (h *handler) store(fsPath string, entry *cacheEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(fsPath)
	if entry.bytes > h.maxCacheBytes {
		return
	}
	for h.totalBytes+entry.bytes > h.maxCacheBytes && h.lru.Len() > 0 {
		oldest := h.lru.Back()
		victim := oldest.Value.(*cacheEntry)
		h.lru.Remove(oldest)
		victim.element = nil
		delete(h.entries, victim.key)
		h.totalBytes -= victim.bytes
	}
	entry.key = fsPath
	entry.element = h.lru.PushFront(entry)
	h.entries[fsPath] = entry
	h.totalBytes += entry.bytes
}

func (h *handler) remove(fsPath string) {
	h.mu.Lock()
	h.removeLocked(fsPath)
	h.mu.Unlock()
}

func (h *handler) removeLocked(fsPath string) {
	entry, ok := h.entries[fsPath]
	if !ok {
		return
	}
	delete(h.entries, fsPath)
	if entry.element != nil {
		h.lru.Remove(entry.element)
		entry.element = nil
	}
	h.totalBytes -= entry.bytes
}

func (h *handler) writeEntry(w http.ResponseWriter, r *http.Request, name string, entry *cacheEntry) {
	w.Header().Set("Content-Type", entry.contentType)
	w.Header().Set("Etag", etagFor(entry.modTime, entry.size, entry.version))
	content := entry.data
	if entry.gzip != nil && r.Header.Get("Range") == "" && compress.AcceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		content = entry.gzip
	}
	http.ServeContent(w, r, name, entry.modTime, bytes.NewReader(content))
}

func serveDiskFile(w http.ResponseWriter, r *http.Request, info os.FileInfo, f *os.File) {
	w.Header().Set("Etag", etagFor(info.ModTime(), info.Size(), versionOf(info)))
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func etagFor(modTime time.Time, size int64, version fileVersion) string {
	h := sha256.New()
	h.Write([]byte("tbxm-file-etag-v1\x00"))
	h.Write([]byte(strconv.FormatInt(modTime.UnixNano(), 16)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatInt(size, 16)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatInt(version.ctime, 16)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatUint(version.ino, 16)))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatUint(version.dev, 16)))
	sum := h.Sum(nil)
	return `W/"` + hex.EncodeToString(sum[:16]) + `"`
}

func (h *handler) serveNotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if h.rootFS != nil {
		if page, _, err := h.openValidated("404.html"); err == nil {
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
	}

	w.Header().Set("Content-Length", strconv.Itoa(len(defaultNotFoundPage)))
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		w.Write(defaultNotFoundPage)
	}
}

func redirectToSlash(w http.ResponseWriter, r *http.Request) {
	target := (&url.URL{
		Path:     path.Base(r.URL.Path) + "/",
		RawQuery: r.URL.RawQuery,
	}).String()
	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusMovedPermanently)
}

func serveFileError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, fs.ErrPermission):
		status = http.StatusForbidden
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		status = http.StatusNotFound
	}
	if status != http.StatusNotFound {
		logFileError(status, err)
	}
	http.Error(w, http.StatusText(status), status)
}

var lastErrorLog atomic.Int64

// logFileError records at most one error per minute. It drops the file path,
// which comes from the request URL and would amount to visitor logging.
func logFileError(status int, err error) {
	now := time.Now().UnixNano()
	last := lastErrorLog.Load()
	if now-last < int64(time.Minute) || !lastErrorLog.CompareAndSwap(last, now) {
		return
	}
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = fmt.Errorf("%s: %w", pathErr.Op, pathErr.Err)
	}
	slog.Error("cannot serve file", "status", status, "error", err)
}

func contentTypeFor(name string, data []byte) string {
	contentType := mime.TypeByExtension(filepath.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	return contentType
}

func mediaType(contentType string) string {
	mediaType, _, _ := strings.Cut(contentType, ";")
	return mediaType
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
