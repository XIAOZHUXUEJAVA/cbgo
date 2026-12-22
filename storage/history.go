package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"clipboard-manager/clipboard"
	_ "modernc.org/sqlite"
)

const defaultDatabaseName = "clipboard.db"

// Store owns the local SQLite database used for clipboard history.
type Store struct {
	db *sql.DB
}

// Open creates or opens the database in the user's local application-data
// directory. The database is local-only and does not require a separate
// database server or user configuration.
func Open() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("get user config directory: %w", err)
	}
	return OpenAt(filepath.Join(configDir, "Clipboard Manager", defaultDatabaseName))
}

// OpenAt opens a database at an explicit path. It is useful for tests and
// keeps all filesystem decisions outside of the SQL implementation.
func OpenAt(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	// A single connection is enough for this desktop app and avoids write-lock
	// contention between the clipboard worker and frontend service calls.
	db.SetMaxOpenConns(1)

	store := &Store{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS clipboard_items (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    preview TEXT NOT NULL,
    path TEXT NOT NULL DEFAULT '',
    width INTEGER NOT NULL DEFAULT 0,
    height INTEGER NOT NULL DEFAULT 0,
    sequence INTEGER NOT NULL DEFAULT 0,
    captured_at TEXT NOT NULL,
    is_favorite INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_clipboard_items_captured_at
    ON clipboard_items(captured_at DESC);
CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite database: %w", err)
	}
	return nil
}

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
	const query = `
INSERT INTO clipboard_items
    (id, type, preview, path, width, height, sequence, captured_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    type = excluded.type,
    preview = excluded.preview,
    path = excluded.path,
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
SELECT id, type, preview, path, width, height, sequence, captured_at, is_favorite
FROM clipboard_items
ORDER BY captured_at DESC, rowid DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list clipboard items: %w", err)
	}
	defer rows.Close()

	items := make([]clipboard.Item, 0, limit)
	for rows.Next() {
		var item clipboard.Item
		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.Preview,
			&item.Path,
			&item.Width,
			&item.Height,
			&item.Sequence,
			&item.CapturedAt,
			&item.Favorite,
		); err != nil {
			return nil, fmt.Errorf("scan clipboard item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard items: %w", err)
	}
	return items, nil
}

// ImagePath returns the local file path for a stored image record.
func (s *Store) ImagePath(id string) (string, error) {
	var itemType, path string
	if err := s.db.QueryRow(`SELECT type, path FROM clipboard_items WHERE id = ?`, id).Scan(&itemType, &path); err != nil {
		return "", fmt.Errorf("get clipboard image path: %w", err)
	}
	if itemType != string(clipboard.ImageType) || path == "" {
		return "", fmt.Errorf("clipboard item %q is not a stored image", id)
	}
	return path, nil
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

// Delete removes one history record. The referenced file is intentionally not
// deleted yet because image files are still stored in the temporary directory.
func (s *Store) Delete(id string) error {
	result, err := s.db.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete clipboard item: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return fmt.Errorf("clipboard item %q not found", id)
	}
	return nil
}

// Clear removes all history records.
func (s *Store) Clear() error {
	if _, err := s.db.Exec(`DELETE FROM clipboard_items`); err != nil {
		return fmt.Errorf("clear clipboard history: %w", err)
	}
	return nil
}

// Close releases the SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}
