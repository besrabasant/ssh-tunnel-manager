// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"fmt"
	"image/color"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

type dashboard struct {
	window   fyne.Window
	list     *fyne.Container
	status   *widget.Label
	plugins  *widget.Label
	active   map[string]activeTunnel
	loading  atomic.Bool
	activity *activityIndicator
}

func newDashboard(window fyne.Window) *dashboard {
	return &dashboard{window: window, list: container.NewVBox(), status: widget.NewLabel("Connecting to daemon…"), plugins: widget.NewLabel("Plugins: loading…"), active: make(map[string]activeTunnel), activity: newActivityIndicator()}
}

// shell assembles the banner, profile workflow, keyboard guide, and minimum window size.
func (d *dashboard) shell() fyne.CanvasObject {
	profiles := container.NewVScroll(d.list)
	header := container.NewVBox(comicHeader(), d.toolbar(), container.NewPadded(d.plugins))
	footer := widget.NewLabel(newProfileShortcutHint + "     " + refreshShortcutHint + "     Esc closes dialogs")
	content := container.NewBorder(header, footer, nil, nil, profiles)
	minimum := canvas.NewRectangle(color.NRGBA{})
	minimum.SetMinSize(fyne.NewSize(windowMinimumWidth, windowMinimumHeight))
	return container.NewStack(minimum, content)
}

// toolbar builds the dashboard's primary controls with a strong add action.
func (d *dashboard) toolbar() fyne.CanvasObject {
	add := widget.NewButtonWithIcon("Add profile", theme.ContentAddIcon(), func() { d.showForm(configmanager.Entry{}, false) })
	add.Importance = widget.HighImportance
	refresh := widget.NewButton("Refresh", d.refresh)
	refresh.Importance = widget.LowImportance
	buttons := container.NewHBox(add, refresh)
	strip := container.NewBorder(nil, nil, buttons, d.activity.view(), d.status)
	rule := canvas.NewRectangle(comicCyan)
	rule.SetMinSize(fyne.NewSize(0, toolbarRuleHeight))
	return container.NewVBox(container.NewPadded(strip), rule)
}

func (d *dashboard) refresh() {
	d.refreshData(true)
}

func (d *dashboard) refreshData(showActivity bool) {
	if !d.loading.CompareAndSwap(false, true) {
		return
	}
	var finish func()
	if showActivity {
		finish = d.activity.start(activityRefreshProfiles)
	}
	go d.load(finish)
}

func (d *dashboard) refreshPeriodically() {
	ticker := time.NewTicker(dashboardRefreshInterval)
	defer ticker.Stop()
	for range ticker.C {
		d.refreshData(false)
	}
}

func (d *dashboard) load(finish func()) {
	defer d.loading.Store(false)
	if finish != nil {
		defer finish()
	}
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
	plugins, err := loadPlugins()
	if err != nil {
		fyne.Do(func() { d.status.SetText(err.Error()) })
		return
	}
	fyne.Do(func() { d.render(entries, active, plugins) })
}

func (d *dashboard) render(entries []configmanager.Entry, active []activeTunnel, plugins []pluginStatus) {
	d.active = make(map[string]activeTunnel, len(active))
	for _, tunnel := range active {
		d.active[tunnel.Name] = tunnel
	}
	d.list.RemoveAll()
	if len(entries) == 0 {
		d.list.Add(d.emptyState())
	}
	for _, entry := range entries {
		d.list.Add(d.profileRow(entry))
	}
	d.status.SetText(fmt.Sprintf("%d profiles   /   %d active", len(entries), len(active)))
	d.plugins.SetText(desktopPluginSummary(plugins))
}

func desktopPluginSummary(plugins []pluginStatus) string {
	if len(plugins) == 0 {
		return "Plugins: none loaded"
	}
	states := make([]string, 0, len(plugins))
	for _, plugin := range plugins {
		state := "STOPPED"
		if plugin.Running {
			state = "RUNNING"
		}
		states = append(states, plugin.ID+" · "+state)
	}
	return "Plugins: " + strings.Join(states, "   /   ")
}

// emptyState offers a clear create action when no tunnel profiles exist.
func (d *dashboard) emptyState() fyne.CanvasObject {
	title := canvas.NewText("NO TUNNELS IN THIS PANEL", comicPaper)
	title.TextStyle = fyne.TextStyle{Bold: true}
	copy := widget.NewLabel("Create a profile to set up your first SSH tunnel.")
	add := widget.NewButtonWithIcon("Add your first profile", theme.ContentAddIcon(), func() { d.showForm(configmanager.Entry{}, false) })
	add.Importance = widget.HighImportance
	accent := canvas.NewRectangle(comicMagenta)
	accent.SetMinSize(fyne.NewSize(emptyStateRuleWidth, 0))
	return container.NewBorder(nil, nil, accent, nil, container.NewPadded(container.NewVBox(title, copy, add)))
}

// profileRow lays out a profile card with its status stripe and action buttons.
func (d *dashboard) profileRow(entry configmanager.Entry) fyne.CanvasObject {
	active, running := d.active[entry.Name]
	state, stripeColor := profileStatus(active, running)
	buttons := d.profileActions(entry, running)
	name := canvas.NewText(entry.Name, comicPaper)
	name.TextSize, name.TextStyle = profileNameSize, fyne.TextStyle{Bold: true}
	details := widget.NewLabel(entry.Server + " · " + entry.User + " → " + entry.RemoteHost + ":" + fmt.Sprint(entry.RemotePort))
	stripe := canvas.NewRectangle(stripeColor)
	stripe.SetMinSize(fyne.NewSize(profileStatusStripeWidth, 0))
	content := container.NewPadded(container.NewVBox(name, details, state))
	row := container.NewBorder(nil, nil, stripe, buttons, content)
	spacing := canvas.NewRectangle(color.NRGBA{})
	spacing.SetMinSize(fyne.NewSize(0, profileRowGap))
	return container.NewVBox(row, spacing)
}

// profileStatus returns the status label and stripe color for a tunnel profile.
func profileStatus(active activeTunnel, running bool) (*canvas.Text, color.Color) {
	state := canvas.NewText("○  STOPPED", comicMuted)
	state.TextStyle = fyne.TextStyle{Bold: true}
	stripeColor := color.Color(color.NRGBA{})
	if running {
		state = canvas.NewText(fmt.Sprintf("●  RUNNING   localhost:%d   /   %d connections   ↑ %s   ↓ %s", active.LocalPort, active.Connections, formatBytes(active.BytesSent), formatBytes(active.BytesReceived)), comicGreen)
		state.TextStyle = fyne.TextStyle{Bold: true}
		stripeColor = comicGreen
	}
	return state, stripeColor
}

// profileActions creates prominent start or stop controls and secondary edit actions.
func (d *dashboard) profileActions(entry configmanager.Entry, running bool) fyne.CanvasObject {
	startLabel, startIcon, startTint := "Start", theme.MediaPlayIcon(), theme.ColorNameSuccess
	if running {
		startLabel, startIcon, startTint = "Stop", theme.MediaStopIcon(), theme.ColorNameError
	}
	start := newColoredAction(startLabel, startIcon, startTint, func() { d.toggleTunnel(entry, running) })
	edit := widget.NewButton("Edit", func() { d.showForm(entry, true) })
	edit.Importance = widget.LowImportance
	remove := newColoredAction("Delete", theme.DeleteIcon(), theme.ColorNameError, func() { d.confirmDelete(entry.Name) })
	buttons := container.NewHBox(actionCell(start), actionCell(edit), actionCell(remove))
	return container.NewCenter(buttons)
}

// actionCell fixes action controls to a compact, wide target size.
func actionCell(button fyne.CanvasObject) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(comicActionButtonWidth, comicButtonHeight), button)
}

func (d *dashboard) showError(err error) {
	d.status.SetText(err.Error())
	dialog.ShowError(err, d.window)
}
