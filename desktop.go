package main

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"cbgo/app"
	clipboardwindows "cbgo/platform/windows"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

const (
	quickWindowWidth       = 450
	quickWindowHeight      = 625
	quickShowGrace         = 400 * time.Millisecond
	quickWindowIdleTimeout = 30 * time.Second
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

func newMainWindow(wailsApp *application.App, quitting *atomic.Bool, themeManager *app.ThemeManager, startHidden bool) *application.WebviewWindow {
	theme := application.Light
	background := application.NewRGB(250, 250, 250)
	if themeManager != nil {
		theme = themeManager.WindowTheme()
		background = themeManager.WindowBackgroundColour()
	}
	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "cbgo",
		Width:            1100,
		Height:           720,
		MinWidth:         860,
		MinHeight:        560,
		Hidden:           startHidden,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: background,
		Windows: application.WindowsWindow{
			BackdropType: application.Mica,
			Theme:        theme,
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

// quickClipboardWindow owns the floating quick clipboard window. The window
// and its WebView are created on first use and released after it stays hidden
// for a while, so an unused quick clipboard costs no extra renderer process.
type quickClipboardWindow struct {
	app              *application.App
	quitting         *atomic.Bool
	themeManager     *app.ThemeManager
	clipboardService *clipboardwindows.ClipboardService

	createMu     sync.Mutex
	mu           sync.Mutex
	window       *application.WebviewWindow
	showSeq      int64
	shownAt      time.Time
	destroyTimer *time.Timer
}

func newQuickClipboardWindow(wailsApp *application.App, quitting *atomic.Bool, themeManager *app.ThemeManager) *quickClipboardWindow {
	return &quickClipboardWindow{app: wailsApp, quitting: quitting, themeManager: themeManager}
}

func (q *quickClipboardWindow) Toggle() {
	window := q.ensureWindow()
	if window == nil {
		return
	}
	if window.IsVisible() {
		q.hide(window)
		return
	}
	q.show(window)
}

func (q *quickClipboardWindow) ensureWindow() *application.WebviewWindow {
	q.createMu.Lock()
	defer q.createMu.Unlock()

	q.mu.Lock()
	window := q.window
	q.mu.Unlock()
	if window != nil {
		return window
	}
	return q.createWindow()
}

func (q *quickClipboardWindow) Hide() {
	q.mu.Lock()
	window := q.window
	q.mu.Unlock()
	if window != nil {
		q.hide(window)
	}
}

func (q *quickClipboardWindow) createWindow() *application.WebviewWindow {
	theme := application.Light
	background := application.NewRGB(255, 255, 255)
	if q.themeManager != nil {
		theme = q.themeManager.WindowTheme()
		background = q.themeManager.WindowBackgroundColour()
	}
	window := q.app.Window.NewWithOptions(application.WebviewWindowOptions{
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
		BackgroundColour:           background,
		DefaultContextMenuDisabled: true,
		Windows: application.WindowsWindow{
			BackdropType: application.Mica,
			Theme:        theme,
		},
		URL: "/#/quick",
	})
	if window == nil {
		return nil
	}
	if q.themeManager != nil {
		q.themeManager.RegisterWindow(window)
	}
	q.mu.Lock()
	q.window = window
	q.mu.Unlock()
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if q.quitting.Load() {
			return
		}
		q.mu.Lock()
		mine := q.window == window
		q.mu.Unlock()
		if !mine {
			return
		}
		q.hide(window)
		e.Cancel()
	})
	window.OnWindowEvent(events.Common.WindowLostFocus, func(_ *application.WindowEvent) {
		q.handleLostFocus(window)
	})
	window.OnWindowEvent(events.Common.WindowHide, func(_ *application.WindowEvent) {
		q.scheduleDestroy(window)
	})
	return window
}

func (q *quickClipboardWindow) show(window *application.WebviewWindow) {
	if q.clipboardService != nil {
		q.clipboardService.RememberForegroundWindow()
	}
	q.mu.Lock()
	if q.window != window {
		q.mu.Unlock()
		return
	}
	if q.destroyTimer != nil {
		q.destroyTimer.Stop()
		q.destroyTimer = nil
	}
	q.showSeq++
	seq := q.showSeq
	q.shownAt = time.Now()
	q.mu.Unlock()

	positionQuickWindow(q.app, window)
	window.Show()
	q.cancelDestroy(window)
	hwnd := uintptr(window.NativeWindow())
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*60) * time.Millisecond)
		}
		if forceQuickWindowForeground(hwnd) {
			break
		}
	}
	window.Focus()
	go func() {
		time.Sleep(80 * time.Millisecond)
		q.mu.Lock()
		current := q.window == window && q.showSeq == seq
		q.mu.Unlock()
		if !current || !window.IsVisible() || foregroundHWND() != hwnd {
			return
		}
		window.Focus()
	}()
}

func (q *quickClipboardWindow) hide(window *application.WebviewWindow) {
	q.mu.Lock()
	if q.window != window {
		q.mu.Unlock()
		return
	}
	q.showSeq++
	q.mu.Unlock()
	window.Hide()
}

func (q *quickClipboardWindow) cancelDestroy(window *application.WebviewWindow) {
	q.mu.Lock()
	if q.window == window && q.destroyTimer != nil {
		q.destroyTimer.Stop()
		q.destroyTimer = nil
	}
	q.mu.Unlock()
}

func (q *quickClipboardWindow) handleLostFocus(window *application.WebviewWindow) {
	q.mu.Lock()
	seq := q.showSeq
	elapsed := time.Since(q.shownAt)
	q.mu.Unlock()
	go func() {
		wait := 150 * time.Millisecond
		if elapsed < quickShowGrace {
			wait = quickShowGrace - elapsed
		}
		time.Sleep(wait)
		q.mu.Lock()
		current := q.window == window && q.showSeq == seq
		q.mu.Unlock()
		if !current || !window.IsVisible() {
			return
		}
		if foregroundHWND() == uintptr(window.NativeWindow()) {
			return
		}
		q.hide(window)
	}()
}

func (q *quickClipboardWindow) scheduleDestroy(window *application.WebviewWindow) {
	q.mu.Lock()
	if q.window != window {
		q.mu.Unlock()
		return
	}
	q.showSeq++
	q.mu.Unlock()

	if window.IsVisible() {
		return
	}

	q.mu.Lock()
	if q.window != window {
		q.mu.Unlock()
		return
	}
	q.showSeq++
	seq := q.showSeq
	if q.destroyTimer != nil {
		q.destroyTimer.Stop()
	}
	q.destroyTimer = time.AfterFunc(quickWindowIdleTimeout, func() {
		q.destroyWindow(window, seq)
	})
	q.mu.Unlock()
}

func (q *quickClipboardWindow) destroyWindow(window *application.WebviewWindow, seq int64) {
	q.mu.Lock()
	if q.window != window || q.showSeq != seq {
		q.mu.Unlock()
		return
	}
	q.mu.Unlock()

	if window.IsVisible() {
		q.mu.Lock()
		if q.window == window && q.showSeq == seq {
			q.destroyTimer = nil
		}
		q.mu.Unlock()
		return
	}

	q.mu.Lock()
	if q.window != window || q.showSeq != seq {
		q.mu.Unlock()
		return
	}
	q.window = nil
	q.destroyTimer = nil
	q.mu.Unlock()
	if q.themeManager != nil {
		q.themeManager.UnregisterWindow(window)
	}
	window.Close()
}

func setupTray(wailsApp *application.App, showMain func(), quitting *atomic.Bool, captureService *app.CaptureService) {
	tray := wailsApp.SystemTray.New()
	tray.SetIcon(appIcon)
	tray.SetTooltip("cbgo")
	tray.OnClick(showMain)
	trayMenu := wailsApp.NewMenu()
	pauseItem := trayMenu.Add("暂停记录")
	pauseItem.OnClick(func(_ *application.Context) {
		if captureService == nil {
			return
		}
		if captureService.TogglePaused() {
			pauseItem.SetLabel("恢复记录")
			tray.SetTooltip("cbgo（已暂停记录）")
			return
		}
		pauseItem.SetLabel("暂停记录")
		tray.SetTooltip("cbgo")
	})
	trayMenu.AddSeparator()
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
