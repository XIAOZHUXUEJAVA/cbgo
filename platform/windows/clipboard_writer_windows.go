//go:build windows

package windows

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

const (
	cfHDROP      = 15
	gmemMoveable = 0x0002
	gmemZeroInit = 0x0040
)

var (
	procEmptyClipboard = user32.NewProc("EmptyClipboard")
	procSetClipboard   = user32.NewProc("SetClipboardData")
	procGlobalAlloc    = kernel32.NewProc("GlobalAlloc")
	procGlobalFree     = kernel32.NewProc("GlobalFree")
)

func writeTextClipboard(hwnd uintptr, text string) error {
	values, err := syscall.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("encode clipboard text: %w", err)
	}
	data := make([]byte, len(values)*2)
	for i, value := range values {
		binary.LittleEndian.PutUint16(data[i*2:], value)
	}
	handle, err := allocClipboardGlobal(data)
	if err != nil {
		return err
	}
	if ok, _, _ := procOpenClipboard.Call(hwnd); ok == 0 {
		procGlobalFree.Call(handle)
		return fmt.Errorf("OpenClipboard failed while writing text")
	}
	defer procCloseClipboard.Call()
	if ok, _, _ := procEmptyClipboard.Call(); ok == 0 {
		procGlobalFree.Call(handle)
		return fmt.Errorf("EmptyClipboard failed while writing text")
	}
	if result, _, _ := procSetClipboard.Call(cfUnicodeText, handle); result == 0 {
		procGlobalFree.Call(handle)
		return fmt.Errorf("SetClipboardData(CF_UNICODETEXT) failed")
	}
	return nil
}

func writeFilesClipboard(hwnd uintptr, paths []string) error {
	data, err := makeDropFilesData(paths...)
	if err != nil {
		return err
	}
	handle, err := allocClipboardGlobal(data)
	if err != nil {
		return fmt.Errorf("allocate file-drop clipboard data: %w", err)
	}

	opened := false
	for attempt := 0; attempt < 10; attempt++ {
		if ok, _, _ := procOpenClipboard.Call(hwnd); ok != 0 {
			opened = true
			break
		}
		time.Sleep(time.Duration(attempt+1) * 20 * time.Millisecond)
	}
	if !opened {
		procGlobalFree.Call(handle)
		return fmt.Errorf("OpenClipboard failed while writing files")
	}
	defer procCloseClipboard.Call()

	if ok, _, _ := procEmptyClipboard.Call(); ok == 0 {
		procGlobalFree.Call(handle)
		return fmt.Errorf("EmptyClipboard failed while writing files")
	}
	if result, _, _ := procSetClipboard.Call(cfHDROP, handle); result == 0 {
		procGlobalFree.Call(handle)
		return fmt.Errorf("SetClipboardData(CF_HDROP) failed")
	}
	return nil
}

type clipboardDataEntry struct {
	format uintptr
	name   string
	data   []byte
}

func writeImageClipboard(hwnd uintptr, pngFormat uintptr, pngData, dibData, dibV5Data, dropData []byte, extraEntries ...clipboardDataEntry) error {
	entries := []clipboardDataEntry{
		{format: cfDIB, name: "CF_DIB", data: dibData},
		{format: cfDIBV5, name: "CF_DIBV5", data: dibV5Data},
		{format: pngFormat, name: "PNG", data: pngData},
		{format: cfHDROP, name: "CF_HDROP", data: dropData},
	}
	for _, extra := range extraEntries {
		if extra.format == 0 || len(extra.data) == 0 {
			continue
		}
		entries = append(entries, extra)
	}
	return writeClipboardEntries(hwnd, entries)
}

func writeClipboardEntries(hwnd uintptr, entries []clipboardDataEntry) error {
	handles := make([]uintptr, len(entries))
	freeRemaining := func() {
		for i := range handles {
			if handles[i] != 0 {
				procGlobalFree.Call(handles[i])
				handles[i] = 0
			}
		}
	}
	for i := range entries {
		handle, err := allocClipboardGlobal(entries[i].data)
		if err != nil {
			freeRemaining()
			return fmt.Errorf("allocate %s clipboard data: %w", entries[i].name, err)
		}
		handles[i] = handle
	}

	opened := false
	for attempt := 0; attempt < 10; attempt++ {
		if ok, _, _ := procOpenClipboard.Call(hwnd); ok != 0 {
			opened = true
			break
		}
		time.Sleep(time.Duration(attempt+1) * 20 * time.Millisecond)
	}
	if !opened {
		freeRemaining()
		return fmt.Errorf("OpenClipboard failed while writing clipboard data")
	}
	defer procCloseClipboard.Call()

	if ok, _, _ := procEmptyClipboard.Call(); ok == 0 {
		freeRemaining()
		return fmt.Errorf("EmptyClipboard failed while writing clipboard data")
	}
	for i := range entries {
		if result, _, _ := procSetClipboard.Call(entries[i].format, handles[i]); result == 0 {
			freeRemaining()
			return fmt.Errorf("SetClipboardData(%s) failed", entries[i].name)
		}
		handles[i] = 0
	}
	return nil
}

func allocClipboardGlobal(data []byte) (uintptr, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("cannot allocate empty clipboard data")
	}
	h, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(len(data)))
	if h == 0 {
		return 0, fmt.Errorf("GlobalAlloc failed")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		procGlobalFree.Call(h)
		return 0, fmt.Errorf("GlobalLock failed")
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(ptr)), len(data)), data)
	procGlobalUnlock.Call(h)
	return h, nil
}
