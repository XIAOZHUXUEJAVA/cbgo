//go:build windows

package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func systemIsDark() bool {
	return w32.IsCurrentlyDarkMode()
}

func applyWindowTheme(window *application.WebviewWindow, dark bool) {
	if window == nil {
		return
	}
	if hwnd := uintptr(window.NativeWindow()); hwnd != 0 {
		w32.SetTheme(hwnd, dark)
	}
	if dark {
		window.SetBackgroundColour(application.NewRGB(28, 28, 30))
	} else {
		window.SetBackgroundColour(application.NewRGB(250, 250, 250))
	}
}

func listenSystemThemeChanges(wailsApp *application.App, apply func()) {
	if wailsApp == nil {
		return
	}
	wailsApp.Event.OnApplicationEvent(events.Windows.SystemThemeChanged, func(*application.ApplicationEvent) {
		if apply != nil {
			application.InvokeAsync(apply)
		}
	})
}
