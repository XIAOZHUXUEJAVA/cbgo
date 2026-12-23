package storage

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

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
