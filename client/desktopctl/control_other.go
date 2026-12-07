// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build !linux && !darwin

// Package desktopctl provides a platform fallback for desktop visibility control.
package desktopctl

import (
	"errors"
	"net"
)

// Action describes a visibility request on platforms with tray control support.
type Action string

const (
	// Show makes the desktop window visible.
	Show Action = "show"
	// Hide conceals the desktop window while leaving the app running.
	ActionHide Action = "hide"
)

var (
	ErrUnavailable       = errors.New("desktop visibility control is unavailable on this platform")
	ErrAlreadyRunning    = errors.New("desktop UI is already running")
	ErrInvalidVisibility = errors.New("invalid desktop visibility response")
)

// Listen reports that this platform has no local tray control socket.
func Listen() (net.Listener, error) { return nil, ErrUnavailable }

// Close preserves the fallback behavior when no listener is available.
func Close(net.Listener) error { return nil }

// Serve returns a closed action stream when platform control is unavailable.
func Serve(net.Listener) <-chan Action {
	actions := make(chan Action)
	close(actions)
	return actions
}

// Send reports that desktop visibility control is unavailable on this platform.
func Send(Action) error { return ErrUnavailable }

// SetVisible preserves the fallback behavior where tray control is unavailable.
func SetVisible(bool) {}

// Visible reports that visibility cannot be queried on this platform.
func Visible() (bool, error) { return false, ErrUnavailable }

// ShowOrLaunch reports that desktop visibility control is unavailable on this platform.
func ShowOrLaunch() error { return ErrUnavailable }
