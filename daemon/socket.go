// SPDX-License-Identifier: MIT
// Version: 1.0.0

package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/config"
)

// listenDaemonSocket binds sshtmd to an owner-only Unix domain socket.
func listenDaemonSocket() (net.Listener, string, error) {
	path, err := config.ResolveDaemonSocketPath()
	if err != nil {
		return nil, "", err
	}
	if err := removeStaleSocket(path); err != nil {
		return nil, "", err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, "", fmt.Errorf("listen on daemon socket %q: %w", path, err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		listener.Close()
		os.Remove(path)
		return nil, "", fmt.Errorf("restrict daemon socket permissions: %w", err)
	}
	return listener, path, nil
}

// removeStaleSocket removes only a refused Unix socket and preserves active paths.
func removeStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("daemon socket path %q exists and is not a socket", path)
	}
	connection, err := net.DialTimeout("unix", path, 200*time.Millisecond)
	if err == nil {
		connection.Close()
		return fmt.Errorf("daemon is already listening on %q", path)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("check existing daemon socket %q: %w", path, err)
	}
	return os.Remove(path)
}

// closeDaemonSocket closes the listener and removes its socket file.
func closeDaemonSocket(listener net.Listener, path string) {
	listener.Close()
	os.Remove(path)
}
