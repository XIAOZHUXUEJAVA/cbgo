package app

import (
	"fmt"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const themeSettingKey = "theme"

const (
	ThemeLight  = "light"
	ThemeDark   = "dark"
	ThemeSystem = "system"
)

// ThemeStore is the persistence boundary needed by ThemeManager.
type ThemeStore interface {
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
}

// ThemeManager owns the saved appearance mode and applies it to app windows.
// It is not exposed to the frontend directly.
type ThemeManager struct {
	store ThemeStore
	app   *application.App

	mu      sync.RWMutex
	mode    string
	windows map[*application.WebviewWindow]struct{}
}

func NewThemeManager(store ThemeStore, wailsApp *application.App) *ThemeManager {
	manager := &ThemeManager{
		store:   store,
		app:     wailsApp,
		mode:    ThemeLight,
		windows: make(map[*application.WebviewWindow]struct{}),
	}
	if store != nil {
		if saved, err := store.GetSetting(themeSettingKey); err == nil {
			manager.mode = NormalizeTheme(saved)
		}
	}
	if wailsApp != nil {
		listenSystemThemeChanges(wailsApp, manager.applyToWindows)
	}
	return manager
}

// ParseTheme validates a persisted or requested theme mode.
func ParseTheme(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ThemeLight:
		return ThemeLight, true
	case ThemeDark:
		return ThemeDark, true
	case ThemeSystem:
		return ThemeSystem, true
	}
	return "", false
}

// NormalizeTheme falls back to light for unknown values.
func NormalizeTheme(value string) string {
	if mode, ok := ParseTheme(value); ok {
		return mode
	}
	return ThemeLight
}

// GetTheme returns the saved appearance mode.
func (m *ThemeManager) GetTheme() string {
	if m == nil {
		return ThemeLight
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mode
}

// SetTheme persists the appearance mode and applies it to all windows.
func (m *ThemeManager) SetTheme(mode string) error {
	if m == nil || m.store == nil {
		return fmt.Errorf("theme manager is not initialized")
	}
	normalized, ok := ParseTheme(mode)
	if !ok {
		return fmt.Errorf("不支持的外观模式：%s", mode)
	}
	if err := m.store.SetSetting(themeSettingKey, normalized); err != nil {
		return fmt.Errorf("保存外观设置失败：%w", err)
	}
	m.mu.Lock()
	m.mode = normalized
	m.mu.Unlock()
	m.applyToWindows()
	if m.app != nil {
		m.app.Event.Emit("theme:changed", normalized)
	}
	return nil
}

// WindowTheme returns the native theme for a newly created window.
func (m *ThemeManager) WindowTheme() application.Theme {
	if m.effectiveDark() {
		return application.Dark
	}
	return application.Light
}

// WindowBackgroundColour returns the background colour matching the theme.
func (m *ThemeManager) WindowBackgroundColour() application.RGBA {
	if m.effectiveDark() {
		return application.NewRGB(28, 28, 30)
	}
	return application.NewRGB(250, 250, 250)
}

// RegisterWindow tracks a window so theme changes apply to it.
func (m *ThemeManager) RegisterWindow(window *application.WebviewWindow) {
	if m == nil || window == nil {
		return
	}
	m.mu.Lock()
	m.windows[window] = struct{}{}
	m.mu.Unlock()
}

// UnregisterWindow stops tracking a window after it is destroyed.
func (m *ThemeManager) UnregisterWindow(window *application.WebviewWindow) {
	if m == nil || window == nil {
		return
	}
	m.mu.Lock()
	delete(m.windows, window)
	m.mu.Unlock()
}

func (m *ThemeManager) effectiveDark() bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	mode := m.mode
	m.mu.RUnlock()
	switch mode {
	case ThemeDark:
		return true
	case ThemeSystem:
		return systemIsDark()
	default:
		return false
	}
}

func (m *ThemeManager) applyToWindows() {
	if m == nil {
		return
	}
	dark := m.effectiveDark()
	m.mu.RLock()
	windows := make([]*application.WebviewWindow, 0, len(m.windows))
	for window := range m.windows {
		windows = append(windows, window)
	}
	m.mu.RUnlock()
	for _, window := range windows {
		applyWindowTheme(window, dark)
	}
}

// ThemeService exposes appearance settings to the Wails frontend.
type ThemeService struct {
	manager *ThemeManager
}

func NewThemeService(manager *ThemeManager) *ThemeService {
	return &ThemeService{manager: manager}
}

// GetTheme returns the saved appearance mode.
func (s *ThemeService) GetTheme() string {
	if s == nil {
		return ThemeLight
	}
	return s.manager.GetTheme()
}

// SetTheme persists the appearance mode and applies it to all windows.
func (s *ThemeService) SetTheme(mode string) error {
	if s == nil || s.manager == nil {
		return fmt.Errorf("theme service is not initialized")
	}
	return s.manager.SetTheme(mode)
}
