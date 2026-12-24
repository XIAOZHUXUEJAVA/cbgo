//go:build windows

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	autostartRunKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartApprovedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	autostartValueName   = "cbgo"
)

func autostartExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取程序路径失败：%w", err)
	}
	if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
		exe = resolved
	}
	return filepath.Clean(exe), nil
}

func autostartCommand() (string, error) {
	exe, err := autostartExecutable()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`"%s" %s`, exe, AutostartLaunchArg), nil
}

func autostartCommandPath(command string) string {
	command = strings.TrimSpace(command)
	if strings.HasPrefix(command, `"`) {
		if end := strings.IndexByte(command[1:], '"'); end >= 0 {
			return command[1 : end+1]
		}
		return strings.Trim(command, `"`)
	}
	if fields := strings.Fields(command); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// autostartDisabledByTaskManager reports whether Task Manager's Startup tab
// has disabled the entry. Absent or enabled values both count as enabled.
func autostartDisabledByTaskManager() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartApprovedKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	data, _, err := key.GetBinaryValue(autostartValueName)
	if err != nil || len(data) == 0 {
		return false
	}
	return data[0] != 2
}

func clearStartupApproval() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartApprovedKey, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer key.Close()
	if err := key.DeleteValue(autostartValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func autostartEnabled() bool {
	exe, err := autostartExecutable()
	if err != nil {
		return false
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	command, _, err := key.GetStringValue(autostartValueName)
	if err != nil {
		return false
	}
	stored := autostartCommandPath(command)
	if stored == "" || !strings.EqualFold(filepath.Clean(stored), exe) {
		return false
	}
	return !autostartDisabledByTaskManager()
}

func setAutostartEnabled(enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开开机启动注册表项失败：%w", err)
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(autostartValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("取消开机自启动失败：%w", err)
		}
		_ = clearStartupApproval()
		return nil
	}

	command, err := autostartCommand()
	if err != nil {
		return err
	}
	if err := key.SetStringValue(autostartValueName, command); err != nil {
		return fmt.Errorf("设置开机自启动失败：%w", err)
	}
	if err := clearStartupApproval(); err != nil {
		return fmt.Errorf("设置开机自启动失败：%w", err)
	}
	return nil
}
