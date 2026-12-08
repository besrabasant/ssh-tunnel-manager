// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/client/formatters"
)

// bytesPerUnit is the factor between successive binary byte units.
const bytesPerUnit = 1024

// dashboardMetricsSummary shows the current tunnel and forwarded-stream counts.
func dashboardMetricsSummary(active map[string]Active) string {
	openConnections := 0
	for _, tunnel := range active {
		openConnections += tunnel.OpenConnections
	}
	return fmt.Sprintf("Live: %d tunnels · %d open streams", len(active), openConnections)
}

// pluginSummary formats loaded plugin identities and their current process state.
func pluginSummary(plugins []Plugin) string {
	if len(plugins) == 0 {
		return titleStyle.Render("Plugins") + "\n" + labelStyle.Render("None loaded")
	}
	rows := make([]string, 0, len(plugins))
	for _, plugin := range plugins {
		rows = append(rows, pluginStatusLine(plugin))
		rows = append(rows, pluginConnectionLines(plugin)...)
	}
	return titleStyle.Render("Plugins") + "\n" + strings.Join(rows, "\n")
}

// pluginStatusLine formats the plugin identity and process state.
func pluginStatusLine(plugin Plugin) string {
	state := errorStyle.Render("● STOPPED")
	if plugin.Running {
		state = runningTunnelStyle.Render("● RUNNING")
	}
	return pluginNameStyle.Render(plugin.ID) + "  " + state
}

// pluginConnectionLines formats plugin details or a concise status explanation.
func pluginConnectionLines(plugin Plugin) []string {
	if plugin.DetailsError != "" {
		return []string{errorStyle.Render("  Details unavailable: " + plugin.DetailsError)}
	}
	if len(plugin.Connections) == 0 {
		return []string{labelStyle.Render("  No active forwards")}
	}
	return renderPluginConnections(plugin.Connections)
}

// renderPluginConnections formats each plugin-managed connection for the TUI.
func renderPluginConnections(connections []PluginConnection) []string {
	rows := make([]string, 0, len(connections))
	for _, connection := range connections {
		rows = append(rows, pluginConnectionLine(connection))
	}
	return rows
}

// pluginConnectionLine formats one local listener and Kubernetes target.
func pluginConnectionLine(connection PluginConnection) string {
	details := formatters.PluginConnectionDetails(connection.ProfileName, connection.ContextName,
		connection.Namespace, connection.ResourceKind, connection.ResourceName,
		connection.Address, connection.LocalPort, connection.RemotePort)
	state := labelStyle
	if connection.State == "running" {
		state = runningTunnelStyle
	}
	return "  " + labelStyle.Render(details) + "  " + state.Render(strings.ToUpper(connection.State))
}

// tunnelMetricsRows formats the runtime counters for one selected tunnel.
func tunnelMetricsRows(tunnel Active) [][2]string {
	return [][2]string{
		{"Tunnel uptime", tunnelUptime(tunnel.StartedAtUnixNano)},
		{"Open streams", strconv.Itoa(tunnel.OpenConnections)},
		{"Sent", formatByteCount(tunnel.BytesSent)},
		{"Received", formatByteCount(tunnel.BytesReceived)},
	}
}

// tunnelUptime formats elapsed time from the daemon's tunnel-start timestamp.
func tunnelUptime(startedAtUnixNano int64) string {
	if startedAtUnixNano <= 0 {
		return "—"
	}
	elapsed := time.Since(time.Unix(0, startedAtUnixNano))
	if elapsed < 0 {
		elapsed = 0
	}
	return elapsed.Round(time.Second).String()
}

// formatByteCount formats forwarded bytes with binary units.
func formatByteCount(bytes uint64) string {
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB"}
	value, unit := float64(bytes), 0
	for value >= bytesPerUnit && unit < len(units)-1 {
		value /= bytesPerUnit
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", bytes, units[unit])
	}
	return fmt.Sprintf("%.1f %s", value, units[unit])
}
