package main

import (
	"embed"
	"net/http"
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
			w.Header().Set("Cache-Control", "private, max-age=3600")
			http.ServeFile(w, r, path)
		})
	}
}
