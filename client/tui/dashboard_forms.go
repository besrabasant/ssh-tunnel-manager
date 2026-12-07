// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

// openForm shows Huh's guided form as a child model in the dashboard.
func (m *dashboardModel) openForm(initial configmanager.Entry, editing bool) (tea.Model, tea.Cmd) {
	m.form, m.formValues = newConfigurationForm(initial, editing)
	m.formInitial, m.formEditing, m.statusErr = initial, editing, false
	return m, m.form.Init()
}

// updateForm advances the embedded form and starts its asynchronous save.
func (m *dashboardModel) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	m.updateFormSize(msg)
	if m.pickerOpen {
		return m.updatePicker(msg)
	}
	if shouldBrowseKeyFile(msg, m.form) {
		return m.openKeyFilePicker()
	}
	var command tea.Cmd
	m.form, command = updateHuhForm(m.form, msg)
	return m.finishForm(command)
}

// updateFormSize retains dimensions while Huh owns form input.
func (m *dashboardModel) updateFormSize(msg tea.Msg) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = size.Width, size.Height
	}
}

// updatePicker advances the picker and reports a selected absolute path.
func (m *dashboardModel) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	selected, done, command, err := updateKeyFilePicker(m.picker, m.form, m.formValues, msg)
	if done {
		m.pickerOpen = false
	}
	if err != nil {
		m.status, m.statusErr = err.Error(), true
	}
	if selected != "" {
		m.status, m.statusErr = "Selected private key: "+selected, false
	}
	return m, command
}

// openKeyFilePicker opens a browser sized to the current terminal.
func (m *dashboardModel) openKeyFilePicker() (tea.Model, tea.Cmd) {
	m.picker, m.pickerOpen = newKeyFilePicker(m.formValues.keyFile, m.height), true
	return m, m.picker.Init()
}

// finishForm handles form completion, cancellation, and validation errors.
func (m *dashboardModel) finishForm(command tea.Cmd) (tea.Model, tea.Cmd) {
	if m.form.State == huh.StateAborted {
		return m.cancelForm(command)
	}
	if m.form.State != huh.StateCompleted {
		return m, command
	}
	submission, err := m.formValues.Submission(m.formInitial)
	if err != nil {
		return m.failForm(command, err)
	}
	m.form, m.busy, m.statusErr = nil, true, false
	m.status = "Saving configuration…"
	return m, tea.Batch(command, saveConfigCmd(submission, m.formEditing))
}

// cancelForm closes the form without changing its saved profile.
func (m *dashboardModel) cancelForm(command tea.Cmd) (tea.Model, tea.Cmd) {
	m.form, m.status = nil, "Form cancelled"
	return m, command
}

// failForm closes an invalid form and reports its validation error.
func (m *dashboardModel) failForm(command tea.Cmd, err error) (tea.Model, tea.Cmd) {
	m.form, m.status, m.statusErr = nil, err.Error(), true
	return m, command
}

// editSelected opens the guided form for the currently selected profile.
func (m *dashboardModel) editSelected() (tea.Model, tea.Cmd) {
	entry, ok := m.selectedEntry()
	if !ok {
		m.status = "Select a configuration to edit"
		return m, nil
	}
	return m.openForm(entry, true)
}
