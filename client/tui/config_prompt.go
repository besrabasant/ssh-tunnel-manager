// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"errors"
	"fmt"

	"charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

// PromptConfig runs the shared Bubble Tea form for a standalone CLI command.
func PromptConfig(initial configmanager.Entry, editing bool) (ProfileFormResult, error) {
	form, values := newConfigurationForm(initial, editing)
	final, err := tea.NewProgram(&configPromptModel{form: form, values: values, initial: initial}).Run()
	if err != nil {
		return ProfileFormResult{}, fmt.Errorf("run configuration form: %w", err)
	}
	return promptResult(final)
}

// promptResult extracts the submitted profile from Bubble Tea's final model.
func promptResult(final tea.Model) (ProfileFormResult, error) {
	model, ok := final.(*configPromptModel)
	if !ok {
		return ProfileFormResult{}, errors.New("configuration form closed unexpectedly")
	}
	return model.result, model.err
}

// configPromptModel adapts the shared form to the standalone CLI program.
type configPromptModel struct {
	form       *huh.Form
	picker     *keyFilePickerModel
	pickerOpen bool
	height     int
	values     *configFormValues
	initial    configmanager.Entry
	result     ProfileFormResult
	err        error
}

// Init starts the standalone configuration form.
func (m *configPromptModel) Init() tea.Cmd { return m.form.Init() }

// Update routes form and file-picker events until submission or cancellation.
func (m *configPromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m.updatePromptSize(msg)
	if m.pickerOpen {
		return m.updatePromptPicker(msg)
	}
	if shouldBrowseKeyFile(msg, m.form) {
		return m.openPromptPicker()
	}
	var command tea.Cmd
	m.form, command = updateHuhForm(m.form, msg)
	return m.finishPrompt(command)
}

// updatePromptSize stores the terminal height used by the key-file picker.
func (m *configPromptModel) updatePromptSize(msg tea.Msg) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = size.Height
	}
}

// updatePromptPicker handles key-file browsing and retains picker errors.
func (m *configPromptModel) updatePromptPicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, done, command, err := updateKeyFilePicker(m.picker, m.form, m.values, msg)
	if done {
		m.pickerOpen = false
	}
	if err != nil {
		m.err = err
	}
	return m, command
}

// openPromptPicker opens the key-file browser for the standalone form.
func (m *configPromptModel) openPromptPicker() (tea.Model, tea.Cmd) {
	m.picker, m.pickerOpen = newKeyFilePicker(m.values.keyFile, m.height), true
	return m, m.picker.Init()
}

// finishPrompt stores the form result and exits on completion or cancellation.
func (m *configPromptModel) finishPrompt(command tea.Cmd) (tea.Model, tea.Cmd) {
	if m.form.State == huh.StateCompleted {
		m.result, m.err = m.values.Submission(m.initial)
		return m, tea.Batch(command, tea.Quit)
	}
	if m.form.State == huh.StateAborted {
		m.err = huh.ErrUserAborted
		return m, tea.Batch(command, tea.Quit)
	}
	return m, command
}

// View renders the standalone form or its key-file picker.
func (m *configPromptModel) View() tea.View {
	content := m.form.View()
	if m.pickerOpen {
		content = keyFilePickerView(m.picker)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}
