package main

import (
	"embed"
	"log"
	"net/http"
	"strings"

	"clipboard-manager/app"
	"clipboard-manager/clipboard"
	clipboardwindows "clipboard-manager/platform/windows"
	"clipboard-manager/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	store, err := storage.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	historyService := storage.NewHistoryService(store)
	var shortcutService *app.ShortcutService
	wailsApp := application.New(application.Options{
		Name:        "Clipboard Manager",
		Description: "A local-first Windows clipboard manager",
		Services: []application.Service{
			application.NewService(historyService),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: clipboardImageMiddleware(store),
		},
		ErrorHandler: func(err error) {
			if shortcutService == nil || !app.HandleStartupRegistrationFailure(shortcutService, err.Error()) {
				log.Printf("wails error: %v", err)
			}
		},
	})

	captureService := app.NewCaptureService(store, func(item clipboard.Item) {
		wailsApp.Event.Emit("clipboard:item-added", item)
	})
	listener, err := clipboardwindows.StartClipboardListener(captureService.Handle)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Stop()

	var quickWindow *application.WebviewWindow
	clipboardService := clipboardwindows.NewClipboardService(listener, func() {
		if quickWindow != nil {
			quickWindow.Hide()
		}
	})
	wailsApp.RegisterService(application.NewService(clipboardService))

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "Clipboard Manager",
		Width:            1100,
		Height:           720,
		MinWidth:         860,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(250, 250, 250),
		URL:              "/",
	})

	quickWindow = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "quick-clipboard",
		Title:                      "Quick Clipboard",
		Width:                      450,
		Height:                     625,
		MinWidth:                   380,
		MinHeight:                  480,
		AlwaysOnTop:                true,
		Hidden:                     true,
		HideOnFocusLost:            true,
		HideOnEscape:               true,
		BackgroundColour:           application.NewRGB(250, 250, 250),
		DefaultContextMenuDisabled: true,
		URL:                        "/#/quick",
	})

	shortcutService = app.NewShortcutService(store, wailsApp, func() {
		if quickWindow.IsVisible() {
			quickWindow.Hide()
			return
		}
		clipboardService.RememberForegroundWindow()
		quickWindow.Show()
		quickWindow.Focus()
	})
	wailsApp.RegisterService(application.NewService(shortcutService))
	if err := app.InitializeShortcutService(shortcutService); err != nil {
		log.Printf("initialize quick clipboard shortcut failed: %v", err)
	}

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}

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
