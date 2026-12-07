// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build linux || darwin

// Package desktopctl controls the optional desktop window from the system tray.
package desktopctl

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	socketDirectoryName = "sshtm"
	socketFileName      = "desktop.sock"
	controlTimeout      = 2 * time.Second
	privateDirectory    = 0o700
	privateSocket       = 0o600
)

var (
	// ErrAlreadyRunning reports that another desktop app owns the control socket.
	ErrAlreadyRunning = errors.New("desktop UI is already running")
	// ErrUnavailable reports that no desktop app is listening for tray requests.
	ErrUnavailable = errors.New("desktop UI is not running")
)

// Listen creates a private local socket for desktop visibility requests.
func Listen() (net.Listener, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}
	return listenAt(path)
}

// Close stops the control listener and removes its private socket file.
func Close(listener net.Listener) error {
	path, err := socketPath()
	if err != nil {
		return err
	}
	if err = listener.Close(); err != nil {
		return fmt.Errorf("close desktop control listener: %w", err)
	}
	if err = os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove desktop control socket: %w", err)
	}
	return nil
}

// Serve accepts tray requests and forwards them to the desktop event loop.
func Serve(listener net.Listener) <-chan Action {
	actions := make(chan Action, 1)
	go acceptRequests(listener, actions)
	return actions
}

func socketPath() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolve desktop control directory: %w", err)
	}
	return filepath.Join(cache, socketDirectoryName, socketFileName), nil
}

func listenAt(path string) (net.Listener, error) {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, privateDirectory); err != nil {
		return nil, fmt.Errorf("create desktop control directory: %w", err)
	}
	if err := os.Chmod(directory, privateDirectory); err != nil {
		return nil, fmt.Errorf("secure desktop control directory: %w", err)
	}
	if existingDesktop(path) {
		return nil, ErrAlreadyRunning
	}
	_ = os.Remove(path)
	return listenSocket(path)
}

func existingDesktop(path string) bool {
	connection, err := net.DialTimeout("unix", path, controlTimeout)
	if err != nil {
		return false
	}
	_ = connection.Close()
	return true
}

func listenSocket(path string) (net.Listener, error) {
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen for desktop control: %w", err)
	}
	if err = os.Chmod(path, privateSocket); err != nil {
		_ = listener.Close()
		return nil, fmt.Errorf("secure desktop control socket: %w", err)
	}
	return listener, nil
}

func acceptRequests(listener net.Listener, actions chan<- Action) {
	defer close(actions)
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		go handleRequest(connection, actions)
	}
}

func handleRequest(connection net.Conn, actions chan<- Action) {
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(controlTimeout))
	forwardRequest(connection, actions)
}

func dialControl() (net.Conn, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}
	connection, err := net.DialTimeout("unix", path, controlTimeout)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return connection, nil
}

// Send transmits one visibility request to the desktop app.
func Send(action Action) error {
	connection, err := dialControl()
	if err != nil {
		return err
	}
	defer connection.Close()
	return exchange(connection, action)
}
