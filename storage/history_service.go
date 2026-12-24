package storage

import (
	"context"
	"fmt"

	"cbgo/clipboard"
)

// HistoryService exposes persistent history to the Wails frontend.
type HistoryService struct {
	store *Store
}

func NewHistoryService(store *Store) *HistoryService {
	return &HistoryService{store: store}
}

const searchResultLimit = 200

// GetHistory loads the newest 100 clipboard records for the initial UI state.
func (s *HistoryService) GetHistory() ([]clipboard.Item, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("history store is not initialized")
	}
	return s.store.List(100)
}

// SearchHistory searches all saved records matching query within filter and returns the newest 200 matches.
func (s *HistoryService) SearchHistory(query string, filter string) ([]clipboard.Item, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("history store is not initialized")
	}
	return s.store.Search(query, filter, searchResultLimit)
}

// GetHistoryCounts returns record totals across the entire history.
func (s *HistoryService) GetHistoryCounts() (HistoryCounts, error) {
	if s == nil || s.store == nil {
		return HistoryCounts{}, fmt.Errorf("history store is not initialized")
	}
	return s.store.Counts()
}

// GetDailyActivity returns per-day record counts for the last days including today.
func (s *HistoryService) GetDailyActivity(days int) ([]DailyActivity, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("history store is not initialized")
	}
	return s.store.DailyActivity(days)
}

// ToggleFavorite changes the favorite state for one history record.
func (s *HistoryService) ToggleFavorite(id string) (bool, error) {
	if s == nil || s.store == nil {
		return false, fmt.Errorf("history store is not initialized")
	}
	return s.store.ToggleFavorite(id)
}

// Delete removes one history record.
func (s *HistoryService) Delete(id string) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("history store is not initialized")
	}
	return s.store.Delete(id)
}

// ClearHistory removes all saved history records.
func (s *HistoryService) ClearHistory() error {
	if s == nil || s.store == nil {
		return fmt.Errorf("history store is not initialized")
	}
	return s.store.Clear()
}

// GetHistoryMonths returns per-month record counts ordered newest first.
func (s *HistoryService) GetHistoryMonths() ([]MonthActivity, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("history store is not initialized")
	}
	return s.store.MonthlyActivity()
}

// ClearHistoryByMonth removes saved history records captured in one local month.
func (s *HistoryService) ClearHistoryByMonth(year int, month int) (int, error) {
	if s == nil || s.store == nil {
		return 0, fmt.Errorf("history store is not initialized")
	}
	return s.store.ClearMonth(year, month)
}

// HealthCheck provides a small database probe useful while wiring the UI.
func (s *HistoryService) HealthCheck() error {
	if s == nil || s.store == nil {
		return fmt.Errorf("history store is not initialized")
	}
	return s.store.db.PingContext(context.Background())
}
