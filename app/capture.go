package app

import (
	"fmt"

	"clipboard-manager/clipboard"
)

// HistoryStore is the persistence boundary needed by CaptureService.
type HistoryStore interface {
	Save(clipboard.Item) error
}

// EventPublisher receives items after they have been persisted successfully.
type EventPublisher func(clipboard.Item)

// CaptureService coordinates the application workflow for a newly captured
// clipboard item. Platform code captures data; this service decides what the
// application does with it next.
type CaptureService struct {
	store   HistoryStore
	publish EventPublisher
}

func NewCaptureService(store HistoryStore, publish EventPublisher) *CaptureService {
	return &CaptureService{store: store, publish: publish}
}

// Handle persists a captured item and publishes it only after persistence
// succeeds.
func (s *CaptureService) Handle(item clipboard.Item) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("capture service is not initialized")
	}
	if err := s.store.Save(item); err != nil {
		return fmt.Errorf("persist captured clipboard item: %w", err)
	}
	if s.publish != nil {
		s.publish(item)
	}
	return nil
}
