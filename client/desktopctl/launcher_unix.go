// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build linux || darwin

package desktopctl

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const desktopBinaryName = "sshtm-desktop"

// ShowOrLaunch reveals the desktop app or starts it when it is not running.
func ShowOrLaunch() error {
	if err := Send(Show); !errors.Is(err, ErrUnavailable) {
		return err
	}
	return launchDesktop()
}

func launchDesktop() error {
	executable, err := resolveDesktopExecutable()
	if err != nil {
		return err
	}
	return startDesktop(executable)
}

func resolveDesktopExecutable() (string, error) {
	if executable, err := exec.LookPath(desktopBinaryName); err == nil {
		return executable, nil
	}
	current, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve optional desktop app: %w", err)
	}
	candidate := filepath.Join(filepath.Dir(current), desktopBinaryName)
	if info, statErr := os.Stat(candidate); statErr == nil && info.Mode().IsRegular() {
		return candidate, nil
	}
	return "", fmt.Errorf("optional desktop app %q is not installed", desktopBinaryName)
}

func startDesktop(executable string) error {
	command := exec.Command(executable)
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := command.Start(); err != nil {
		return fmt.Errorf("launch desktop app: %w", err)
	}
	return command.Process.Release()
}
