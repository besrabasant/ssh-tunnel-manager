// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"image/color"
	"net"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/besrabasant/ssh-tunnel-manager/client/formatters"
)

// pluginListGap adds visible separation before the tunnel rows.
const pluginListGap = 12

// newPluginStatusContainer creates the colored plugin section in the dashboard header.
func newPluginStatusContainer() *fyne.Container {
	section := container.NewVBox()
	renderPluginStatus(section, nil)
	return section
}

// renderPluginStatus refreshes plugin names and process states with status colors.
func renderPluginStatus(section *fyne.Container, plugins []pluginStatus) {
	section.RemoveAll()
	section.Add(pluginStatusHeading())
	rule := canvas.NewRectangle(comicCyan)
	rule.SetMinSize(fyne.NewSize(0, toolbarRuleHeight))
	section.Add(rule)
	if len(plugins) == 0 {
		section.Add(canvas.NewText("No plugins loaded", comicMuted))
	}
	for _, plugin := range plugins {
		section.Add(pluginStatusRow(plugin))
	}
	section.Refresh()
}

// pluginStatusHeading creates the cyan label separating plugin status from the toolbar.
func pluginStatusHeading() *canvas.Text {
	heading := canvas.NewText("PLUGINS", comicCyan)
	heading.TextStyle = fyne.TextStyle{Bold: true}
	return heading
}

// pluginStatusRow highlights the plugin name and colors its process state.
func pluginStatusRow(plugin pluginStatus) fyne.CanvasObject {
	name := canvas.NewText(plugin.ID, comicMagenta)
	name.TextStyle = fyne.TextStyle{Bold: true}
	state, statusColor := "● STOPPED", comicError
	if plugin.Running {
		state, statusColor = "● RUNNING", comicGreen
	}
	label := canvas.NewText(state, statusColor)
	label.TextStyle = fyne.TextStyle{Bold: true}
	rows := []fyne.CanvasObject{container.NewHBox(name, label)}
	rows = append(rows, pluginConnectionRows(plugin)...)
	return container.NewVBox(rows...)
}

// pluginConnectionRows creates connection details or an explanatory status row.
func pluginConnectionRows(plugin pluginStatus) []fyne.CanvasObject {
	if plugin.DetailsError != "" {
		return []fyne.CanvasObject{canvas.NewText("Details unavailable: "+plugin.DetailsError, comicError)}
	}
	if len(plugin.Connections) == 0 {
		return []fyne.CanvasObject{canvas.NewText("No active forwards", comicMuted)}
	}
	rows := make([]fyne.CanvasObject, 0, len(plugin.Connections))
	for _, connection := range plugin.Connections {
		rows = append(rows, pluginConnectionRow(connection))
	}
	return rows
}

// pluginConnectionRow displays the local listener, Kubernetes target, and state.
func pluginConnectionRow(connection pluginConnection) fyne.CanvasObject {
	details := formatters.PluginConnectionDetails(connection.ProfileName, connection.ContextName,
		connection.Namespace, connection.ResourceKind, connection.ResourceName,
		connection.Address, connection.LocalPort, connection.RemotePort)
	state, statusColor := strings.ToUpper(connection.State), comicMuted
	if connection.State == "running" {
		statusColor = comicGreen
	}
	return container.NewHBox(canvas.NewText(details, comicMuted), canvas.NewText(state, statusColor))
}

// activePluginConnectionRows returns running plugin forwards for an active SSH profile.
func activePluginConnectionRows(profile string, plugins []pluginStatus, tunnelRunning bool) []fyne.CanvasObject {
	if !tunnelRunning {
		return nil
	}
	var rows []fyne.CanvasObject
	for _, plugin := range plugins {
		rows = append(rows, activePluginRows(plugin, profile)...)
	}
	return rows
}

// activePluginRows selects running connections owned by one profile.
func activePluginRows(plugin pluginStatus, profile string) []fyne.CanvasObject {
	var rows []fyne.CanvasObject
	for _, connection := range plugin.Connections {
		if connection.ProfileName == profile && connection.State == "running" {
			rows = append(rows, tunnelPluginConnectionRow(plugin.ID, connection))
		}
	}
	return rows
}

// tunnelPluginConnectionRow renders the plugin forward with endpoint and state colors.
func tunnelPluginConnectionRow(pluginID string, connection pluginConnection) fyne.CanvasObject {
	details := container.NewHBox(canvas.NewText(pluginID, comicMagenta),
		canvas.NewText(" "+connection.ContextName+"/"+connection.Namespace, comicMuted))
	local := net.JoinHostPort(strings.Trim(connection.Address, "[]"), connection.LocalPort)
	resource := connection.ResourceKind + "/" + connection.ResourceName
	endpoints := container.NewHBox(canvas.NewText(local, comicCyan), canvas.NewText(" → ", comicMuted),
		canvas.NewText(resource, comicMagenta), canvas.NewText(":"+connection.RemotePort, comicPaper),
		canvas.NewText("  RUNNING", comicGreen))
	return container.NewVBox(details, endpoints)
}

// pluginListSpacer creates the gap between plugin status and tunnel profiles.
func pluginListSpacer() *canvas.Rectangle {
	spacer := canvas.NewRectangle(color.NRGBA{})
	spacer.SetMinSize(fyne.NewSize(0, pluginListGap))
	return spacer
}
