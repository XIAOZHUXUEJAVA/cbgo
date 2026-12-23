package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cbgo/clipboard"
	"cbgo/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const imageFormatSetting = "image_format"

// StorageInfo describes the active storage location for the settings page.
type StorageInfo struct {
	DataDir        string `json:"dataDir"`
	DefaultDataDir string `json:"defaultDataDir"`
	IsCustom       bool   `json:"isCustom"`
	Warning        string `json:"warning"`
}

// DataDirectoryInfo describes a directory selected as a storage target.
type DataDirectoryInfo struct {
	Path        string `json:"path"`
	HasDatabase bool   `json:"hasDatabase"`
	IsCurrent   bool   `json:"isCurrent"`
}

// StorageService allows the user to inspect and change the data directory.
type StorageService struct {
	store *storage.Store
	app   *application.App

	mu         sync.Mutex
	restarting atomic.Bool

	formatMu    sync.RWMutex
	imageFormat string
}

func NewStorageService(store *storage.Store, wailsApp *application.App) *StorageService {
	service := &StorageService{store: store, app: wailsApp, imageFormat: clipboard.DefaultImageFormat}
	if store != nil {
		if saved, err := store.GetSetting(imageFormatSetting); err == nil {
			service.imageFormat = clipboard.NormalizeImageFormat(saved)
		}
	}
	return service
}

// GetImageFormat returns the format used when saving newly captured images.
func (s *StorageService) GetImageFormat() string {
	if s == nil {
		return clipboard.DefaultImageFormat
	}
	s.formatMu.RLock()
	defer s.formatMu.RUnlock()
	return clipboard.NormalizeImageFormat(s.imageFormat)
}

// SetImageFormat persists the format used when saving newly captured images.
// Existing records keep their original format.
func (s *StorageService) SetImageFormat(format string) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("storage service is not initialized")
	}
	normalized, ok := clipboard.ParseImageFormat(format)
	if !ok {
		return fmt.Errorf("不支持的图片格式：%s", format)
	}
	if err := s.store.SetSetting(imageFormatSetting, normalized); err != nil {
		return fmt.Errorf("保存图片格式失败：%w", err)
	}
	s.formatMu.Lock()
	s.imageFormat = normalized
	s.formatMu.Unlock()
	return nil
}

// GetStorageInfo returns the active and default storage locations.
func (s *StorageService) GetStorageInfo() StorageInfo {
	if s == nil || s.store == nil {
		return StorageInfo{}
	}
	return StorageInfo{
		DataDir:        s.store.DataDir(),
		DefaultDataDir: storage.DefaultDataDir(),
		IsCustom:       s.store.IsCustom(),
		Warning:        s.store.Warning(),
	}
}

// PickDataDirectory opens the native folder picker and returns the selected path.
func (s *StorageService) PickDataDirectory() (string, error) {
	if s == nil || s.app == nil || s.store == nil {
		return "", fmt.Errorf("storage service is not initialized")
	}
	selected, err := s.app.Dialog.OpenFile().
		SetTitle("选择数据目录").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		SetDirectory(s.store.DataDir()).
		PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", fmt.Errorf("选择数据目录失败：%w", err)
	}
	return selected, nil
}

// InspectDataDirectory validates a candidate directory before switching.
func (s *StorageService) InspectDataDirectory(path string) (DataDirectoryInfo, error) {
	if s == nil || s.store == nil {
		return DataDirectoryInfo{}, fmt.Errorf("storage service is not initialized")
	}
	abs, err := storage.PrepareDataDirectory(path)
	if err != nil {
		return DataDirectoryInfo{}, err
	}
	hasDatabase := storage.HasDatabase(abs)
	if hasDatabase {
		if err := storage.ValidateDatabaseFile(abs); err != nil {
			return DataDirectoryInfo{}, err
		}
	}
	return DataDirectoryInfo{
		Path:        abs,
		HasDatabase: hasDatabase,
		IsCurrent:   sameDirectory(abs, s.store.DataDir()),
	}, nil
}

// ChangeDataDirectory migrates the current data to a new directory and stores
// the preference. The caller restarts the application to apply the change.
func (s *StorageService) ChangeDataDirectory(path string) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("storage service is not initialized")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	target, err := storage.PrepareDataDirectory(path)
	if err != nil {
		return err
	}
	if sameDirectory(target, s.store.DataDir()) {
		return nil
	}
	if _, err := storage.MigrateData(s.store, target, false); err != nil {
		return fmt.Errorf("更改数据目录失败：%w", err)
	}
	if err := storage.SaveDataDirectory(target); err != nil {
		return fmt.Errorf("保存数据目录配置失败：%w", err)
	}
	return nil
}

// ResetDataDirectory migrates current data back to the default directory and
// removes the custom directory override. The caller restarts the application.
func (s *StorageService) ResetDataDirectory() error {
	if s == nil || s.store == nil {
		return fmt.Errorf("storage service is not initialized")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	defaultDir := storage.DefaultDataDir()
	if defaultDir == "" {
		return fmt.Errorf("无法获取默认数据目录")
	}
	if !sameDirectory(defaultDir, s.store.DataDir()) {
		if _, err := storage.MigrateData(s.store, defaultDir, true); err != nil {
			return fmt.Errorf("恢复默认数据目录失败：%w", err)
		}
	}
	if err := storage.SaveDataDirectory(""); err != nil {
		return fmt.Errorf("保存数据目录配置失败：%w", err)
	}
	return nil
}

// RestartApplication launches a fresh instance and exits the current one so
// the new data directory takes effect.
func (s *StorageService) RestartApplication() error {
	if s == nil || s.app == nil {
		return fmt.Errorf("storage service is not initialized")
	}
	if !s.restarting.CompareAndSwap(false, true) {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		s.restarting.Store(false)
		return fmt.Errorf("获取程序路径失败：%w", err)
	}
	if err := relaunchApplication(exe); err != nil {
		s.restarting.Store(false)
		return fmt.Errorf("重启应用失败：%w", err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		s.app.Quit()
	}()
	return nil
}

func sameDirectory(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB))
}
