package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"cbgo/clipboard"
)

// GetSetting returns a persisted application setting. Missing settings are
// represented by an empty value so callers can apply their own defaults.
func (s *Store) GetSetting(key string) (string, error) {
	var value string
	if err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&value); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return value, nil
}

// SetSetting persists an application setting atomically.
func (s *Store) SetSetting(key, value string) error {
	if _, err := s.db.Exec(`
INSERT INTO app_settings(key, value) VALUES(?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value
`, key, value); err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}

// Save inserts a record or safely replaces the record with the same ID.
func (s *Store) Save(item clipboard.Item) error {
	if item.Type == clipboard.ImageType && item.Path != "" {
		item.Path = s.toStoredPath(item.Path)
	}
	paths := "[]"
	if len(item.Paths) > 0 {
		encoded, err := json.Marshal(item.Paths)
		if err != nil {
			return fmt.Errorf("encode clipboard item paths: %w", err)
		}
		paths = string(encoded)
	}
	const query = `
INSERT INTO clipboard_items
    (id, type, preview, path, paths, width, height, sequence, captured_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    type = excluded.type,
    preview = excluded.preview,
    path = excluded.path,
    paths = excluded.paths,
    width = excluded.width,
    height = excluded.height,
    sequence = excluded.sequence,
    captured_at = excluded.captured_at
`
	if _, err := s.db.Exec(query,
		item.ID,
		item.Type,
		item.Preview,
		item.Path,
		paths,
		item.Width,
		item.Height,
		item.Sequence,
		item.CapturedAt,
	); err != nil {
		return fmt.Errorf("save clipboard item: %w", err)
	}
	return nil
}

// List returns the newest records first.
func (s *Store) List(limit int) ([]clipboard.Item, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := s.db.Query(`
SELECT id, type, preview, path, paths, width, height, sequence, captured_at, is_favorite
FROM clipboard_items
ORDER BY captured_at DESC, rowid DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list clipboard items: %w", err)
	}
	return s.scanItems(rows, limit)
}

// Search returns the newest records matching query and filter across the whole history.
func (s *Store) Search(query, filter string, limit int) ([]clipboard.Item, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)
	normalizedFilter := strings.ToLower(strings.TrimSpace(filter))
	switch normalizedFilter {
	case "text", "image", "file":
		conditions = append(conditions, "type = ?")
		args = append(args, normalizedFilter)
	case "favorites":
		conditions = append(conditions, "is_favorite = 1")
	}

	query = strings.TrimSpace(query)
	if query != "" {
		pattern := "%" + escapeLikePattern(query) + "%"
		conditions = append(conditions, `(preview LIKE ? ESCAPE '\' OR type LIKE ? ESCAPE '\' OR paths LIKE ? ESCAPE '\')`)
		args = append(args, pattern, pattern, pattern)
	}

	var builder strings.Builder
	builder.WriteString(`
SELECT id, type, preview, path, paths, width, height, sequence, captured_at, is_favorite
FROM clipboard_items`)
	if len(conditions) > 0 {
		builder.WriteString("\nWHERE ")
		builder.WriteString(strings.Join(conditions, " AND "))
	}
	builder.WriteString("\nORDER BY captured_at DESC, rowid DESC\nLIMIT ?")
	args = append(args, limit)

	rows, err := s.db.Query(builder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("search clipboard items: %w", err)
	}
	return s.scanItems(rows, limit)
}

func escapeLikePattern(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func (s *Store) scanItems(rows *sql.Rows, capacity int) ([]clipboard.Item, error) {
	defer rows.Close()

	items := make([]clipboard.Item, 0, capacity)
	for rows.Next() {
		var item clipboard.Item
		var paths string
		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.Preview,
			&item.Path,
			&paths,
			&item.Width,
			&item.Height,
			&item.Sequence,
			&item.CapturedAt,
			&item.Favorite,
		); err != nil {
			return nil, fmt.Errorf("scan clipboard item: %w", err)
		}
		if paths != "" && paths != "[]" {
			if err := json.Unmarshal([]byte(paths), &item.Paths); err != nil {
				log.Printf("decode clipboard item %s paths failed: %v", item.ID, err)
			}
		}
		if item.Type == clipboard.ImageType {
			item.Path = s.resolvePath(item.Path)
			if info, err := os.Stat(item.Path); err == nil {
				item.Size = info.Size()
			}
		}
		if item.Type == clipboard.FileType {
			var total int64
			for _, path := range item.Paths {
				if info, err := os.Stat(path); err == nil {
					total += info.Size()
				}
			}
			item.Size = total
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard items: %w", err)
	}
	return items, nil
}

// ImagePath returns the absolute local file path for a stored image record.
func (s *Store) ImagePath(id string) (string, error) {
	var itemType, path string
	if err := s.db.QueryRow(`SELECT type, path FROM clipboard_items WHERE id = ?`, id).Scan(&itemType, &path); err != nil {
		return "", fmt.Errorf("get clipboard image path: %w", err)
	}
	if itemType != string(clipboard.ImageType) || path == "" {
		return "", fmt.Errorf("clipboard item %q is not a stored image", id)
	}
	return s.resolvePath(path), nil
}

// ToggleFavorite flips the favorite flag and returns its new value.
func (s *Store) ToggleFavorite(id string) (bool, error) {
	result, err := s.db.Exec(`UPDATE clipboard_items SET is_favorite = CASE is_favorite WHEN 0 THEN 1 ELSE 0 END WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("toggle favorite: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return false, fmt.Errorf("clipboard item %q not found", id)
	}

	var favorite int
	if err := s.db.QueryRow(`SELECT is_favorite FROM clipboard_items WHERE id = ?`, id).Scan(&favorite); err != nil {
		return false, fmt.Errorf("read favorite state: %w", err)
	}
	return favorite != 0, nil
}

// Delete removes one history record and its managed image file.
func (s *Store) Delete(id string) error {
	var itemType, path string
	if err := s.db.QueryRow(`SELECT type, path FROM clipboard_items WHERE id = ?`, id).Scan(&itemType, &path); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("clipboard item %q not found", id)
		}
		return fmt.Errorf("read clipboard item: %w", err)
	}
	result, err := s.db.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete clipboard item: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return fmt.Errorf("clipboard item %q not found", id)
	}
	if itemType == string(clipboard.ImageType) && path != "" {
		var remaining int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM clipboard_items WHERE type = ? AND path = ?`, clipboard.ImageType, path).Scan(&remaining)
		if remaining == 0 {
			_ = s.removeManagedImage(path)
		}
	}
	s.thumbMu.Lock()
	delete(s.thumbs, id)
	s.thumbMu.Unlock()
	return nil
}

// Clear removes all history records and their managed image files.
func (s *Store) Clear() error {
	rows, err := s.db.Query(`SELECT path FROM clipboard_items WHERE type = ? AND path <> ''`, clipboard.ImageType)
	if err != nil {
		return fmt.Errorf("list clipboard images: %w", err)
	}
	var paths []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan clipboard image path: %w", err)
		}
		paths = append(paths, path)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate clipboard images: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close clipboard images: %w", err)
	}
	if _, err := s.db.Exec(`DELETE FROM clipboard_items`); err != nil {
		return fmt.Errorf("clear clipboard history: %w", err)
	}
	for _, path := range paths {
		_ = s.removeManagedImage(path)
	}
	s.thumbMu.Lock()
	s.thumbs = nil
	s.thumbMu.Unlock()
	return nil
}
