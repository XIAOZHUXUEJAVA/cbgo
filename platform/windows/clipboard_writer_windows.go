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

func writeImageClipboard(hwnd uintptr, imageData []byte, imageFormat uintptr, imagePath string) error {
	if len(imageData) == 0 {
		return fmt.Errorf("image clipboard payload is empty")
	}
	if imageFormat != cfDIB && imageFormat != cfDIBV5 {
		return fmt.Errorf("unsupported image clipboard format: %d", imageFormat)
	}

	dibHandle, err := allocClipboardGlobal(imageData)
	if err != nil {
		return fmt.Errorf("allocate image clipboard data: %w", err)
	}
	dropData, err := makeDropFilesData(imagePath)
	if err != nil {
		procGlobalFree.Call(dibHandle)
		return err
	}
	dropHandle, err := allocClipboardGlobal(dropData)
	if err != nil {
		procGlobalFree.Call(dibHandle)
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
		procGlobalFree.Call(dibHandle)
		procGlobalFree.Call(dropHandle)
		return fmt.Errorf("OpenClipboard failed while writing")
	}
	defer procCloseClipboard.Call()

	if ok, _, _ := procEmptyClipboard.Call(); ok == 0 {
		procGlobalFree.Call(dibHandle)
		procGlobalFree.Call(dropHandle)
		return fmt.Errorf("EmptyClipboard failed")
	}
	if handle, _, _ := procSetClipboard.Call(imageFormat, dibHandle); handle == 0 {
		procGlobalFree.Call(dibHandle)
		procGlobalFree.Call(dropHandle)
		return fmt.Errorf("SetClipboardData(%d) failed", imageFormat)
	}
	dibHandle = 0
	if handle, _, _ := procSetClipboard.Call(cfHDROP, dropHandle); handle == 0 {
		procGlobalFree.Call(dropHandle)
		return fmt.Errorf("SetClipboardData(CF_HDROP) failed")
	}
	dropHandle = 0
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
