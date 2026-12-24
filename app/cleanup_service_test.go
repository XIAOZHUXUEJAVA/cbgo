package app

import (
	"path/filepath"
	"testing"
	"time"

	"cbgo/clipboard"
	"cbgo/storage"
)

func TestCleanupServiceSavesSettingsAndCleansImmediately(t *testing.T) {
	store, err := storage.OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	for _, item := range []clipboard.Item{
		{ID: "old", Type: clipboard.TextType, Preview: "old", CapturedAt: now.AddDate(0, 0, -40).Format(time.RFC3339Nano)},
		{ID: "recent", Type: clipboard.TextType, Preview: "recent", CapturedAt: now.AddDate(0, 0, -5).Format(time.RFC3339Nano)},
	} {
		if err := store.Save(item); err != nil {
			t.Fatal(err)
		}
	}

	service := NewCleanupService(store, nil)
	service.now = func() time.Time { return now }

	removed, err := service.SetAutoCleanupSettings(AutoCleanupSettings{MaxRecords: -5, MaxDays: 30, MaxImageMB: 0})
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("expected 1 removed record, got %d", removed)
	}
	settings := service.GetAutoCleanupSettings()
	if settings != (AutoCleanupSettings{MaxRecords: 0, MaxDays: 30, MaxImageMB: 0}) {
		t.Fatalf("unexpected normalized settings: %#v", settings)
	}
	items, err := store.List(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "recent" {
		t.Fatalf("unexpected remaining records: %#v", items)
	}
}
