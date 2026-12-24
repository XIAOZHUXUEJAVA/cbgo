//go:build windows

package windows

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"cbgo/clipboard"
)

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmClipboardUpdate = 0x031D
	wsExToolWindow    = 0x00000080
	hwndMessage       = ^uintptr(2)
)

type point struct{ X, Y int32 }

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessage      = user32.NewProc("PostMessageW")
	procAddClipboard     = user32.NewProc("AddClipboardFormatListener")
	procRemoveClipboard  = user32.NewProc("RemoveClipboardFormatListener")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procIsClipboardFmt   = user32.NewProc("IsClipboardFormatAvailable")
	procGetClipboardData = user32.NewProc("GetClipboardData")
	procGetSequence      = user32.NewProc("GetClipboardSequenceNumber")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalSize       = kernel32.NewProc("GlobalSize")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
)

type RecordHandler func(clipboard.Item) error

type ClipboardListener struct {
	hwnd        uintptr
	classPtr    *uint16
	proc        uintptr
	jobs        chan uint32
	ready       chan error
	stopOnce    sync.Once
	onRecord    RecordHandler
	imageDir    string
	imageFormat func() string
	isPaused    func() bool
	// lastSequence tracks the most recently seen clipboard sequence so events
	// that arrive while paused are not captured after recording resumes.
	lastSequence atomic.Uint32
	// suppressUntil covers the WM_CLIPBOARDUPDATE burst produced when this
	// process republishes an image and a file-drop entry to the clipboard.
	// It also lets the worker discard already-queued notifications from the
	// same clipboard write instead of saving the same image repeatedly.
	suppressUntil atomic.Int64
}

// Start creates a message-only hidden window on a dedicated OS thread and
// registers it with the Windows clipboard format listener. imageFormat returns
// the storage format applied to newly captured images. isPaused reports whether
// capturing is temporarily disabled.
func StartClipboardListener(onRecord RecordHandler, imageDir string, imageFormat func() string, isPaused func() bool) (*ClipboardListener, error) {
	l := &ClipboardListener{
		jobs:        make(chan uint32, 16),
		ready:       make(chan error, 1),
		onRecord:    onRecord,
		imageDir:    imageDir,
		imageFormat: imageFormat,
		isPaused:    isPaused,
	}
	go l.run()
	if err := <-l.ready; err != nil {
		return nil, err
	}
	go l.captureWorker()
	return l, nil
}

func (l *ClipboardListener) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	className, err := syscall.UTF16PtrFromString(fmt.Sprintf("ClipboardManager.Listener.%d", time.Now().UnixNano()))
	if err != nil {
		l.ready <- err
		return
	}
	l.classPtr = className
	l.proc = syscall.NewCallback(l.windowProc)
	hInstance, _, _ := procGetModuleHandle.Call(0)
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   l.proc,
		HInstance:     hInstance,
		LpszClassName: className,
	}
	if atom, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		l.ready <- fmt.Errorf("RegisterClassExW failed: %w", callErr)
		return
	}

	hwnd, _, callErr := procCreateWindowEx.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		0,
		0,
		0, 0, 0, 0,
		hwndMessage,
		0,
		hInstance,
		0,
	)
	if hwnd == 0 {
		l.ready <- fmt.Errorf("CreateWindowExW failed: %w", callErr)
		return
	}
	l.hwnd = hwnd
	if ok, _, callErr := procAddClipboard.Call(hwnd); ok == 0 {
		procDestroyWindow.Call(hwnd)
		l.ready <- fmt.Errorf("AddClipboardFormatListener failed: %w", callErr)
		return
	}

	l.ready <- nil
	log.Printf("clipboard listener started (hwnd=0x%x)", hwnd)

	for {
		var m msg
		ret, _, callErr := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) == -1 {
			log.Printf("GetMessageW failed: %v", callErr)
			break
		}
		if ret == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	close(l.jobs)
}

// Stop asks the listener thread to destroy its hidden window and exit its message loop.
func (l *ClipboardListener) Stop() {
	l.stopOnce.Do(func() {
		if l.hwnd != 0 {
			procPostMessage.Call(l.hwnd, wmClose, 0, 0)
		}
	})
}

func (l *ClipboardListener) recordingPaused() bool {
	return l.isPaused != nil && l.isPaused()
}

func (l *ClipboardListener) suppressClipboardWriterUpdates() {
	l.suppressUntil.Store(time.Now().Add(750 * time.Millisecond).UnixNano())
}

func (l *ClipboardListener) isClipboardWriterSuppressed() bool {
	deadline := l.suppressUntil.Load()
	if deadline == 0 {
		return false
	}
	if time.Now().UnixNano() < deadline {
		return true
	}
	l.suppressUntil.CompareAndSwap(deadline, 0)
	return false
}

func (l *ClipboardListener) windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmClipboardUpdate:
		sequence, _, _ := procGetSequence.Call()
		if l.recordingPaused() {
			l.lastSequence.Store(uint32(sequence))
			return 0
		}
		if l.isClipboardWriterSuppressed() {
			log.Printf("ignored clipboard update generated by clipboard writer")
			return 0
		}
		select {
		case l.jobs <- uint32(sequence):
		default:
			log.Printf("clipboard capture queue is full; sequence %d was dropped", sequence)
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
	case wmDestroy:
		procRemoveClipboard.Call(hwnd)
		procPostQuitMessage.Call(0)
	default:
		ret, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
		return ret
	}
	return 0
}

func (l *ClipboardListener) captureWorker() {
	for sequence := range l.jobs {
		if l.recordingPaused() {
			l.lastSequence.Store(sequence)
			continue
		}
		if sequence == l.lastSequence.Load() || l.isClipboardWriterSuppressed() {
			continue
		}
		l.lastSequence.Store(sequence)
		// The clipboard owner may still be writing. A short retry window avoids
		// holding the clipboard open while another process is finishing its copy.
		var captured bool
		for attempt := 0; attempt < 5 && !captured; attempt++ {
			if l.recordingPaused() {
				captured = true
				break
			}
			if attempt > 0 {
				time.Sleep(time.Duration(attempt*25) * time.Millisecond)
			}
			captured = l.capture(sequence)
		}
		if !captured {
			log.Printf("clipboard sequence %d could not be captured after retries", sequence)
		}
	}
}
