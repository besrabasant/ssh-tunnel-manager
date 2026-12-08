// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

// dashboardModel owns configuration, tunnel, form, and view state.
type dashboardModel struct {
	configs       []configmanager.Entry
	active        map[string]Active
	plugins       []Plugin
	list          list.Model
	form          *huh.Form
	picker        *keyFilePickerModel
	pickerOpen    bool
	formValues    *configFormValues
	formInitial   configmanager.Entry
	formEditing   bool
	confirmDelete string
	pendingTrust  *hostTrustRequest
	status        string
	statusErr     bool
	busy          bool
	width, height int
}

// configListItem connects a saved configuration to the Bubbles list.
type configListItem struct {
	entry      configmanager.Entry
	activePort int
}

// Title supplies the configuration name shown in the list.
func (i configListItem) Title() string {
	if i.activePort > domain.AutomaticLocalPort {
		return runningTunnelStyle.Render("● " + i.entry.Name)
	}
	return "○ " + i.entry.Name
}

// Description supplies concise endpoint and running-state information.
func (i configListItem) Description() string {
	return listDescription(i.entry, i.activePort)
}

// FilterValue indexes every useful configuration field for live search.
func (i configListItem) FilterValue() string {
	return strings.Join([]string{i.entry.Name, i.entry.Description, i.entry.Server,
		i.entry.User, i.entry.RemoteHost}, " ")
}

// Init loads saved profiles and schedules periodic daemon refreshes.
func (m *dashboardModel) Init() tea.Cmd {
	return tea.Batch(loadDataCmd(), refreshTickCmd())
}

// Update routes form, window, RPC, timer, and keyboard messages.
func (m *dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.form != nil {
		return m.updateForm(msg)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.resize(msg)
	case dataLoadedMsg:
		return m.applyLoadedData(msg)
	case actionFinishedMsg:
		return m.applyAction(msg)
	case refreshTickMsg:
		return m.refresh()
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	return m.updateList(msg)
}

// resize updates the list dimensions while retaining the current selection.
func (m *dashboardModel) resize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width, m.height = msg.Width, msg.Height
	m.list.SetSize(listWidth(m.width), listHeight(m.width, m.height))
	return m, nil
}

// updateList forwards unhandled input and component messages to Bubbles.
func (m *dashboardModel) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, command := m.list.Update(msg)
	m.list = updated
	return m, command
}

// updateKey handles dashboard shortcuts while preserving list filtering input.
func (m *dashboardModel) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if m.pendingTrust != nil {
		return m.updateHostTrust(msg)
	}
	if m.busy && msg.String() != "q" {
		return m, nil
	}
	if m.list.SettingFilter() {
		return m.updateList(msg)
	}
	if m.confirmDelete != "" {
		return m.updateDeletePrompt(msg)
	}
	return m.handleDashboardKey(msg.String(), msg)
}

// handleDashboardKey dispatches actions that operate on the selected profile.
func (m *dashboardModel) handleDashboardKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit
	case "r":
		return m.refreshNow()
	case "a":
		return m.openForm(configmanager.Entry{}, false)
	case "e":
		return m.editSelected()
	case "d":
		return m.confirmSelectedDelete()
	case "enter":
		return m.toggleSelectedTunnel()
	}
	return m.updateList(msg)
}

// applyLoadedData replaces the list with the latest daemon state.
func (m *dashboardModel) applyLoadedData(msg dataLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.status = msg.err.Error()
		m.statusErr = true
		return m, nil
	}
	if m.statusErr || m.status == "Loading configurations…" || m.status == "Refreshing configurations…" {
		m.status = "Ready"
	}
	m.statusErr = false
	m.configs, m.active, m.plugins = msg.configs, msg.active, msg.plugins
	return m, m.list.SetItems(m.listItems())
}

// applyAction reports an RPC result and refreshes after successful mutations.
func (m *dashboardModel) applyAction(msg actionFinishedMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	if msg.hostTrust != nil {
		m.pendingTrust = msg.hostTrust
		m.status, m.statusErr = "Verify the SSH host fingerprint before approving it", false
		return m, nil
	}
	if msg.err != nil {
		m.status = msg.err.Error()
		m.statusErr = true
		return m, nil
	}
	m.statusErr = false
	m.status = msg.message
	return m, loadDataCmd()
}

// refresh reloads daemon state and schedules the next periodic refresh.
func (m *dashboardModel) refresh() (tea.Model, tea.Cmd) {
	return m, tea.Batch(loadDataCmd(), refreshTickCmd())
}

// refreshNow gives explicit refresh requests visible feedback.
func (m *dashboardModel) refreshNow() (tea.Model, tea.Cmd) {
	m.status, m.statusErr = "Refreshing configurations…", false
	return m, loadDataCmd()
}

// listItems maps saved profiles and live tunnel ports to list rows.
func (m *dashboardModel) listItems() []list.Item {
	items := make([]list.Item, 0, len(m.configs))
	for _, entry := range m.configs {
		items = append(items, configListItem{entry: entry, activePort: m.active[entry.Name].LocalPort})
	}
	return items
}

// selectedEntry returns the profile represented by the current list row.
func (m *dashboardModel) selectedEntry() (configmanager.Entry, bool) {
	item, ok := m.list.SelectedItem().(configListItem)
	return item.entry, ok
}

// confirmSelectedDelete asks for explicit confirmation before removing a profile.
func (m *dashboardModel) confirmSelectedDelete() (tea.Model, tea.Cmd) {
	entry, ok := m.selectedEntry()
	if !ok {
		m.status = "Select a configuration to delete"
		return m, nil
	}
	m.confirmDelete = entry.Name
	return m, nil
}

// updateDeletePrompt handles confirmation and cancellation for profile deletion.
func (m *dashboardModel) updateDeletePrompt(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	name := m.confirmDelete
	m.confirmDelete = ""
	if msg.String() == "y" {
		m.busy = true
		m.status = "Deleting configuration…"
		return m, deleteConfigCmd(name)
	}
	m.status = "Delete cancelled"
	m.statusErr = false
	return m, nil
}

// toggleSelectedTunnel starts or stops the selected profile asynchronously.
func (m *dashboardModel) toggleSelectedTunnel() (tea.Model, tea.Cmd) {
	entry, ok := m.selectedEntry()
	if !ok {
		m.status = "Select a configuration first"
		return m, nil
	}
	m.busy = true
	m.status = "Starting tunnel…"
	m.statusErr = false
	if m.active[entry.Name].LocalPort > domain.AutomaticLocalPort {
		m.status = "Stopping tunnel…"
	}
	return m, tunnelCmd(entry.Name, entry.LocalPort, m.active[entry.Name].LocalPort > domain.AutomaticLocalPort)
}

// newDashboardModel creates the dashboard with the initial loading state.
func newDashboardModel() *dashboardModel {
	delegate := list.NewDefaultDelegate()
	view := list.New([]list.Item{}, delegate, 0, 0)
	view.Title = "Configurations"
	view.SetShowStatusBar(false)
	return &dashboardModel{list: view, active: map[string]Active{}, status: "Loading configurations…"}
}

// max returns the larger value for safe terminal layout dimensions.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
