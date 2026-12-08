// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

const (
	tuiTitleColor       = "81"
	tuiPluginColor      = "213" // Bright magenta distinguishes plugin names.
	tuiLabelColor       = "245"
	tuiValueColor       = "252"
	tuiBorderColor      = "240"
	tuiStatusColor      = "42"
	tuiErrorColor       = "203"
	narrowLayoutWidth   = 80
	formMinimumWidth    = 42
	panelMinimumWidth   = 20
	listMinimumWidth    = 30
	detailsMinimumWidth = 32
	listWidthPercent    = 38
	listMinimumHeight   = 4
	panelWidthPadding   = 4
	stackedHeightOffset = 9
	wideHeightOffset    = 7
	percentBase         = 100
)

var (
	titleStyle         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(tuiTitleColor))
	pluginNameStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(tuiPluginColor))
	labelStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(tuiLabelColor))
	valueStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(tuiValueColor))
	runningTunnelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(tuiStatusColor))
	borderStyle        = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(tuiBorderColor))
	statusStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color(tuiStatusColor))
	errorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color(tuiErrorColor))
)

// View renders either the embedded form or the searchable dashboard.
func (m *dashboardModel) View() tea.View {
	content := m.dashboardView()
	if m.pendingTrust != nil {
		content = hostTrustPromptView(m.pendingTrust.challenge)
	} else if m.form != nil {
		content = m.formView()
		if m.pickerOpen {
			content = keyFilePickerView(m.picker)
		}
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

// dashboardView composes the configuration list, details, status, and key help.
func (m *dashboardModel) dashboardView() string {
	body := m.dashboardPanes()
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("SSH Tunnel Manager"),
		statusStyle.Render(dashboardMetricsSummary(m.active)), pluginSummary(m.plugins), " ", body, m.footerView())
}

// dashboardPanes adapts the dashboard to side-by-side or stacked terminal sizes.
func (m *dashboardModel) dashboardPanes() string {
	left := borderStyle.Width(listWidth(m.width)).Height(listHeight(m.width, m.height)).Render(m.list.View())
	if m.width < narrowLayoutWidth {
		right := borderStyle.Width(detailWidth(m.width)).Height(listHeight(m.width, m.height)).Render(m.detailsView())
		return lipgloss.JoinVertical(lipgloss.Left, left, right)
	}
	right := borderStyle.Width(detailWidth(m.width)).Height(listHeight(m.width, m.height)).Render(m.detailsView())
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// formView frames Huh's guided form with concise keyboard instructions.
func (m *dashboardModel) formView() string {
	title := "Add configuration"
	if m.formEditing {
		title = "Edit configuration: " + m.formInitial.Name
	}
	body := borderStyle.Width(max(formMinimumWidth, m.width-panelWidthPadding)).Render(m.form.View())
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render(title), body,
		labelStyle.Render("↑/↓: move through fields  Tab/Enter: next  Shift+Tab: back  Esc: cancel  Ctrl+O: browse key"))
}

// detailsView renders the selected profile's SSH and forwarding settings.
func (m *dashboardModel) detailsView() string {
	entry, ok := m.selectedEntry()
	if !ok {
		return "Select a configuration to see its details."
	}
	details := profileDetails(entry, m.active[entry.Name])
	if pluginDetails := m.activePluginForwardDetails(entry.Name); pluginDetails != "" {
		details += "\n\n" + pluginDetails
	}
	return details
}

// profileDetails formats a profile without exposing private key contents.
func profileDetails(entry configmanager.Entry, tunnel Active) string {
	localPort := entry.LocalPort
	state := "Stopped"
	if tunnel.LocalPort > domain.AutomaticLocalPort {
		localPort, state = tunnel.LocalPort, "Running"
	}
	rows := [][2]string{{"Status", state}, {"Description", entry.Description}, {"SSH server", entry.Server},
		{"User", entry.User}, {"Key file", entry.KeyFile}, {"Forward from", net.JoinHostPort(config.DefaultLocalHost, strconv.Itoa(localPort))},
		{"Forward to", net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))}}
	if entry.KeyPassphraseRef != "" {
		rows = append(rows, [2]string{"Key passphrase", "Stored in system keyring"})
	}
	if tunnel.LocalPort > domain.AutomaticLocalPort {
		rows = append(rows, tunnelMetricsRows(tunnel)...)
	}
	return renderRows(rows)
}

// renderRows aligns labels and values within the profile detail panel.
func renderRows(rows [][2]string) string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, labelStyle.Render(row[0])+"\n"+valueStyle.Render(row[1]))
	}
	return strings.Join(lines, "\n\n")
}

// footerView displays the current operation, confirmation, and shortcut help.
func (m *dashboardModel) footerView() string {
	status := statusStyle.Render(m.status)
	if m.statusErr {
		status = errorStyle.Render(m.status)
	}
	if m.confirmDelete != "" {
		status = errorStyle.Render("Delete '" + m.confirmDelete + "'? y confirms, any other key cancels")
	}
	help := "↑/↓ navigate  / search  a add  e edit  d delete  Enter start/stop  r refresh  q quit"
	return fmt.Sprintf("%s\n%s", status, labelStyle.Width(max(panelMinimumWidth, m.width)).Render(help))
}

// listDescription formats the SSH forwarding endpoints for one list row.
func listDescription(entry configmanager.Entry, activePort int) string {
	localPort := entry.LocalPort
	state := "stopped"
	if activePort > domain.AutomaticLocalPort {
		localPort, state = activePort, "running"
	}
	local := "auto"
	if localPort > domain.AutomaticLocalPort {
		local = strconv.Itoa(localPort)
	}
	remote := net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))
	return fmt.Sprintf("%s  %s:%s → %s", state, config.DefaultLocalHost, local, remote)
}

// listWidth reserves enough space for profile names and live filter results.
func listWidth(width int) int {
	if width < narrowLayoutWidth {
		return max(panelMinimumWidth, width-panelWidthPadding)
	}
	return max(listMinimumWidth, width*listWidthPercent/percentBase)
}

// detailWidth calculates the remaining width for profile information.
func detailWidth(width int) int {
	if width < narrowLayoutWidth {
		return max(panelMinimumWidth, width-panelWidthPadding)
	}
	return max(detailsMinimumWidth, width-listWidth(width)-panelWidthPadding)
}

// listHeight gives each stacked pane room on narrow terminals.
func listHeight(width, height int) int {
	if width < narrowLayoutWidth {
		return max(listMinimumHeight, (height-stackedHeightOffset)/2)
	}
	return max(listMinimumHeight, height-wideHeightOffset)
}
