package storage

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"cbgo/clipboard"
)

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS clipboard_items (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    preview TEXT NOT NULL,
    path TEXT NOT NULL DEFAULT '',
    paths TEXT NOT NULL DEFAULT '[]',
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
	if err := s.ensurePathsColumn(); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensurePathsColumn() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('clipboard_items') WHERE name = 'paths'`).Scan(&count); err != nil {
		return fmt.Errorf("inspect clipboard items schema: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err := s.db.Exec(`ALTER TABLE clipboard_items ADD COLUMN paths TEXT NOT NULL DEFAULT '[]'`); err != nil {
		return fmt.Errorf("add clipboard item paths column: %w", err)
	}
	return nil
}

type legacyImageRow struct {
	id   string
	path string
}

func (s *Store) migrateLegacyImages() error {
	rows, err := s.db.Query(`SELECT id, path FROM clipboard_items WHERE type = ? AND path <> ''`, clipboard.ImageType)
	if err != nil {
		return fmt.Errorf("list clipboard images: %w", err)
	}
	var items []legacyImageRow
	for rows.Next() {
		var item legacyImageRow
		if err := rows.Scan(&item.id, &item.path); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan clipboard image: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate clipboard images: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close clipboard images: %w", err)
	}

	legacyTempDir := filepath.Join(os.TempDir(), legacyTempDirectory)
	for _, item := range items {
		if !filepath.IsAbs(item.path) {
			continue
		}
		resolved := filepath.Clean(item.path)
		if rel, ok := relativeInside(resolved, s.imagesDir); ok && fileExists(resolved) {
			if err := s.updateImagePath(item.id, filepath.Join(imagesDirectoryName, rel)); err != nil {
				return err
			}
			continue
		}
		if !fileExists(resolved) {
			continue
		}
		name := item.id + filepath.Ext(resolved)
		if name == item.id || name == "" {
			name += ".png"
		}
		target := filepath.Join(s.imagesDir, name)
		if err := copyFile(resolved, target); err != nil {
			log.Printf("copy legacy clipboard image %s failed: %v", item.path, err)
			continue
		}
		if err := s.updateImagePath(item.id, filepath.Join(imagesDirectoryName, name)); err != nil {
			return err
		}
		if _, ok := relativeInside(resolved, legacyTempDir); ok {
			_ = os.Remove(resolved)
		}
	}
	return nil
}

func (s *Store) updateImagePath(id, storedPath string) error {
	if _, err := s.db.Exec(`UPDATE clipboard_items SET path = ? WHERE id = ?`, storedPath, id); err != nil {
		return fmt.Errorf("update clipboard image path: %w", err)
	}
	return nil
}

// BackupDatabase writes a consistent snapshot of the SQLite database to dest.
func (s *Store) BackupDatabase(dest string) error {
	escaped := strings.ReplaceAll(dest, "'", "''")
	if _, err := s.db.Exec("VACUUM INTO '" + escaped + "'"); err != nil {
		return fmt.Errorf("backup sqlite database: %w", err)
	}
	return nil
}

// CopyImagesTo copies all managed image files into destDir.
func (s *Store) CopyImagesTo(destDir string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create target images directory: %w", err)
	}
	entries, err := os.ReadDir(s.imagesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read source images directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		src := filepath.Join(s.imagesDir, entry.Name())
		dst := filepath.Join(destDir, entry.Name())
		if err := copyFile(src, dst); err != nil {
			return fmt.Errorf("copy image %s: %w", entry.Name(), err)
		}
	}
	return nil
}
