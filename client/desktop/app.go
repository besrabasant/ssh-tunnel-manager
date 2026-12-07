// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

// Package desktop provides the Fyne desktop interface for SSH Tunnel Manager.
package desktop

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	applicationID            = "com.besrabasant.sshtm"
	windowTitle              = "SSH Tunnel Manager"
	windowWidth              = 900
	windowHeight             = 600
	dashboardRefreshInterval = 5 * time.Second
)

// Run starts the desktop application event loop.
func Run() {
	application := app.NewWithID(applicationID)
	window := application.NewWindow(windowTitle)
	model := newDashboard(window)
	window.Resize(fyne.NewSize(windowWidth, windowHeight))
	profiles := container.NewVScroll(model.list)
	window.SetContent(container.NewBorder(model.toolbar(), widget.NewLabel("Profiles are managed by sshtmd"), nil, nil, profiles))
	model.refresh()
	go model.refreshPeriodically()
	window.ShowAndRun()
}
