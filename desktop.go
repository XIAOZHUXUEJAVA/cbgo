package main

import (
	"strconv"
	"sync/atomic"
	"time"

	clipboardwindows "cbgo/platform/windows"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

const (
	quickWindowWidth  = 450
	quickWindowHeight = 625
	quickShowGrace    = 400 * time.Millisecond
)

func activateMainWindow(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	if window.IsMinimised() {
		window.UnMinimise()
	}
	window.Show()
	window.Focus()
}

func newMainWindow(wailsApp *application.App, quitting *atomic.Bool) *application.WebviewWindow {
	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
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
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		window.Hide()
		e.Cancel()
	})
	return window
}

func newQuickWindow(wailsApp *application.App, quitting *atomic.Bool) *application.WebviewWindow {
	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                       "quick-clipboard",
		Title:                      "cbgo",
		Width:                      quickWindowWidth,
		Height:                     quickWindowHeight,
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
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		window.Hide()
		e.Cancel()
	})
	return window
}

func setupTray(wailsApp *application.App, showMain func(), quitting *atomic.Bool) {
	tray := wailsApp.SystemTray.New()
	tray.SetIcon(appIcon)
	tray.SetTooltip("cbgo")
	tray.OnClick(showMain)
	trayMenu := wailsApp.NewMenu()
	trayMenu.Add("显示主窗口").OnClick(func(_ *application.Context) {
		showMain()
	})
	trayMenu.AddSeparator()
	trayMenu.Add("退出 cbgo").OnClick(func(_ *application.Context) {
		quitting.Store(true)
		wailsApp.Quit()
	})
	tray.SetMenu(trayMenu)
}

func newQuickClipboardActivator(wailsApp *application.App, quickWindow *application.WebviewWindow, clipboardService *clipboardwindows.ClipboardService) func() {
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

	return func() {
		if quickWindow.IsVisible() {
			quickShowSeq.Add(1)
			quickWindow.Hide()
			return
		}
		clipboardService.RememberForegroundWindow()
		seq := quickShowSeq.Add(1)
		quickShownAt.Store(time.Now().UnixNano())
		positionQuickWindow(wailsApp, quickWindow)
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
	}
}

func positionQuickWindow(wailsApp *application.App, win *application.WebviewWindow) {
	screen, cursor, hasCursor := quickWindowTargetScreen(wailsApp)
	if screen == nil {
		return
	}
	width, height := win.Width(), win.Height()
	if width <= 0 {
		width = quickWindowWidth
	}
	if height <= 0 {
		height = quickWindowHeight
	}
	area := screen.WorkArea
	x := area.X + (area.Width-width)/2
	y := area.Y + (area.Height-height)/2
	if hasCursor {
		x = cursor.X - width/2
		y = cursor.Y - height/2
	}
	x = clampPosition(x, area.X, area.X+area.Width-width)
	y = clampPosition(y, area.Y, area.Y+area.Height-height)
	win.SetPosition(x, y)
}

func quickWindowTargetScreen(wailsApp *application.App) (*application.Screen, application.Point, bool) {
	if cx, cy, ok := w32.GetCursorPos(); ok {
		physical := application.Point{X: cx, Y: cy}
		if screen := wailsApp.Screen.ScreenNearestPhysicalPoint(physical); screen != nil {
			return screen, wailsApp.Screen.PhysicalToDipPoint(physical), true
		}
	}
	if screen := foregroundWindowScreen(wailsApp); screen != nil {
		return screen, application.Point{}, false
	}
	return wailsApp.Screen.GetPrimary(), application.Point{}, false
}

func foregroundWindowScreen(wailsApp *application.App) *application.Screen {
	hwnd := w32.GetForegroundWindow()
	if hwnd == 0 {
		return nil
	}
	monitor := w32.MonitorFromWindow(hwnd, w32.MONITOR_DEFAULTTONEAREST)
	if monitor == 0 {
		return nil
	}
	id := strconv.Itoa(int(monitor))
	for _, screen := range wailsApp.Screen.GetAll() {
		if screen.ID == id {
			return screen
		}
	}
	return nil
}

func clampPosition(value, minValue, maxValue int) int {
	if maxValue < minValue {
		maxValue = minValue
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}
