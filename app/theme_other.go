//go:build !windows

package app

import "github.com/wailsapp/wails/v3/pkg/application"

func systemIsDark() bool {
	return false
}

func applyWindowTheme(window *application.WebviewWindow, dark bool) {
	if window == nil {
		return
	}
	if dark {
		window.SetBackgroundColour(application.NewRGB(28, 28, 30))
	} else {
		window.SetBackgroundColour(application.NewRGB(250, 250, 250))
	}
}

func listenSystemThemeChanges(*application.App, func()) {}
