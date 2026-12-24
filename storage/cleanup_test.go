package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cbgo/clipboard"
)

func saveCleanupItem(t *testing.T, store *Store, item clipboard.Item) {
	t.Helper()
	if err := store.Save(item); err != nil {
		t.Fatal(err)
	}
}

func saveCleanupImage(t *testing.T, store *Store, id string, capturedAt time.Time, size int) string {
	t.Helper()
	path := filepath.Join(store.ImagesDir(), id+".png")
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	saveCleanupItem(t, store, clipboard.Item{
		ID: id, Type: clipboard.ImageType, Preview: id + ".png", Path: path, Width: 1, Height: 1, CapturedAt: capturedAt.Format(time.RFC3339Nano),
	})
	return path
}

func saveCleanupText(t *testing.T, store *Store, id string, capturedAt time.Time, favorite bool) {
	t.Helper()
	saveCleanupItem(t, store, clipboard.Item{
		ID: id, Type: clipboard.TextType, Preview: id, CapturedAt: capturedAt.Format(time.RFC3339Nano),
	})
	if favorite {
		if _, err := store.ToggleFavorite(id); err != nil {
			t.Fatal(err)
		}
	}
}

func listItemIDs(t *testing.T, store *Store) map[string]bool {
	t.Helper()
	items, err := store.List(1000)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool, len(items))
	for _, item := range items {
		ids[item.ID] = true
	}
	return ids
}

func TestCleanupPolicyPersistence(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	policy := CleanupPolicy{MaxRecords: 120, MaxDays: 30, MaxImageMB: 256}
	if err := store.SetCleanupPolicy(policy); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetCleanupPolicy()
	if err != nil {
		t.Fatal(err)
	}
	if loaded != policy {
		t.Fatalf("policy mismatch: got %#v want %#v", loaded, policy)
	}

	if err := store.SetCleanupPolicy(CleanupPolicy{MaxRecords: -1, MaxDays: -2, MaxImageMB: -3}); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.GetCleanupPolicy()
	if err != nil {
		t.Fatal(err)
	}
	if loaded != (CleanupPolicy{}) {
		t.Fatalf("expected negative limits to clamp to zero: %#v", loaded)
	}
}

func TestAutoCleanupByRecordsPreservesFavorites(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	base := time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	saveCleanupText(t, store, "fav-oldest", base.Add(-5*time.Hour), true)
	saveCleanupText(t, store, "two", base.Add(-4*time.Hour), false)
	saveCleanupText(t, store, "three", base.Add(-3*time.Hour), false)
	saveCleanupText(t, store, "four", base.Add(-2*time.Hour), false)
	saveCleanupText(t, store, "five-newest", base.Add(-1*time.Hour), false)

	if err := store.SetCleanupPolicy(CleanupPolicy{MaxRecords: 2}); err != nil {
		t.Fatal(err)
	}
	result, err := store.RunAutoCleanup(base)
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 3 {
		t.Fatalf("expected 3 removed records, got %#v", result)
	}

	ids := listItemIDs(t, store)
	if len(ids) != 2 || !ids["fav-oldest"] || !ids["five-newest"] {
		t.Fatalf("unexpected remaining records: %#v", ids)
	}
}

func TestAutoCleanupByDaysPreservesFavorites(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	saveCleanupText(t, store, "old-favorite", now.AddDate(0, 0, -40), true)
	saveCleanupText(t, store, "old-text", now.AddDate(0, 0, -40), false)
	saveCleanupText(t, store, "recent-text", now.AddDate(0, 0, -10), false)

	if err := store.SetCleanupPolicy(CleanupPolicy{MaxDays: 30}); err != nil {
		t.Fatal(err)
	}
	result, err := store.RunAutoCleanup(now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 1 {
		t.Fatalf("expected 1 removed record, got %#v", result)
	}
	ids := listItemIDs(t, store)
	if len(ids) != 2 || !ids["old-favorite"] || !ids["recent-text"] || ids["old-text"] {
		t.Fatalf("unexpected remaining records: %#v", ids)
	}
}

func TestAutoCleanupByImageSize(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	const mb = 1024 * 1024
	favoritePath := saveCleanupImage(t, store, "fav-image", now.Add(-4*time.Hour), 2*mb)
	if _, err := store.ToggleFavorite("fav-image"); err != nil {
		t.Fatal(err)
	}
	removedPath := saveCleanupImage(t, store, "old-image", now.Add(-3*time.Hour), 2*mb)
	keptPath := saveCleanupImage(t, store, "new-image", now.Add(-2*time.Hour), 1*mb)

	if err := store.SetCleanupPolicy(CleanupPolicy{MaxImageMB: 3}); err != nil {
		t.Fatal(err)
	}
	result, err := store.RunAutoCleanup(now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 1 {
		t.Fatalf("expected 1 removed record, got %#v", result)
	}
	ids := listItemIDs(t, store)
	if len(ids) != 2 || !ids["fav-image"] || !ids["new-image"] || ids["old-image"] {
		t.Fatalf("unexpected remaining records: %#v", ids)
	}
	if _, err := os.Stat(favoritePath); err != nil {
		t.Fatalf("favorite image should be kept: %v", err)
	}
	if _, err := os.Stat(keptPath); err != nil {
		t.Fatalf("kept image should remain: %v", err)
	}
	if _, err := os.Stat(removedPath); !os.IsNotExist(err) {
		t.Fatalf("removed image file should be deleted, got %v", err)
	}
}

func TestAutoCleanupDisabledKeepsEverything(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.Local)
	saveCleanupText(t, store, "one", now.AddDate(0, 0, -100), false)
	saveCleanupText(t, store, "two", now.AddDate(0, 0, -200), false)

	result, err := store.RunAutoCleanup(now)
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 0 {
		t.Fatalf("expected no removals when disabled, got %#v", result)
	}
	if len(listItemIDs(t, store)) != 2 {
		t.Fatal("disabled cleanup removed records")
	}
}
