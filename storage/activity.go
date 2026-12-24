package storage

import (
	"fmt"
	"sort"
	"time"

	"cbgo/clipboard"
)

// HistoryCounts holds record totals across the entire history.
type HistoryCounts struct {
	All      int `json:"all"`
	Text     int `json:"text"`
	Image    int `json:"image"`
	File     int `json:"file"`
	Favorite int `json:"favorite"`
}

// Counts returns record totals across the entire history.
func (s *Store) Counts() (HistoryCounts, error) {
	if s == nil || s.db == nil {
		return HistoryCounts{}, fmt.Errorf("store is not initialized")
	}
	var counts HistoryCounts
	if err := s.db.QueryRow(`
SELECT
    COUNT(*),
    COUNT(CASE WHEN type = ? THEN 1 END),
    COUNT(CASE WHEN type = ? THEN 1 END),
    COUNT(CASE WHEN type = ? THEN 1 END),
    COUNT(CASE WHEN is_favorite = 1 THEN 1 END)
FROM clipboard_items`,
		clipboard.TextType, clipboard.ImageType, clipboard.FileType,
	).Scan(&counts.All, &counts.Text, &counts.Image, &counts.File, &counts.Favorite); err != nil {
		return HistoryCounts{}, fmt.Errorf("count clipboard items: %w", err)
	}
	return counts, nil
}

// DailyActivity is the number of clipboard records captured on one local day.
type DailyActivity struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// DailyActivity returns per-day record counts for the last days including today.
func (s *Store) DailyActivity(days int) ([]DailyActivity, error) {
	if days <= 0 || days > 90 {
		days = 7
	}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
	rows, err := s.db.Query(`SELECT captured_at FROM clipboard_items`)
	if err != nil {
		return nil, fmt.Errorf("list clipboard activity: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int, days)
	for rows.Next() {
		var capturedAt string
		if err := rows.Scan(&capturedAt); err != nil {
			return nil, fmt.Errorf("scan clipboard activity: %w", err)
		}
		captured, err := time.Parse(time.RFC3339Nano, capturedAt)
		if err != nil {
			continue
		}
		day := captured.In(now.Location()).Format("2006-01-02")
		counts[day]++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard activity: %w", err)
	}

	activity := make([]DailyActivity, 0, days)
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		activity = append(activity, DailyActivity{Date: date, Count: counts[date]})
	}
	return activity, nil
}

// MonthActivity is the number of clipboard records captured in one local month.
type MonthActivity struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

// MonthlyActivity returns per-month record counts ordered newest first.
func (s *Store) MonthlyActivity() ([]MonthActivity, error) {
	rows, err := s.db.Query(`SELECT captured_at FROM clipboard_items`)
	if err != nil {
		return nil, fmt.Errorf("list clipboard months: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var capturedAt string
		if err := rows.Scan(&capturedAt); err != nil {
			return nil, fmt.Errorf("scan clipboard month: %w", err)
		}
		captured, err := time.Parse(time.RFC3339Nano, capturedAt)
		if err != nil {
			continue
		}
		counts[captured.In(time.Local).Format("2006-01")]++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard months: %w", err)
	}

	months := make([]MonthActivity, 0, len(counts))
	for month, count := range counts {
		months = append(months, MonthActivity{Month: month, Count: count})
	}
	sort.Slice(months, func(i, j int) bool { return months[i].Month > months[j].Month })
	return months, nil
}

func inMonth(capturedAt string, year, month int) bool {
	captured, err := time.Parse(time.RFC3339Nano, capturedAt)
	if err != nil {
		return false
	}
	local := captured.In(time.Local)
	return local.Year() == year && int(local.Month()) == month
}

// ClearMonth removes history records captured in the given local year and
// month, along with their managed image files. It returns the number of
// removed records.
func (s *Store) ClearMonth(year, month int) (int, error) {
	if year < 1 || month < 1 || month > 12 {
		return 0, fmt.Errorf("invalid month %04d-%02d", year, month)
	}
	rows, err := s.db.Query(`SELECT id, type, path, captured_at FROM clipboard_items`)
	if err != nil {
		return 0, fmt.Errorf("list clipboard items: %w", err)
	}
	var ids []string
	imagePaths := make(map[string]struct{})
	for rows.Next() {
		var id, itemType, path, capturedAt string
		if err := rows.Scan(&id, &itemType, &path, &capturedAt); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("scan clipboard item: %w", err)
		}
		if !inMonth(capturedAt, year, month) {
			continue
		}
		ids = append(ids, id)
		if itemType == string(clipboard.ImageType) && path != "" {
			imagePaths[path] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, fmt.Errorf("iterate clipboard items: %w", err)
	}
	if err := rows.Close(); err != nil {
		return 0, fmt.Errorf("close clipboard items: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin clear month: %w", err)
	}
	for _, id := range ids {
		if _, err := tx.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id); err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("delete clipboard item: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit clear month: %w", err)
	}

	for path := range imagePaths {
		var remaining int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM clipboard_items WHERE type = ? AND path = ?`, clipboard.ImageType, path).Scan(&remaining)
		if remaining == 0 {
			_ = s.removeManagedImage(path)
		}
	}
	s.thumbMu.Lock()
	for _, id := range ids {
		delete(s.thumbs, id)
	}
	s.thumbMu.Unlock()
	return len(ids), nil
}
