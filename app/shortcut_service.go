package app

import (
	"fmt"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	DefaultQuickClipboardShortcut = "Ctrl+Shift+M"
	quickClipboardShortcutSetting = "quick_clipboard_shortcut"
)

// ShortcutStore is the persistence boundary needed by ShortcutService.
type ShortcutStore interface {
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
}

// ShortcutService owns the only global shortcut used by the application.
// Registration is delegated to Wails' native global shortcut manager rather
// than a browser keydown listener, so it continues to work out of focus.
type ShortcutService struct {
	store    ShortcutStore
	app      *application.App
	activate func()

	mu                     sync.RWMutex
	current                string
	lastError              string
	handlingStartupFailure bool
	registrationMu         sync.Mutex
}

func NewShortcutService(store ShortcutStore, wailsApp *application.App, activate func()) *ShortcutService {
	return &ShortcutService{
		store:    store,
		app:      wailsApp,
		activate: activate,
		current:  DefaultQuickClipboardShortcut,
	}
}

// Initialize loads the saved shortcut and queues its native registration. Wails
// completes registrations made before Run during application startup.
func (s *ShortcutService) initialize() error {
	if s == nil || s.store == nil || s.app == nil {
		return fmt.Errorf("shortcut service is not initialized")
	}

	saved, err := s.store.GetSetting(quickClipboardShortcutSetting)
	if err != nil {
		return err
	}
	if strings.TrimSpace(saved) != "" {
		s.current = strings.TrimSpace(saved)
	}

	if err := s.app.GlobalShortcut.Register(s.current, s.activate); err != nil {
		// Invalid persisted values can be rejected synchronously. Do not keep an
		// invalid value as the active configuration; use the known default.
		if s.current != DefaultQuickClipboardShortcut {
			previous := s.current
			s.current = DefaultQuickClipboardShortcut
			if persistErr := s.store.SetSetting(quickClipboardShortcutSetting, s.current); persistErr != nil {
				return fmt.Errorf("register saved shortcut %q: %w (also failed to persist default: %v)", previous, err, persistErr)
			}
			if registerErr := s.app.GlobalShortcut.Register(s.current, s.activate); registerErr != nil {
				return fmt.Errorf("register saved shortcut %q: %w; register default shortcut: %v", previous, err, registerErr)
			}
			s.setError(fmt.Sprintf("restored default shortcut %s because saved shortcut registration failed", DefaultQuickClipboardShortcut))
			return nil
		}
		s.setError(fmt.Sprintf("default shortcut %s could not be registered: %v", DefaultQuickClipboardShortcut, err))
		return fmt.Errorf("register default shortcut: %w", err)
	}
	return nil
}

// InitializeShortcutService loads and registers the saved shortcut.
func InitializeShortcutService(s *ShortcutService) error {
	return s.initialize()
}

// HandleStartupRegistrationFailure applies the startup rollback policy.
func HandleStartupRegistrationFailure(s *ShortcutService, message string) bool {
	return s.handleStartupRegistrationFailure(message)
}

// GetShortcut returns the currently effective shortcut string.
func (s *ShortcutService) GetShortcut() string {
	if s == nil {
		return DefaultQuickClipboardShortcut
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// GetShortcutError returns the latest registration warning, if any.
func (s *ShortcutService) GetShortcutError() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastError
}

// SetShortcut atomically replaces the global shortcut. The new shortcut is
// registered before the old one is released, so a failed registration leaves
// the previous working shortcut intact.
func (s *ShortcutService) SetShortcut(shortcut string) error {
	if s == nil || s.store == nil || s.app == nil {
		return fmt.Errorf("shortcut service is not initialized")
	}
	s.registrationMu.Lock()
	defer s.registrationMu.Unlock()
	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		return fmt.Errorf("shortcut cannot be empty")
	}

	old := s.GetShortcut()
	if shortcut == old {
		s.setError("")
		return nil
	}

	if err := s.app.GlobalShortcut.Register(shortcut, s.activate); err != nil {
		message := fmt.Sprintf("shortcut %s could not be registered; it may already be in use by the system or another application", shortcut)
		s.setError(message)
		return fmt.Errorf("%s: %w", message, err)
	}

	if err := s.app.GlobalShortcut.Unregister(old); err != nil {
		_ = s.app.GlobalShortcut.Unregister(shortcut)
		rollbackErr := s.app.GlobalShortcut.Register(old, s.activate)
		message := fmt.Sprintf("shortcut %s could not be registered because the current shortcut could not be replaced", shortcut)
		s.setError(message)
		if rollbackErr != nil {
			return fmt.Errorf("%s: %w (failed to restore the previous shortcut: %v)", message, err, rollbackErr)
		}
		return fmt.Errorf("%s: %w", message, err)
	}

	if err := s.store.SetSetting(quickClipboardShortcutSetting, shortcut); err != nil {
		_ = s.app.GlobalShortcut.Unregister(shortcut)
		rollbackErr := s.app.GlobalShortcut.Register(old, s.activate)
		message := "shortcut could not be saved; the previous working shortcut was preserved"
		s.setError(message)
		if rollbackErr != nil {
			return fmt.Errorf("%s: %w (failed to restore the previous shortcut: %v)", message, err, rollbackErr)
		}
		return fmt.Errorf("%s: %w", message, err)
	}

	s.mu.Lock()
	s.current = shortcut
	s.lastError = ""
	s.mu.Unlock()
	return nil
}

// ResetShortcut restores the default global shortcut.
func (s *ShortcutService) ResetShortcut() error {
	return s.SetShortcut(DefaultQuickClipboardShortcut)
}

func (s *ShortcutService) setError(message string) {
	s.mu.Lock()
	s.lastError = message
	s.mu.Unlock()
}

// HandleStartupRegistrationError handles the asynchronous OS-level failure
// reported by Wails for shortcuts registered before App.Run. It rolls back to
// the default and keeps the error available to the settings page.
func (s *ShortcutService) handleStartupRegistrationFailure(message string) bool {
	if s == nil || !strings.Contains(message, "failed to register global shortcut") {
		return false
	}

	s.mu.Lock()
	if s.handlingStartupFailure {
		s.mu.Unlock()
		return true
	}
	s.handlingStartupFailure = true
	previous := s.current
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.handlingStartupFailure = false
		s.mu.Unlock()
	}()

	// Wails has already removed the failed pending binding from its registry.
	// Unregister is therefore best-effort here.
	_ = s.app.GlobalShortcut.Unregister(previous)
	s.mu.Lock()
	s.current = DefaultQuickClipboardShortcut
	s.lastError = fmt.Sprintf("shortcut %s could not be registered; it may already be in use, so the default shortcut %s was restored", previous, DefaultQuickClipboardShortcut)
	s.mu.Unlock()

	if registerErr := s.app.GlobalShortcut.Register(DefaultQuickClipboardShortcut, s.activate); registerErr == nil {
		_ = s.store.SetSetting(quickClipboardShortcutSetting, DefaultQuickClipboardShortcut)
	} else {
		s.setError(fmt.Sprintf("shortcut %s could not be registered and the default shortcut also failed: %v", previous, registerErr))
	}
	return true
}
