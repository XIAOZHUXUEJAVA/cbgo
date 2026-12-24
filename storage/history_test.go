package storage

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"cbgo/clipboard"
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

func TestStoreSearchCoversAllHistoryAndFilters(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "search.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 105; i++ {
		preview := fmt.Sprintf("record %03d", i)
		if i == 0 {
			preview = "needle in the oldest 100% _ record"
		}
		if err := store.Save(clipboard.Item{
			ID:         fmt.Sprintf("item-%03d", i),
			Type:       clipboard.TextType,
			Preview:    preview,
			Sequence:   uint32(i + 1),
			CapturedAt: base.Add(time.Duration(i) * time.Minute).Format(time.RFC3339),
		}); err != nil {
			t.Fatal(err)
		}
	}

	service := NewHistoryService(store)
	oldest, err := service.SearchHistory("NEEDLE", "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(oldest) != 1 || oldest[0].ID != "item-000" {
		t.Fatalf("expected oldest matching record, got %#v", oldest)
	}

	for _, query := range []string{"100%", "_", "100% _"} {
		matches, err := service.SearchHistory(query, "all")
		if err != nil {
			t.Fatal(err)
		}
		if len(matches) != 1 || matches[0].ID != "item-000" {
			t.Fatalf("query %q should treat wildcard characters literally, got %#v", query, matches)
		}
	}

	favorite, err := store.ToggleFavorite("item-000")
	if err != nil || !favorite {
		t.Fatalf("toggle favorite failed: favorite=%v err=%v", favorite, err)
	}
	favorites, err := service.SearchHistory("record", "favorites")
	if err != nil {
		t.Fatal(err)
	}
	if len(favorites) != 1 || favorites[0].ID != "item-000" {
		t.Fatalf("unexpected favorite matches: %#v", favorites)
	}
	images, err := service.SearchHistory("record", "image")
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 0 {
		t.Fatalf("expected no image matches, got %#v", images)
	}

	limited, err := store.Search("record", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 2 || limited[0].ID != "item-104" || limited[1].ID != "item-103" {
		t.Fatalf("unexpected limited newest matches: %#v", limited)
	}
}

func TestStoreCounts(t *testing.T) {
	store, err := OpenAt(filepath.Join(t.TempDir(), "counts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	items := []clipboard.Item{
		{ID: "text", Type: clipboard.TextType, Preview: "hello", Sequence: 1, CapturedAt: "2026-12-21T10:00:00Z"},
		{ID: "image", Type: clipboard.ImageType, Preview: "clipboard-image.png", Path: "C:\\temp\\clipboard-image.png", Sequence: 2, CapturedAt: "2026-12-21T11:00:00Z"},
		{ID: "file", Type: clipboard.FileType, Preview: "report.pdf", Paths: []string{"C:\\temp\\report.pdf"}, Sequence: 3, CapturedAt: "2026-12-21T12:00:00Z"},
	}
	for _, item := range items {
		if err := store.Save(item); err != nil {
			t.Fatal(err)
		}
	}
	if favorite, err := store.ToggleFavorite("text"); err != nil || !favorite {
		t.Fatalf("toggle favorite failed: favorite=%v err=%v", favorite, err)
	}

	counts, err := NewHistoryService(store).GetHistoryCounts()
	if err != nil {
		t.Fatal(err)
	}
	expected := HistoryCounts{All: 3, Text: 1, Image: 1, File: 1, Favorite: 1}
	if counts != expected {
		t.Fatalf("unexpected counts: got %#v want %#v", counts, expected)
	}
}
