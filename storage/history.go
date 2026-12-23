package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"cbgo/clipboard"
	_ "modernc.org/sqlite"
)

// Store owns the local SQLite database used for clipboard history.
type Store struct {
	db        *sql.DB
	dataDir   string
	imagesDir string
	custom    bool
	warning   string

	thumbMu sync.Mutex
	thumbs  map[string][]byte
}

// Open creates or opens the database in the configured data directory. The
// default directory is under LocalAppData; users may override it with config.
func Open() (*Store, error) {
	defaultDir := DefaultDataDir()
	if defaultDir == "" {
		return nil, fmt.Errorf("get default data directory")
	}
	if err := migrateLegacyAppData(defaultDir); err != nil {
		log.Printf("migrate legacy app data failed: %v", err)
	}
	if err := migrateLegacyDatabase(defaultDir); err != nil {
		log.Printf("migrate legacy database failed: %v", err)
	}

	warning := ""
	configFile, err := configPath()
	if err != nil {
		warning = fmt.Sprintf("读取数据目录配置失败，已使用默认目录：%v", err)
	}
	configured := ""
	if err == nil {
		configured, err = readConfiguredDataDir(configFile)
		if err != nil {
			warning = fmt.Sprintf("读取数据目录配置失败，已使用默认目录：%v", err)
		}
	}
	target := defaultDir
	if configured != "" {
		target = configured
	}
	store, openErr := openDataDir(target, configured != "")
	if openErr != nil {
		if configured != "" {
			fallback, fallbackErr := openDataDir(defaultDir, true)
			if fallbackErr == nil {
				fallback.warning = fmt.Sprintf("无法访问数据目录 %s，当前已回退到默认目录：%v", target, openErr)
				return fallback, nil
			}
		}
		return nil, openErr
	}
	store.warning = warning
	return store, nil
}

// OpenAt opens a database at an explicit path. It is useful for tests and
// keeps all filesystem decisions outside of the SQL implementation.
func OpenAt(path string) (*Store, error) {
	return openStore(filepath.Dir(path), filepath.Base(path), false)
}

func openDataDir(dataDir string, custom bool) (*Store, error) {
	return openStore(dataDir, defaultDatabaseName, custom)
}

func openStore(dataDir, databaseName string, custom bool) (*Store, error) {
	dataDir, err := PrepareDataDirectory(dataDir)
	if err != nil {
		return nil, err
	}
	imagesDir := filepath.Join(dataDir, imagesDirectoryName)
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		return nil, fmt.Errorf("create images directory: %w", err)
	}
	databasePath := filepath.Join(dataDir, databaseName)
	if _, err := os.Stat(databasePath); err == nil {
		if err := validateSQLiteFile(databasePath); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	// A single connection is enough for this desktop app and avoids write-lock
	// contention between the clipboard worker and frontend service calls.
	db.SetMaxOpenConns(1)

	store := &Store{db: db, dataDir: dataDir, imagesDir: imagesDir, custom: custom}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.migrateLegacyImages(); err != nil {
		log.Printf("migrate legacy clipboard images failed: %v", err)
	}
	return store, nil
}

// DataDir returns the absolute directory storing the database and images.
func (s *Store) DataDir() string {
	if s == nil {
		return ""
	}
	return s.dataDir
}

// ImagesDir returns the absolute directory storing clipboard images.
func (s *Store) ImagesDir() string {
	if s == nil {
		return ""
	}
	return s.imagesDir
}

// IsCustom reports whether a custom data directory is configured.
func (s *Store) IsCustom() bool {
	return s != nil && s.custom
}

// Warning returns a startup storage warning, if any.
func (s *Store) Warning() string {
	if s == nil {
		return ""
	}
	return s.warning
}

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
	defer rows.Close()

	items := make([]clipboard.Item, 0, limit)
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
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate clipboard items: %w", err)
	}
	return items, nil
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

// Close releases the SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) toStoredPath(path string) string {
	if rel, ok := relativeInside(path, s.dataDir); ok {
		return rel
	}
	return filepath.Clean(path)
}

func (s *Store) resolvePath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.dataDir, path)
}

func (s *Store) removeManagedImage(storedPath string) error {
	resolved := s.resolvePath(storedPath)
	if _, ok := relativeInside(resolved, s.imagesDir); !ok {
		return nil
	}
	if err := os.Remove(resolved); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func relativeInside(path, base string) (string, bool) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(absBase, absPath)
	if err != nil {
		return "", false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}
