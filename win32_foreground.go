package main

import (
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	swShow        = 5
	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpShowWindow = 0x0040
	hwndTopmost   = ^uintptr(0)
)

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	user32                    = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procGetCurrentThreadID    = kernel32.NewProc("GetCurrentThreadId")
	procAttachThreadInput     = user32.NewProc("AttachThreadInput")
	procShowWindow            = user32.NewProc("ShowWindow")
	procBringWindowToTop      = user32.NewProc("BringWindowToTop")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
)

func foregroundHWND() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

func forceQuickWindowForeground(hwnd uintptr) bool {
	activated := false
	application.InvokeSync(func() {
		foreground := foregroundHWND()
		if foreground == hwnd {
			activated = true
			return
		}
		currentThread, _, _ := procGetCurrentThreadID.Call()
		foregroundThread, _, _ := procGetWindowThreadProcID.Call(foreground)
		attached := false
		if foregroundThread != 0 && foregroundThread != currentThread {
			if ok, _, _ := procAttachThreadInput.Call(currentThread, foregroundThread, 1); ok != 0 {
				attached = true
			}
		}
		procShowWindow.Call(hwnd, swShow)
		procBringWindowToTop.Call(hwnd)
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
		procSetForegroundWindow.Call(hwnd)
		if attached {
			procAttachThreadInput.Call(currentThread, foregroundThread, 0)
		}
		activated = foregroundHWND() == hwnd
	})
	return activated
}
