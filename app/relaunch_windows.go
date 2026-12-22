//go:build windows

package app

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

func relaunchApplication(exe string) error {
	escaped := strings.ReplaceAll(exe, `"`, `""`)
	script := fmt.Sprintf(`ping 127.0.0.1 -n 3 >nul & start "" "%s"`, escaped)
	cmd := exec.Command("cmd.exe", "/D", "/C", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd.Start()
}
