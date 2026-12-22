package app

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type shortcutTestStore struct {
	values map[string]string
	fail   bool
}

func (s *shortcutTestStore) GetSetting(key string) (string, error) {
	return s.values[key], nil
}

func (s *shortcutTestStore) SetSetting(key, value string) error {
	if s.fail {
		return errors.New("storage unavailable")
	}
	s.values[key] = value
	return nil
}

func TestShortcutServiceReplacesAndPersistsShortcut(t *testing.T) {
	store := &shortcutTestStore{values: map[string]string{}}
	wailsApp := application.New(application.Options{})
	service := NewShortcutService(store, wailsApp, func() {})
	defer wailsApp.GlobalShortcut.UnregisterAll()

	if err := InitializeShortcutService(service); err != nil {
		t.Fatalf("initialize shortcut: %v", err)
	}
	if got := service.GetShortcut(); got != DefaultQuickClipboardShortcut {
		t.Fatalf("initial shortcut = %q, want %q", got, DefaultQuickClipboardShortcut)
	}

	const next = "Ctrl+Alt+K"
	if err := service.SetShortcut(next); err != nil {
		t.Fatalf("set shortcut: %v", err)
	}
	if got := service.GetShortcut(); got != next {
		t.Fatalf("current shortcut = %q, want %q", got, next)
	}
	if got := store.values[quickClipboardShortcutSetting]; got != next {
		t.Fatalf("persisted shortcut = %q, want %q", got, next)
	}
	if got := wailsApp.GlobalShortcut.GetAll(); len(got) != 1 || got[0] != "Alt+Ctrl+K" {
		t.Fatalf("registered shortcuts = %v, want [%q]", got, next)
	}
}

func TestShortcutServicePreservesPreviousOnSaveFailure(t *testing.T) {
	store := &shortcutTestStore{values: map[string]string{}}
	wailsApp := application.New(application.Options{})
	service := NewShortcutService(store, wailsApp, func() {})
	defer wailsApp.GlobalShortcut.UnregisterAll()
	if err := InitializeShortcutService(service); err != nil {
		t.Fatalf("initialize shortcut: %v", err)
	}

	store.fail = true
	if err := service.SetShortcut("Ctrl+Alt+K"); err == nil {
		t.Fatal("expected save failure")
	}
	if got := service.GetShortcut(); got != DefaultQuickClipboardShortcut {
		t.Fatalf("current shortcut after rollback = %q, want %q", got, DefaultQuickClipboardShortcut)
	}
	if got := wailsApp.GlobalShortcut.GetAll(); len(got) != 1 || got[0] != DefaultQuickClipboardShortcut {
		t.Fatalf("registered shortcuts after rollback = %v, want [%q]", got, DefaultQuickClipboardShortcut)
	}
}

func TestShortcutServiceRejectsApplicationConflict(t *testing.T) {
	store := &shortcutTestStore{values: map[string]string{}}
	wailsApp := application.New(application.Options{})
	service := NewShortcutService(store, wailsApp, func() {})
	defer wailsApp.GlobalShortcut.UnregisterAll()
	if err := InitializeShortcutService(service); err != nil {
		t.Fatalf("initialize shortcut: %v", err)
	}
	if err := wailsApp.GlobalShortcut.Register("Ctrl+Alt+K", func() {}); err != nil {
		t.Fatalf("register conflicting shortcut: %v", err)
	}

	if err := service.SetShortcut("Ctrl+Alt+K"); err == nil {
		t.Fatal("expected application conflict")
	}
	if got := service.GetShortcut(); got != DefaultQuickClipboardShortcut {
		t.Fatalf("current shortcut after conflict = %q, want %q", got, DefaultQuickClipboardShortcut)
	}
}
