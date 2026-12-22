//go:build windows

package windows

import (
	"fmt"
	"log"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"clipboard-manager/clipboard"
)

const (
	cfDIB             = 8
	cfUnicodeText     = 13
	cfDIBV5           = 17
	maxClipboardBytes = 256 * 1024 * 1024
)

type clipboardSnapshot struct {
	text        string
	imageData   []byte
	imageFormat uintptr
}

// capture only holds the Windows clipboard open while copying raw data into
// process-owned memory. Image decoding and file I/O happen after CloseClipboard.
func (l *ClipboardListener) capture(sequence uint32) bool {
	snapshot, err := readClipboardSnapshot(l.hwnd)
	if err != nil {
		return false
	}

	if len(snapshot.imageData) == 0 && snapshot.text != "" {
		log.Printf("clipboard text (sequence=%d): %q", sequence, snapshot.text)
		l.emitRecord(clipboard.Item{
			ID: fmt.Sprintf("text-%d-%d", sequence, time.Now().UnixNano()), Type: clipboard.TextType,
			Preview: snapshot.text, Sequence: sequence, CapturedAt: time.Now().Format(time.RFC3339Nano),
		})
		return true
	}

	if len(snapshot.imageData) == 0 {
		return true
	}

	img, err := decodeDIB(snapshot.imageData)
	if err != nil {
		log.Printf("decode image clipboard data failed (sequence=%d, format=%d): %v", sequence, snapshot.imageFormat, err)
		return true
	}
	path, err := savePNG(l.imageDir, img)
	if err != nil {
		log.Printf("save clipboard image failed (sequence=%d): %v", sequence, err)
	} else {
		log.Printf("clipboard image saved (sequence=%d, format=%d, size=%dx%d)", sequence, snapshot.imageFormat, img.Bounds().Dx(), img.Bounds().Dy())
		l.suppressClipboardWriterUpdates()
		if err := writeImageClipboard(l.hwnd, snapshot.imageData, snapshot.imageFormat, path); err != nil {
			log.Printf("write image back to clipboard failed (sequence=%d): %v", sequence, err)
		} else {
			// Extend the window after the write as well, because Windows may
			// deliver format notifications asynchronously.
			l.suppressClipboardWriterUpdates()
		}
		l.emitRecord(clipboard.Item{
			ID: fmt.Sprintf("image-%d-%d", sequence, time.Now().UnixNano()), Type: clipboard.ImageType,
			Preview: filepath.Base(path), Path: path, Width: img.Bounds().Dx(), Height: img.Bounds().Dy(),
			Sequence: sequence, CapturedAt: time.Now().Format(time.RFC3339Nano),
		})
	}
	return true
}

func (l *ClipboardListener) emitRecord(record clipboard.Item) {
	if l.onRecord == nil {
		return
	}
	if err := l.onRecord(record); err != nil {
		log.Printf("process clipboard item %s: %v", record.ID, err)
	}
}

func readClipboardSnapshot(hwnd uintptr) (clipboardSnapshot, error) {
	ok, _, _ := procOpenClipboard.Call(hwnd)
	if ok == 0 {
		return clipboardSnapshot{}, fmt.Errorf("OpenClipboard failed")
	}
	defer procCloseClipboard.Call()

	var snapshot clipboardSnapshot
	if available, _, _ := procIsClipboardFmt.Call(cfUnicodeText); available != 0 {
		text, err := readUnicodeText()
		if err != nil {
			log.Printf("read clipboard text failed: %v", err)
		} else {
			snapshot.text = text
		}
	}

	for _, format := range []uintptr{cfDIBV5, cfDIB} {
		available, _, _ := procIsClipboardFmt.Call(format)
		if available == 0 {
			continue
		}
		data, err := readGlobalMemory(format)
		if err != nil {
			log.Printf("read image clipboard data failed (format=%d): %v", format, err)
			continue
		}
		snapshot.imageData = data
		snapshot.imageFormat = format
		break
	}
	return snapshot, nil
}

func readUnicodeText() (string, error) {
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size == 0 || size > maxClipboardBytes {
		return "", fmt.Errorf("invalid text size: %d", size)
	}
	values := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), int(size/2))
	return syscall.UTF16ToString(values), nil
}

func readGlobalMemory(format uintptr) ([]byte, error) {
	h, _, _ := procGetClipboardData.Call(format)
	if h == 0 {
		return nil, fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil, fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size < 40 || size > maxClipboardBytes {
		return nil, fmt.Errorf("invalid DIB size: %d", size)
	}
	data := make([]byte, int(size))
	copy(data, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
	return data, nil
}
