//go:build !windows

package windows

import (
	"fmt"

	"cbgo/clipboard"
)

type RecordHandler func(clipboard.Item) error
type ClipboardListener struct{}
type ClipboardService struct{}

func StartClipboardListener(_ RecordHandler, _ string, _ func() string, _ func() bool) (*ClipboardListener, error) {
	return nil, fmt.Errorf("clipboard listener is only supported on Windows")
}

func (l *ClipboardListener) Stop() {}
func NewClipboardService(_ *ClipboardListener, _ func()) *ClipboardService {
	return &ClipboardService{}
}
func (s *ClipboardService) RememberForegroundWindow() {}
func (s *ClipboardService) Paste(_ clipboard.Item) error {
	return fmt.Errorf("clipboard writer is only supported on Windows")
}
