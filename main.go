package main

import (
	"log"
	"slices"
	"os"
	"sync/atomic"
	"time"

	"cbgo/app"
	"cbgo/clipboard"
	clipboardwindows "cbgo/platform/windows"
	"cbgo/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	store, err := storage.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	if result, cleanupErr := store.RunAutoCleanup(time.Now()); cleanupErr != nil {
		log.Printf("startup auto cleanup failed: %v", cleanupErr)
	} else if result.Removed > 0 {
		log.Printf("startup auto cleanup removed %d records", result.Removed)
	}

	var (
		mainWindow *application.WebviewWindow
		quitting   atomic.Bool
	)
	showMain := func() {
		activateMainWindow(mainWindow)
	}

	historyService := storage.NewHistoryService(store)
	var shortcutService *app.ShortcutService
	wailsApp := application.New(application.Options{
		Name:        "cbgo",
		Description: "A local-first Windows clipboard manager",
		Icon:        appIcon,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.cbgo.app",
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				application.InvokeAsync(showMain)
			},
		},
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

	cleanupService := app.NewCleanupService(store, wailsApp)
	wailsApp.RegisterService(application.NewService(cleanupService))
	stopCleanup := app.StartCleanupPeriodic(cleanupService)
	defer stopCleanup()

	themeManager := app.NewThemeManager(store, wailsApp)
	wailsApp.RegisterService(application.NewService(app.NewThemeService(themeManager)))

	wailsApp.RegisterService(application.NewService(app.NewAutostartService()))

	captureService := app.NewCaptureService(store, func(item clipboard.Item) {
		wailsApp.Event.Emit("clipboard:item-added", item)
		app.TriggerAutoCleanup(cleanupService)
	})
	listener, err := clipboardwindows.StartClipboardListener(captureService.Handle, store.ImagesDir(), storageService.GetImageFormat, captureService.IsPaused)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Stop()

	startHidden := slices.Contains(os.Args[1:], app.AutostartLaunchArg)
	mainWindow = newMainWindow(wailsApp, &quitting, themeManager, startHidden)
	themeManager.RegisterWindow(mainWindow)
	setupTray(wailsApp, showMain, &quitting, captureService)

	quickWindow := newQuickClipboardWindow(wailsApp, &quitting, themeManager)
	clipboardService := clipboardwindows.NewClipboardService(listener, quickWindow.Hide)
	quickWindow.clipboardService = clipboardService
	wailsApp.RegisterService(application.NewService(clipboardService))

	shortcutService = app.NewShortcutService(store, wailsApp, quickWindow.Toggle)
	wailsApp.RegisterService(application.NewService(shortcutService))
	if err := app.InitializeShortcutService(shortcutService); err != nil {
		log.Printf("initialize quick clipboard shortcut failed: %v", err)
	}

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
