// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"net"
	"strings"
)

// activePluginForwardDetails formats running plugin forwards for an active profile.
func (m *dashboardModel) activePluginForwardDetails(profile string) string {
	if m.active[profile].LocalPort <= 0 {
		return ""
	}
	var rows []string
	for _, plugin := range m.plugins {
		rows = append(rows, activePluginForwardLines(plugin, profile)...)
	}
	if len(rows) == 0 {
		return ""
	}
	return pluginNameStyle.Render("PLUGIN PORT FORWARDS") + "\n" + strings.Join(rows, "\n")
}

// activePluginForwardLines selects only running forwards attached to a profile.
func activePluginForwardLines(plugin Plugin, profile string) []string {
	var rows []string
	for _, connection := range plugin.Connections {
		if connection.ProfileName == profile && connection.State == "running" {
			rows = append(rows, pluginForwardLine(plugin.ID, connection))
		}
	}
	return rows
}

// pluginForwardLine colors the plugin, local listener, Kubernetes resource, and target port.
func pluginForwardLine(pluginID string, connection PluginConnection) string {
	local := net.JoinHostPort(strings.Trim(connection.Address, "[]"), connection.LocalPort)
	resource := connection.ResourceKind + "/" + connection.ResourceName
	return pluginNameStyle.Render(pluginID) + " " + labelStyle.Render(connection.ContextName+"/"+connection.Namespace+" ") +
		valueStyle.Render(local) + labelStyle.Render(" → ") + pluginNameStyle.Render(resource) + ":" +
		titleStyle.Render(connection.RemotePort) + " " + runningTunnelStyle.Render("RUNNING")
}
