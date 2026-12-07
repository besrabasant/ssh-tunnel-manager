// SPDX-License-Identifier: MIT
// Version: 1.0.0

//go:build linux || darwin

package tray

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const commandName = "tray"

// Start launches the tray indicator in a detached process and returns.
func Start() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve sshtm executable: %w", err)
	}
	command := exec.Command(executable, commandName, "--"+BackgroundFlagName)
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start tray indicator: %w", err)
	}
	return command.Process.Release()
}
