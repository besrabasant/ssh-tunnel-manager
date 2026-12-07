// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"errors"
	"log"
	"net"

	"fyne.io/fyne/v2"
	"github.com/besrabasant/ssh-tunnel-manager/client/desktopctl"
)

// startWindowControl registers a single desktop instance and listens for tray actions.
func startWindowControl(window fyne.Window) (func(), bool) {
	listener, err := desktopctl.Listen()
	if errors.Is(err, desktopctl.ErrAlreadyRunning) {
		return revealExistingDesktop(), false
	}
	if err != nil {
		log.Printf("desktop tray control unavailable: %v", err)
		return func() {}, true
	}
	desktopctl.SetVisible(true)
	go applyWindowActions(window, desktopctl.Serve(listener))
	return closeWindowControl(listener), true
}

func revealExistingDesktop() func() {
	if err := desktopctl.Send(desktopctl.Show); err != nil {
		log.Printf("show existing desktop UI: %v", err)
	}
	return func() {}
}

func closeWindowControl(listener net.Listener) func() {
	return func() {
		if err := desktopctl.Close(listener); err != nil {
			log.Printf("close desktop tray control: %v", err)
		}
	}
}

func applyWindowActions(window fyne.Window, actions <-chan desktopctl.Action) {
	for action := range actions {
		queueWindowVisibility(window, action == desktopctl.Show)
	}
}

func queueWindowVisibility(window fyne.Window, visible bool) {
	fyne.Do(func() { setWindowVisible(window, visible) })
}

func setWindowVisible(window fyne.Window, visible bool) {
	desktopctl.SetVisible(visible)
	if visible {
		window.Show()
		return
	}
	window.Hide()
}
