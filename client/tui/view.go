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
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	labelStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	valueStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	borderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

// View renders either the embedded form or the searchable dashboard.
func (m *dashboardModel) View() tea.View {
	content := m.dashboardView()
	if m.form != nil {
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
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render("SSH Tunnel Manager"), body, m.footerView())
}

// dashboardPanes adapts the dashboard to side-by-side or stacked terminal sizes.
func (m *dashboardModel) dashboardPanes() string {
	left := borderStyle.Width(listWidth(m.width)).Height(listHeight(m.width, m.height)).Render(m.list.View())
	if m.width < 80 {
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
	body := borderStyle.Width(max(42, m.width-4)).Render(m.form.View())
	return lipgloss.JoinVertical(lipgloss.Left, titleStyle.Render(title), body,
		labelStyle.Render("↑/↓: move through fields  Tab/Enter: next  Shift+Tab: back  Esc: cancel  Ctrl+O: browse key"))
}

// detailsView renders the selected profile's SSH and forwarding settings.
func (m *dashboardModel) detailsView() string {
	entry, ok := m.selectedEntry()
	if !ok {
		return "Select a configuration to see its details."
	}
	return profileDetails(entry, m.active[entry.Name])
}

// profileDetails formats a profile without exposing private key contents.
func profileDetails(entry configmanager.Entry, activePort int) string {
	localPort := entry.LocalPort
	state := "Stopped"
	if activePort > 0 {
		localPort, state = activePort, "Running"
	}
	rows := [][2]string{{"Status", state}, {"Description", entry.Description}, {"SSH server", entry.Server},
		{"User", entry.User}, {"Key file", entry.KeyFile}, {"Forward from", "127.0.0.1:" + strconv.Itoa(localPort)},
		{"Forward to", net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))}}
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
	return fmt.Sprintf("%s\n%s", status, labelStyle.Width(max(20, m.width)).Render(help))
}

// listDescription formats the SSH forwarding endpoints for one list row.
func listDescription(entry configmanager.Entry, activePort int) string {
	localPort := entry.LocalPort
	state := "stopped"
	if activePort > 0 {
		localPort, state = activePort, "running"
	}
	local := "auto"
	if localPort > 0 {
		local = strconv.Itoa(localPort)
	}
	remote := net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))
	return fmt.Sprintf("%s  localhost:%s → %s", state, local, remote)
}

// listWidth reserves enough space for profile names and live filter results.
func listWidth(width int) int {
	if width < 80 {
		return max(20, width-4)
	}
	return max(30, width*38/100)
}

// detailWidth calculates the remaining width for profile information.
func detailWidth(width int) int {
	if width < 80 {
		return max(20, width-4)
	}
	return max(32, width-listWidth(width)-4)
}

// listHeight gives each stacked pane room on narrow terminals.
func listHeight(width, height int) int {
	if width < 80 {
		return max(4, (height-8)/2)
	}
	return max(4, height-6)
}
