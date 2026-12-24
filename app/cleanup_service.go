package app

import (
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"cbgo/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	historyCleanedEvent = "clipboard:history-cleaned"
	cleanupInterval     = time.Hour
)

// AutoCleanupSettings configures automatic history cleanup. Zero disables a rule.
type AutoCleanupSettings struct {
	MaxRecords int   `json:"maxRecords"`
	MaxDays    int   `json:"maxDays"`
	MaxImageMB int64 `json:"maxImageMB"`
}

// CleanupService persists auto cleanup limits and applies them on startup,
// after captures, on a timer, and immediately when settings change.
type CleanupService struct {
	store *storage.Store
	app   *application.App
	now   func() time.Time

	mu      sync.Mutex
	running atomic.Bool
	pending atomic.Bool
}

func NewCleanupService(store *storage.Store, wailsApp *application.App) *CleanupService {
	return &CleanupService{store: store, app: wailsApp, now: time.Now}
}

func normalizeAutoCleanupSettings(settings AutoCleanupSettings) AutoCleanupSettings {
	if settings.MaxRecords < 0 {
		settings.MaxRecords = 0
	}
	if settings.MaxDays < 0 {
		settings.MaxDays = 0
	}
	if settings.MaxImageMB < 0 {
		settings.MaxImageMB = 0
	}
	return settings
}

func toCleanupPolicy(settings AutoCleanupSettings) storage.CleanupPolicy {
	return storage.CleanupPolicy{
		MaxRecords: settings.MaxRecords,
		MaxDays:    settings.MaxDays,
		MaxImageMB: settings.MaxImageMB,
	}
}

// GetAutoCleanupSettings returns the saved auto cleanup limits.
func (s *CleanupService) GetAutoCleanupSettings() AutoCleanupSettings {
	if s == nil || s.store == nil {
		return AutoCleanupSettings{}
	}
	policy, err := s.store.GetCleanupPolicy()
	if err != nil {
		log.Printf("read auto cleanup settings failed: %v", err)
		return AutoCleanupSettings{}
	}
	return AutoCleanupSettings{
		MaxRecords: policy.MaxRecords,
		MaxDays:    policy.MaxDays,
		MaxImageMB: policy.MaxImageMB,
	}
}

// SetAutoCleanupSettings persists the limits and runs cleanup immediately. It
// returns the number of records removed by the immediate pass.
func (s *CleanupService) SetAutoCleanupSettings(settings AutoCleanupSettings) (int, error) {
	if s == nil || s.store == nil {
		return 0, fmt.Errorf("cleanup service is not initialized")
	}
	normalized := normalizeAutoCleanupSettings(settings)
	if err := s.store.SetCleanupPolicy(toCleanupPolicy(normalized)); err != nil {
		return 0, fmt.Errorf("保存自动清理设置失败：%w", err)
	}
	result, err := s.runNow()
	if err != nil {
		return 0, fmt.Errorf("应用自动清理设置失败：%w", err)
	}
	return result.Removed, nil
}

func (s *CleanupService) runNow() (storage.CleanupResult, error) {
	if s == nil || s.store == nil {
		return storage.CleanupResult{}, fmt.Errorf("cleanup service is not initialized")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if s.now != nil {
		now = s.now()
	}
	result, err := s.store.RunAutoCleanup(now)
	if err != nil {
		return storage.CleanupResult{}, err
	}
	if result.Removed > 0 && s.app != nil {
		s.app.Event.Emit(historyCleanedEvent, result)
	}
	return result, nil
}

func (s *CleanupService) trigger() {
	if s == nil || s.store == nil {
		return
	}
	s.pending.Store(true)
	if !s.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		for {
			s.pending.Store(false)
			if _, err := s.runNow(); err != nil {
				log.Printf("auto cleanup failed: %v", err)
			}
			if s.pending.Load() {
				continue
			}
			s.running.Store(false)
			if !s.pending.Load() {
				return
			}
			if !s.running.CompareAndSwap(false, true) {
				return
			}
		}
	}()
}

func (s *CleanupService) startPeriodic() func() {
	if s == nil || s.store == nil {
		return func() {}
	}
	ticker := time.NewTicker(cleanupInterval)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ticker.C:
				s.trigger()
			case <-done:
				ticker.Stop()
				return
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(done) })
	}
}

// TriggerAutoCleanup starts an asynchronous cleanup pass, coalescing repeated
// triggers while one is already running.
func TriggerAutoCleanup(s *CleanupService) {
	if s != nil {
		s.trigger()
	}
}

// StartCleanupPeriodic triggers cleanup on an interval until the returned stop
// function is called.
func StartCleanupPeriodic(s *CleanupService) func() {
	if s == nil {
		return func() {}
	}
	return s.startPeriodic()
}
