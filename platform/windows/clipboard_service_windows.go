//go:build windows

package windows

import (
	"fmt"
	"sync"
	"time"

	"cbgo/clipboard"
)

const (
	vkControl   = 0x11
	vkV         = 0x56
	keyeventfUp = 0x0002
)

var (
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procKeybdEvent          = user32.NewProc("keybd_event")
)

// ClipboardService coordinates writing a history item to the Windows
// clipboard and pasting it into the previously active application.
type ClipboardService struct {
	listener   *ClipboardListener
	targetHWnd uintptr
	mu         sync.Mutex
	onPasted   func()
}

func NewClipboardService(listener *ClipboardListener, onPasted func()) *ClipboardService {
	return &ClipboardService{listener: listener, onPasted: onPasted}
}

// RememberForegroundWindow stores the app that should receive the eventual paste.
func (s *ClipboardService) RememberForegroundWindow() {
	hwnd, _, _ := procGetForegroundWindow.Call(0)
	s.mu.Lock()
	s.targetHWnd = hwnd
	s.mu.Unlock()
}

// Paste writes a history item and sends Ctrl+V to the previously active app.
func (s *ClipboardService) Paste(item clipboard.Item) error {
	if s == nil || s.listener == nil || s.listener.hwnd == 0 {
		return fmt.Errorf("clipboard writer is not initialized")
	}
	s.listener.suppressClipboardWriterUpdates()

	var err error
	switch item.Type {
	case clipboard.TextType:
		err = writeTextClipboard(s.listener.hwnd, item.Preview)
	case clipboard.ImageType:
		err = writeStoredImageClipboard(s.listener.hwnd, item.Path)
	case clipboard.FileType:
		paths := item.Paths
		if len(paths) == 0 && item.Path != "" {
			paths = []string{item.Path}
		}
		err = writeFilesClipboard(s.listener.hwnd, paths)
	default:
		err = fmt.Errorf("unsupported clipboard record type: %s", item.Type)
	}
	if err != nil {
		return err
	}
	s.listener.suppressClipboardWriterUpdates()

	s.mu.Lock()
	target := s.targetHWnd
	s.mu.Unlock()
	if target != 0 {
		procSetForegroundWindow.Call(target)
		time.Sleep(80 * time.Millisecond)
		sendCtrlV()
	}
	if s.onPasted != nil {
		s.onPasted()
	}
	return nil
}

func sendCtrlV() {
	procKeybdEvent.Call(vkControl, 0, 0, 0)
	procKeybdEvent.Call(vkV, 0, 0, 0)
	procKeybdEvent.Call(vkV, 0, keyeventfUp, 0)
	procKeybdEvent.Call(vkControl, 0, keyeventfUp, 0)
}
