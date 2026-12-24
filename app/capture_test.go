package app

import (
	"errors"
	"testing"

	"cbgo/clipboard"
)

type fakeHistoryStore struct {
	items []clipboard.Item
	err   error
}

func (s *fakeHistoryStore) Save(item clipboard.Item) error {
	if s.err != nil {
		return s.err
	}
	s.items = append(s.items, item)
	return nil
}

func TestCaptureServicePersistsBeforePublishing(t *testing.T) {
	store := &fakeHistoryStore{}
	var published []clipboard.Item
	service := NewCaptureService(store, func(item clipboard.Item) {
		published = append(published, item)
	})
	item := clipboard.Item{ID: "one", Type: clipboard.TextType, Preview: "hello"}

	if err := service.Handle(item); err != nil {
		t.Fatal(err)
	}
	if len(store.items) != 1 || store.items[0].ID != item.ID {
		t.Fatalf("item was not persisted: %#v", store.items)
	}
	if len(published) != 1 || published[0].ID != item.ID {
		t.Fatalf("item was not published: %#v", published)
	}
}

func TestCaptureServiceDoesNotPublishWhenPersistenceFails(t *testing.T) {
	store := &fakeHistoryStore{err: errors.New("database unavailable")}
	published := false
	service := NewCaptureService(store, func(clipboard.Item) { published = true })

	err := service.Handle(clipboard.Item{ID: "one"})
	if err == nil || !errors.Is(err, store.err) {
		t.Fatalf("expected wrapped persistence error, got %v", err)
	}
	if published {
		t.Fatal("item was published after persistence failed")
	}
}

func TestCaptureServiceSkipsRecordsWhilePaused(t *testing.T) {
	store := &fakeHistoryStore{}
	published := 0
	service := NewCaptureService(store, func(clipboard.Item) { published++ })

	if paused := service.TogglePaused(); !paused || !service.IsPaused() {
		t.Fatalf("expected paused state, got paused=%v isPaused=%v", paused, service.IsPaused())
	}
	if err := service.Handle(clipboard.Item{ID: "secret"}); err != nil {
		t.Fatal(err)
	}
	if len(store.items) != 0 || published != 0 {
		t.Fatalf("paused capture was recorded: items=%d published=%d", len(store.items), published)
	}

	if paused := service.TogglePaused(); paused || service.IsPaused() {
		t.Fatalf("expected recording to resume, got paused=%v isPaused=%v", paused, service.IsPaused())
	}
	if err := service.Handle(clipboard.Item{ID: "visible"}); err != nil {
		t.Fatal(err)
	}
	if len(store.items) != 1 || store.items[0].ID != "visible" || published != 1 {
		t.Fatalf("capture after resume failed: items=%#v published=%d", store.items, published)
	}
}
