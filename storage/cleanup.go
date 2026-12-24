package storage

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"cbgo/clipboard"
)

const (
	cleanupMaxRecordsSetting = "auto_cleanup_max_records"
	cleanupMaxDaysSetting    = "auto_cleanup_max_days"
	cleanupMaxImageMBSetting = "auto_cleanup_max_image_mb"
)

// CleanupPolicy holds automatic cleanup limits. Zero disables a rule.
type CleanupPolicy struct {
	MaxRecords int
	MaxDays    int
	MaxImageMB int64
}

func (p CleanupPolicy) enabled() bool {
	return p.MaxRecords > 0 || p.MaxDays > 0 || p.MaxImageMB > 0
}

// NormalizeCleanupPolicy clamps negative limits to zero.
func NormalizeCleanupPolicy(p CleanupPolicy) CleanupPolicy {
	if p.MaxRecords < 0 {
		p.MaxRecords = 0
	}
	if p.MaxDays < 0 {
		p.MaxDays = 0
	}
	if p.MaxImageMB < 0 {
		p.MaxImageMB = 0
	}
	return p
}

// CleanupResult describes the records removed by one auto cleanup pass.
type CleanupResult struct {
	Removed    int      `json:"removed"`
	RemovedIDs []string `json:"removedIds"`
}

// GetCleanupPolicy loads the persisted auto cleanup limits.
func (s *Store) GetCleanupPolicy() (CleanupPolicy, error) {
	if s == nil || s.db == nil {
		return CleanupPolicy{}, fmt.Errorf("store is not initialized")
	}
	records, err := s.readNonNegativeSetting(cleanupMaxRecordsSetting)
	if err != nil {
		return CleanupPolicy{}, err
	}
	days, err := s.readNonNegativeSetting(cleanupMaxDaysSetting)
	if err != nil {
		return CleanupPolicy{}, err
	}
	imageMB, err := s.readNonNegativeSetting(cleanupMaxImageMBSetting)
	if err != nil {
		return CleanupPolicy{}, err
	}
	return CleanupPolicy{
		MaxRecords: clampToInt(records),
		MaxDays:    clampToInt(days),
		MaxImageMB: imageMB,
	}, nil
}

// SetCleanupPolicy persists the auto cleanup limits after normalization.
func (s *Store) SetCleanupPolicy(policy CleanupPolicy) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("store is not initialized")
	}
	policy = NormalizeCleanupPolicy(policy)
	values := []struct {
		key   string
		value int64
	}{
		{cleanupMaxRecordsSetting, int64(policy.MaxRecords)},
		{cleanupMaxDaysSetting, int64(policy.MaxDays)},
		{cleanupMaxImageMBSetting, policy.MaxImageMB},
	}
	for _, item := range values {
		if err := s.SetSetting(item.key, strconv.FormatInt(item.value, 10)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) readNonNegativeSetting(key string) (int64, error) {
	raw, err := s.GetSetting(key)
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value < 0 {
		return 0, nil
	}
	return value, nil
}

func clampToInt(value int64) int {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(value)
}

func imageLimitBytes(imageMB int64) int64 {
	const bytesPerMB = 1024 * 1024
	if imageMB > math.MaxInt64/bytesPerMB {
		return math.MaxInt64
	}
	return imageMB * bytesPerMB
}

type cleanupEntry struct {
	id         string
	itemType   clipboard.ItemType
	path       string
	capturedAt string
	favorite   bool
	size       int64
}

// RunAutoCleanup applies the persisted cleanup policy and removes matching
// non-favorite records. Favorites are never removed.
func (s *Store) RunAutoCleanup(now time.Time) (CleanupResult, error) {
	if s == nil || s.db == nil {
		return CleanupResult{}, fmt.Errorf("store is not initialized")
	}
	policy, err := s.GetCleanupPolicy()
	if err != nil {
		return CleanupResult{}, err
	}
	return s.applyCleanupPolicy(policy, now)
}

func (s *Store) applyCleanupPolicy(policy CleanupPolicy, now time.Time) (CleanupResult, error) {
	policy = NormalizeCleanupPolicy(policy)
	if !policy.enabled() {
		return CleanupResult{}, nil
	}
	entries, err := s.loadCleanupEntries()
	if err != nil {
		return CleanupResult{}, err
	}

	deleted := make(map[string]struct{})
	if policy.MaxDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.MaxDays)
		for _, entry := range entries {
			if entry.favorite {
				continue
			}
			captured, err := time.Parse(time.RFC3339Nano, entry.capturedAt)
			if err != nil {
				continue
			}
			if captured.Before(cutoff) {
				deleted[entry.id] = struct{}{}
			}
		}
	}

	if policy.MaxRecords > 0 {
		remaining := 0
		for _, entry := range entries {
			if _, removed := deleted[entry.id]; !removed {
				remaining++
			}
		}
		toRemove := remaining - policy.MaxRecords
		for _, entry := range entries {
			if toRemove <= 0 {
				break
			}
			if entry.favorite {
				continue
			}
			if _, removed := deleted[entry.id]; removed {
				continue
			}
			deleted[entry.id] = struct{}{}
			toRemove--
		}
	}

	if policy.MaxImageMB > 0 {
		limit := imageLimitBytes(policy.MaxImageMB)
		var total int64
		for _, entry := range entries {
			if _, removed := deleted[entry.id]; removed {
				continue
			}
			if entry.itemType == clipboard.ImageType {
				total += entry.size
			}
		}
		for _, entry := range entries {
			if total <= limit {
				break
			}
			if entry.favorite || entry.itemType != clipboard.ImageType || entry.size <= 0 {
				continue
			}
			if _, removed := deleted[entry.id]; removed {
				continue
			}
			deleted[entry.id] = struct{}{}
			total -= entry.size
		}
	}

	if len(deleted) == 0 {
		return CleanupResult{}, nil
	}

	ids := make([]string, 0, len(deleted))
	imagePaths := make(map[string]struct{})
	tx, err := s.db.Begin()
	if err != nil {
		return CleanupResult{}, fmt.Errorf("begin auto cleanup: %w", err)
	}
	for _, entry := range entries {
		if _, removed := deleted[entry.id]; !removed {
			continue
		}
		result, err := tx.Exec(`DELETE FROM clipboard_items WHERE id = ? AND is_favorite = 0`, entry.id)
		if err != nil {
			_ = tx.Rollback()
			return CleanupResult{}, fmt.Errorf("delete clipboard item: %w", err)
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			continue
		}
		ids = append(ids, entry.id)
		if entry.itemType == clipboard.ImageType && entry.path != "" {
			imagePaths[entry.path] = struct{}{}
		}
	}
	if err := tx.Commit(); err != nil {
		return CleanupResult{}, fmt.Errorf("commit auto cleanup: %w", err)
	}
	if len(ids) == 0 {
		return CleanupResult{}, nil
	}
	sort.Strings(ids)

	for path := range imagePaths {
		var remaining int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM clipboard_items WHERE type = ? AND path = ?`, clipboard.ImageType, path).Scan(&remaining); err == nil && remaining == 0 {
			_ = s.removeManagedImage(path)
		}
	}
	s.thumbMu.Lock()
	for _, id := range ids {
		delete(s.thumbs, id)
	}
	s.thumbMu.Unlock()

	return CleanupResult{Removed: len(ids), RemovedIDs: ids}, nil
}

func (s *Store) loadCleanupEntries() ([]cleanupEntry, error) {
	rows, err := s.db.Query(`
SELECT id, type, path, captured_at, is_favorite
FROM clipboard_items
ORDER BY captured_at ASC, rowid ASC`)
	if err != nil {
		return nil, fmt.Errorf("list clipboard items for cleanup: %w", err)
	}
	defer rows.Close()

	var entries []cleanupEntry
	sizeCache := make(map[string]int64)
	for rows.Next() {
		var entry cleanupEntry
		var favorite int
		if err := rows.Scan(&entry.id, &entry.itemType, &entry.path, &entry.capturedAt, &favorite); err != nil {
			return nil, fmt.Errorf("scan clipboard item for cleanup: %w", err)
		}
		entry.favorite = favorite != 0
		if entry.itemType == clipboard.ImageType && entry.path != "" {
			if size, ok := sizeCache[entry.path]; ok {
				entry.size = size
			} else {
				var size int64
				if info, err := os.Stat(s.resolvePath(entry.path)); err == nil {
					size = info.Size()
				}
				sizeCache[entry.path] = size
				entry.size = size
			}
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard items for cleanup: %w", err)
	}
	return entries, nil
}
