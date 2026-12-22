package storage

import (
	"path/filepath"
	"testing"

	"clipboard-manager/clipboard"
)

func TestStoreSaveAndList(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.Save(clipboard.Item{
		ID: "one", Type: clipboard.TextType, Preview: "hello", Sequence: 1, CapturedAt: "2026-12-21T10:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(clipboard.Item{
		ID: "two", Type: clipboard.ImageType, Preview: "clipboard-image.png", Path: "C:\\temp\\clipboard-image.png", Width: 100, Height: 50, Sequence: 2, CapturedAt: "2026-12-21T11:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}

	items, err := store.List(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != "two" || items[1].ID != "one" {
		t.Fatalf("unexpected items: %#v", items)
	}

	if err := store.Save(clipboard.Item{ID: "one", Type: clipboard.TextType, Preview: "updated", Sequence: 3, CapturedAt: "2026-12-21T12:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	items, err = store.List(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != "one" || items[0].Preview != "updated" {
		t.Fatalf("upsert failed: %#v", items)
	}

	favorite, err := store.ToggleFavorite("one")
	if err != nil || !favorite {
		t.Fatalf("toggle favorite failed: favorite=%v err=%v", favorite, err)
	}
	items, err = store.List(100)
	if err != nil || !items[0].Favorite {
		t.Fatalf("favorite was not persisted: %#v err=%v", items, err)
	}
	if err := store.Delete("one"); err != nil {
		t.Fatal(err)
	}
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
}
