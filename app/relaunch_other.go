//go:build !windows

package app

import (
	"os"
	"os/exec"
)

func relaunchApplication(exe string) error {
	cmd := exec.Command(exe, os.Args[1:]...)
	return cmd.Start()
}
