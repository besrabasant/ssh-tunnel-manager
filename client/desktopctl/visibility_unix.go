// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build linux || darwin

package desktopctl

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"time"
)

const (
	requestShow     = "show"
	requestHide     = "hide"
	requestStatus   = "status"
	responseOK      = "ok"
	responseVisible = "visible"
	responseHidden  = "hidden"
)

// Action describes a show or hide request received from the system tray.
type Action string

const (
	// Show makes the desktop window visible.
	Show Action = requestShow
	// ActionHide conceals the desktop window while leaving the app running.
	ActionHide Action = requestHide
)

var (
	// ErrInvalidVisibility reports a malformed response from the desktop control socket.
	ErrInvalidVisibility = errors.New("invalid desktop visibility response")
	windowVisible        atomic.Bool
)

// SetVisible records the window visibility for the tray menu.
func SetVisible(visible bool) { windowVisible.Store(visible) }

// Visible reports whether the desktop window is visible to the tray process.
func Visible() (bool, error) {
	connection, err := dialControl()
	if err != nil {
		return false, err
	}
	defer connection.Close()
	return queryVisibility(connection)
}

func forwardRequest(connection net.Conn, actions chan<- Action) {
	request, err := bufio.NewReader(connection).ReadString('\n')
	if err != nil {
		return
	}
	request = strings.TrimSpace(request)
	if request == requestStatus {
		respondVisibility(connection)
		return
	}
	if !sendAction(connection, actions, Action(request)) {
		return
	}
	_, _ = connection.Write([]byte(responseOK + "\n"))
}

func respondVisibility(connection net.Conn) {
	response := responseHidden
	if windowVisible.Load() {
		response = responseVisible
	}
	_, _ = connection.Write([]byte(response + "\n"))
}

func sendAction(connection net.Conn, actions chan<- Action, action Action) bool {
	if action != Show && action != ActionHide {
		return false
	}
	select {
	case actions <- action:
		return true
	case <-time.After(controlTimeout):
		return false
	}
}

func exchange(connection net.Conn, action Action) error {
	_ = connection.SetDeadline(time.Now().Add(controlTimeout))
	if _, err := connection.Write([]byte(string(action) + "\n")); err != nil {
		return fmt.Errorf("send desktop visibility request: %w", err)
	}
	return readResponse(connection)
}

func queryVisibility(connection net.Conn) (bool, error) {
	_ = connection.SetDeadline(time.Now().Add(controlTimeout))
	if _, err := connection.Write([]byte(requestStatus + "\n")); err != nil {
		return false, fmt.Errorf("request desktop visibility: %w", err)
	}
	response, err := bufio.NewReader(connection).ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("read desktop visibility: %w", err)
	}
	return parseVisibility(response)
}

func parseVisibility(response string) (bool, error) {
	switch strings.TrimSpace(response) {
	case responseVisible:
		return true, nil
	case responseHidden:
		return false, nil
	default:
		return false, ErrInvalidVisibility
	}
}

func readResponse(connection net.Conn) error {
	response, err := bufio.NewReader(connection).ReadString('\n')
	if err != nil {
		return fmt.Errorf("read desktop control response: %w", err)
	}
	if strings.TrimSpace(response) != responseOK {
		return fmt.Errorf("desktop control request was rejected: %s", strings.TrimSpace(response))
	}
	return nil
}
