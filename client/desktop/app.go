// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

// Package desktop provides the Fyne desktop interface for SSH Tunnel Manager.
package desktop

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

const (
	applicationID            = "com.besrabasant.sshtm"
	windowTitle              = "SSH Tunnel Manager"
	windowWidth              = 1180
	windowHeight             = 760
	windowMinimumWidth       = 820
	windowMinimumHeight      = 560
	dashboardRefreshInterval = 5 * time.Second
	newProfileShortcutHint   = "Ctrl+N  New profile"
	refreshShortcutHint      = "Ctrl+R  Refresh"
)

// Run starts the desktop application event loop.
func Run() {
	application := app.NewWithID(applicationID)
	application.Settings().SetTheme(newComicTheme())
	window := application.NewWindow(windowTitle)
	stopWindowControl, owner := startWindowControl(window)
	if !owner {
		return
	}
	defer stopWindowControl()
	model := newDashboard(window)
	window.Resize(fyne.NewSize(windowWidth, windowHeight))
	window.SetContent(model.shell())
	window.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) { model.showForm(configmanager.Entry{}, false) })
	window.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) { model.refresh() })
	model.refresh()
	go model.refreshPeriodically()
	window.ShowAndRun()
}
