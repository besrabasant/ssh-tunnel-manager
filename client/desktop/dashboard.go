// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"fmt"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

type dashboard struct {
	window  fyne.Window
	list    *fyne.Container
	status  *widget.Label
	active  map[string]activeTunnel
	loading atomic.Bool
}

func newDashboard(window fyne.Window) *dashboard {
	return &dashboard{window: window, list: container.NewVBox(), status: widget.NewLabel("Connecting to daemon…"), active: make(map[string]activeTunnel)}
}

func (d *dashboard) toolbar() fyne.CanvasObject {
	return container.NewHBox(widget.NewButton("Add profile", func() { d.showForm(configmanager.Entry{}, false) }), widget.NewButton("Refresh", d.refresh), d.status)
}

func (d *dashboard) refresh() {
	if !d.loading.CompareAndSwap(false, true) {
		return
	}
	go d.load()
}

func (d *dashboard) refreshPeriodically() {
	ticker := time.NewTicker(dashboardRefreshInterval)
	defer ticker.Stop()
	for range ticker.C {
		d.refresh()
	}
}

func (d *dashboard) load() {
	defer d.loading.Store(false)
	entries, err := loadProfiles()
	if err != nil {
		fyne.Do(func() { d.status.SetText(err.Error()) })
		return
	}
	active, err := loadActive()
	if err != nil {
		fyne.Do(func() { d.status.SetText(err.Error()) })
		return
	}
	fyne.Do(func() { d.render(entries, active) })
}

func (d *dashboard) render(entries []configmanager.Entry, active []activeTunnel) {
	d.active = make(map[string]activeTunnel, len(active))
	for _, tunnel := range active {
		d.active[tunnel.Name] = tunnel
	}
	d.list.RemoveAll()
	for _, entry := range entries {
		d.list.Add(d.profileRow(entry))
	}
	d.status.SetText(fmt.Sprintf("%d profiles · %d active", len(entries), len(active)))
}

func (d *dashboard) profileRow(entry configmanager.Entry) fyne.CanvasObject {
	active, running := d.active[entry.Name]
	state := "Stopped"
	if running {
		state = fmt.Sprintf("Running on localhost:%d · %d connections · sent %d B · received %d B", active.LocalPort, active.Connections, active.BytesSent, active.BytesReceived)
	}
	buttons := container.NewHBox(widget.NewButton(d.tunnelAction(running), func() { d.toggleTunnel(entry, running) }), widget.NewButton("Edit", func() { d.showForm(entry, true) }), widget.NewButton("Delete", func() { d.confirmDelete(entry.Name) }))
	return container.NewBorder(nil, nil, nil, buttons, container.NewVBox(widget.NewLabelWithStyle(entry.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), widget.NewLabel(entry.Server+" · "+entry.User+" → "+entry.RemoteHost+":"+fmt.Sprint(entry.RemotePort)+" · "+state)))
}

func (d *dashboard) tunnelAction(running bool) string {
	if running {
		return "Stop"
	}
	return "Start"
}

func (d *dashboard) showError(err error) {
	d.status.SetText(err.Error())
	dialog.ShowError(err, d.window)
}
