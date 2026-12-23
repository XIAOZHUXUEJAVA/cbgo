package main

import (
	"embed"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"cbgo/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var appIcon []byte

func clipboardImageMiddleware(store *storage.Store) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if id, ok := strings.CutPrefix(r.URL.Path, "/clipboard-thumbnail/"); ok {
				serveClipboardThumbnail(w, r, store, id)
				return
			}
			id, ok := strings.CutPrefix(r.URL.Path, "/clipboard-image/")
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			if id == "" || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
				http.NotFound(w, r)
				return
			}
			path, err := store.ImagePath(id)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".jpg", ".jpeg":
				w.Header().Set("Content-Type", "image/jpeg")
			case ".bmp":
				w.Header().Set("Content-Type", "image/bmp")
			case ".gif":
				w.Header().Set("Content-Type", "image/gif")
			case ".png":
				w.Header().Set("Content-Type", "image/png")
			}
			w.Header().Set("Cache-Control", "private, max-age=3600")
			http.ServeFile(w, r, path)
		})
	}
}

func serveClipboardThumbnail(w http.ResponseWriter, r *http.Request, store *storage.Store, id string) {
	if id == "" || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	thumbnail, err := store.Thumbnail(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("Content-Length", strconv.Itoa(len(thumbnail)))
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(thumbnail)
}
