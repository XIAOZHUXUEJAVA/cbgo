package main

import (
	"embed"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"cbgo/app"
	"cbgo/clipboard"
	clipboardwindows "cbgo/platform/windows"
	"cbgo/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var appIcon []byte

func main() {
	store, err := storage.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	historyService := storage.NewHistoryService(store)
	var shortcutService *app.ShortcutService
	wailsApp := application.New(application.Options{
		Name:        "cbgo",
		Description: "A local-first Windows clipboard manager",
		Icon:        appIcon,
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

	storageService := app.NewStorageService(store, wailsApp)
	wailsApp.RegisterService(application.NewService(storageService))

	captureService := app.NewCaptureService(store, func(item clipboard.Item) {
		wailsApp.Event.Emit("clipboard:item-added", item)
	})
	listener, err := clipboardwindows.StartClipboardListener(captureService.Handle, store.ImagesDir())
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
		Title:            "cbgo",
		Width:            1100,
		Height:           720,
		MinWidth:         860,
		MinHeight:        560,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGB(250, 250, 250),
		Windows: application.WindowsWindow{
			BackdropType: application.Mica,
			Theme:        application.Light,
		},
		URL: "/",
	})

	quickWindow = wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "quick-clipboard",
		Title:                      "cbgo",
		Width:                      450,
		Height:                     625,
		MinWidth:                   380,
		MinHeight:                  480,
		AlwaysOnTop:                true,
		Hidden:                     true,
		Frameless:                  true,
		HideOnEscape:               true,
		BackgroundType:             application.BackgroundTypeTranslucent,
		BackgroundColour:           application.NewRGB(255, 255, 255),
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			BackdropType: application.Mica,
			Theme:        application.Light,
		},
		URL: "/#/quick",
	})

	const quickShowGrace = 400 * time.Millisecond
	var quickShowSeq atomic.Int64
	var quickShownAt atomic.Int64

	quickWindow.OnWindowEvent(events.Common.WindowLostFocus, func(_ *application.WindowEvent) {
		seq := quickShowSeq.Load()
		go func() {
			elapsed := time.Since(time.Unix(0, quickShownAt.Load()))
			wait := 150 * time.Millisecond
			if elapsed < quickShowGrace {
				wait = quickShowGrace - elapsed
			}
			time.Sleep(wait)
			if quickShowSeq.Load() != seq || !quickWindow.IsVisible() {
				return
			}
			if foregroundHWND() == uintptr(quickWindow.NativeWindow()) {
				return
			}
			quickWindow.Hide()
		}()
	})

	shortcutService = app.NewShortcutService(store, wailsApp, func() {
		if quickWindow.IsVisible() {
			quickShowSeq.Add(1)
			quickWindow.Hide()
			return
		}
		clipboardService.RememberForegroundWindow()
		seq := quickShowSeq.Add(1)
		quickShownAt.Store(time.Now().UnixNano())
		quickWindow.Show()
		hwnd := uintptr(quickWindow.NativeWindow())
		for attempt := 0; attempt < 4; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*60) * time.Millisecond)
			}
			if forceQuickWindowForeground(hwnd) {
				break
			}
		}
		quickWindow.Focus()
		go func() {
			time.Sleep(80 * time.Millisecond)
			if quickShowSeq.Load() != seq || !quickWindow.IsVisible() || foregroundHWND() != hwnd {
				return
			}
			quickWindow.Focus()
		}()
	})
	wailsApp.RegisterService(application.NewService(shortcutService))
	if err := app.InitializeShortcutService(shortcutService); err != nil {
		log.Printf("initialize quick clipboard shortcut failed: %v", err)
	}

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}

const (
	swShow        = 5
	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpShowWindow = 0x0040
	hwndTopmost   = ^uintptr(0)
)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	user32                    = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procGetCurrentThreadID    = kernel32.NewProc("GetCurrentThreadId")
	procAttachThreadInput     = user32.NewProc("AttachThreadInput")
	procShowWindow            = user32.NewProc("ShowWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
)

func foregroundHWND() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

func forceQuickWindowForeground(hwnd uintptr) bool {
	activated := false
	application.InvokeSync(func() {
		foreground := foregroundHWND()
		if foreground == hwnd {
			activated = true
			return
		}
		currentThread, _, _ := procGetCurrentThreadID.Call()
		foregroundThread, _, _ := procGetWindowThreadProcID.Call(foreground)
		attached := false
		if foregroundThread != 0 && foregroundThread != currentThread {
			if ok, _, _ := procAttachThreadInput.Call(currentThread, foregroundThread, 1); ok != 0 {
				attached = true
			}
		}
		procShowWindow.Call(hwnd, swShow)
		procBringWindowToTop.Call(hwnd)
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
		procSetForegroundWindow.Call(hwnd)
		if attached {
			procAttachThreadInput.Call(currentThread, foregroundThread, 0)
		}
		activated = foregroundHWND() == hwnd
	})
	return activated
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
