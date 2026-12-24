//go:build !windows

package app

import "fmt"

func autostartEnabled() bool {
	return false
}

func setAutostartEnabled(bool) error {
	return fmt.Errorf("开机自启动仅支持 Windows")
}
