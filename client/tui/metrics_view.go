// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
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
		return labelStyle.Render("Plugins: none loaded")
	}
	states := make([]string, 0, len(plugins))
	for _, plugin := range plugins {
		state := "stopped"
		if plugin.Running {
			state = "running"
		}
		states = append(states, plugin.ID+" ("+state+")")
	}
	return labelStyle.Render("Plugins: " + strings.Join(states, ", "))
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
