package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	appDirName            = "cbgo"
	legacyAppDirName      = "Clipboard Manager"
	defaultDatabaseName   = "clipboard.db"
	imagesDirectoryName   = "images"
	configFileName        = "config.json"
	legacyTempDirectory   = "clipboard-manager-demo"
	writeProbeFilePattern = ".clipboard-write-test-*"
)

type appConfig struct {
	DataDir string `json:"dataDir"`
}

func appDataDir() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("get local app data directory: %w", err)
	}
	return filepath.Join(cacheDir, appDirName), nil
}

// DefaultDataDir returns the default directory that stores the database and images.
func DefaultDataDir() string {
	dir, err := appDataDir()
	if err != nil {
		return ""
	}
	return filepath.Clean(dir)
}

func configPath() (string, error) {
	dir, err := appDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

func readConfiguredDataDir(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("read storage config: %w", err)
	}
	var config appConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return "", fmt.Errorf("parse storage config: %w", err)
	}
	configured := strings.TrimSpace(config.DataDir)
	if configured == "" {
		return "", nil
	}
	abs, err := filepath.Abs(configured)
	if err != nil {
		return "", fmt.Errorf("resolve configured data directory: %w", err)
	}
	return filepath.Clean(abs), nil
}

// SaveDataDirectory persists the custom data directory. An empty value removes
// the override so the default directory is used on the next launch.
func SaveDataDirectory(dataDir string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dataDir = strings.TrimSpace(dataDir)
	if dataDir == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove storage config: %w", err)
		}
		return nil
	}
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return fmt.Errorf("resolve data directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(appConfig{DataDir: filepath.Clean(abs)}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode storage config: %w", err)
	}
	tempPath := fmt.Sprintf("%s.tmp-%d", path, time.Now().UnixNano())
	if err := os.WriteFile(tempPath, data, 0o644); err != nil {
		return fmt.Errorf("write storage config: %w", err)
	}
	if err := replaceFile(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("replace storage config: %w", err)
	}
	return nil
}

// PrepareDataDirectory creates and validates a writable data directory.
func PrepareDataDirectory(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("数据目录不能为空")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("解析数据目录失败：%w", err)
	}
	abs = filepath.Clean(abs)
	if filepath.Dir(abs) == abs {
		return "", fmt.Errorf("不能直接使用磁盘根目录，请选择子目录")
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", fmt.Errorf("创建数据目录失败：%w", err)
	}
	probe, err := os.CreateTemp(abs, writeProbeFilePattern)
	if err != nil {
		return "", fmt.Errorf("数据目录不可写：%w", err)
	}
	probePath := probe.Name()
	if closeErr := probe.Close(); closeErr != nil {
		_ = os.Remove(probePath)
		return "", fmt.Errorf("数据目录不可写：%w", closeErr)
	}
	if err := os.Remove(probePath); err != nil {
		return "", fmt.Errorf("数据目录不可写：%w", err)
	}
	return abs, nil
}

// HasDatabase reports whether the directory already contains a history database.
func HasDatabase(dataDir string) bool {
	info, err := os.Stat(filepath.Join(dataDir, defaultDatabaseName))
	return err == nil && !info.IsDir()
}

// ValidateDatabaseFile checks that the directory contains a readable SQLite database.
func ValidateDatabaseFile(dataDir string) error {
	return validateSQLiteFile(filepath.Join(dataDir, defaultDatabaseName))
}

func validateSQLiteFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开数据库失败：%w", err)
	}
	defer file.Close()
	header := make([]byte, 16)
	if _, err := io.ReadFull(file, header); err != nil {
		return fmt.Errorf("目标目录中的 clipboard.db 不是有效的 SQLite 数据库")
	}
	if string(header) != "SQLite format 3\x00" {
		return fmt.Errorf("目标目录中的 clipboard.db 不是有效的 SQLite 数据库")
	}
	return nil
}

// MigrateData copies the current database and images into a new data directory.
// When overwrite is false and the target already has a database, the existing
// target data is left untouched.
func MigrateData(store *Store, target string, overwrite bool) (string, error) {
	if store == nil {
		return "", fmt.Errorf("store is not initialized")
	}
	target, err := PrepareDataDirectory(target)
	if err != nil {
		return "", err
	}
	if samePath(target, store.dataDir) {
		return target, nil
	}

	targetDB := filepath.Join(target, defaultDatabaseName)
	if !overwrite && fileExists(targetDB) {
		if err := ValidateDatabaseFile(target); err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Join(target, imagesDirectoryName), 0o755); err != nil {
			return "", fmt.Errorf("创建图片目录失败：%w", err)
		}
		return target, nil
	}

	tempDB := filepath.Join(target, fmt.Sprintf(".clipboard-migrate-%d.db", time.Now().UnixNano()))
	if err := store.BackupDatabase(tempDB); err != nil {
		return "", err
	}
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = os.Remove(tempDB)
		}
	}()

	if err := store.CopyImagesTo(filepath.Join(target, imagesDirectoryName)); err != nil {
		return "", err
	}

	var backupPath string
	if overwrite && fileExists(targetDB) {
		backupPath = targetDB + ".bak"
		_ = os.Remove(backupPath)
		if err := os.Rename(targetDB, backupPath); err != nil {
			return "", fmt.Errorf("备份目标数据库失败：%w", err)
		}
	}
	if err := os.Rename(tempDB, targetDB); err != nil {
		if backupPath != "" {
			_ = os.Rename(backupPath, targetDB)
		}
		return "", fmt.Errorf("写入目标数据库失败：%w", err)
	}
	cleanupTemp = false
	return target, nil
}

// migrateLegacyAppData moves the previous default app directory, including
// config.json, database and images, when the new default directory is absent.
func migrateLegacyAppData(defaultDir string) error {
	legacyDir := filepath.Join(filepath.Dir(defaultDir), legacyAppDirName)
	if samePath(legacyDir, defaultDir) {
		return nil
	}
	if _, err := os.Stat(legacyDir); err != nil {
		return nil
	}
	if _, err := os.Stat(defaultDir); err == nil {
		return nil
	}
	if err := os.Rename(legacyDir, defaultDir); err != nil {
		return fmt.Errorf("migrate legacy app data: %w", err)
	}
	return nil
}

func migrateLegacyDatabase(defaultDir string) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	legacyDir := filepath.Join(configDir, appDirName)
	if samePath(legacyDir, defaultDir) {
		return nil
	}
	legacyDB := filepath.Join(legacyDir, defaultDatabaseName)
	defaultDB := filepath.Join(defaultDir, defaultDatabaseName)
	if !fileExists(legacyDB) || fileExists(defaultDB) {
		return nil
	}
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		return fmt.Errorf("create default data directory: %w", err)
	}
	tempDB := defaultDB + ".migrating"
	if err := copyFile(legacyDB, tempDB); err != nil {
		_ = os.Remove(tempDB)
		return fmt.Errorf("migrate legacy database: %w", err)
	}
	if err := replaceFile(tempDB, defaultDB); err != nil {
		_ = os.Remove(tempDB)
		return fmt.Errorf("replace migrated database: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	target, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(target, source); err != nil {
		_ = target.Close()
		return err
	}
	return target.Close()
}

func replaceFile(tempPath, path string) error {
	if err := os.Rename(tempPath, path); err == nil {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(tempPath, path)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB))
}
