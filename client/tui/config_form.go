// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

// configFormValues holds values captured by the shared add and edit form.
type configFormValues struct {
	name, description, server, user, keyFile, remoteHost string
	remotePort, localPort                                string
}

// newConfigurationForm builds the reusable guided configuration form.
func newConfigurationForm(initial configmanager.Entry, editing bool) (*huh.Form, *configFormValues) {
	values := &configFormValues{
		name: initial.Name, description: initial.Description, server: initial.Server,
		user: initial.User, keyFile: initial.KeyFile, remoteHost: initial.RemoteHost,
		remotePort: strconv.Itoa(initial.RemotePort), localPort: strconv.Itoa(initial.LocalPort),
	}
	return buildConfigurationForm(values, editing), values
}

// buildConfigurationForm groups connection and forwarding fields into pages.
func buildConfigurationForm(v *configFormValues, editing bool) *huh.Form {
	fields := connectionFields(v, editing)
	fields = append(fields, forwardingFields(v)...)
	keymap := huh.NewDefaultKeyMap()
	keymap.Quit.SetKeys("esc", "ctrl+c")
	keymap.Input.Next.SetKeys("down", "tab", "enter")
	keymap.Input.Prev.SetKeys("up", "shift+tab")
	group := huh.NewGroup(fields...).Title(connectionTitle(v, editing))
	return huh.NewForm(group).WithKeyMap(keymap).WithShowErrors(true)
}

// connectionTitle labels the existing profile while keeping its name immutable.
func connectionTitle(v *configFormValues, editing bool) string {
	if editing {
		return "SSH connection · " + v.name
	}
	return "SSH connection"
}

// connectionFields creates the identity and SSH connection inputs.
func connectionFields(v *configFormValues, editing bool) []huh.Field {
	fields := []huh.Field{requiredInput("description", "Description", &v.description, false),
		requiredInput("server", "SSH server (host[:port])", &v.server, true),
		requiredInput("user", "SSH user", &v.user, true),
		requiredInput("key", "Private key file (Ctrl+O to browse)", &v.keyFile, true)}
	if !editing {
		fields = append([]huh.Field{requiredInput("name", "Configuration name", &v.name, true)}, fields...)
	}
	return fields
}

// forwardingFields creates the remote target and local port inputs.
func forwardingFields(v *configFormValues) []huh.Field {
	return []huh.Field{requiredInput("remote-host", "Remote host", &v.remoteHost, true),
		portInput("remote-port", "Remote port", &v.remotePort, domain.MinimumRemotePort),
		portInput("local-port", "Local port (0 = automatic)", &v.localPort, domain.AutomaticLocalPort)}
}

// requiredInput creates a text field with optional non-empty validation.
func requiredInput(key, title string, value *string, required bool) *huh.Input {
	input := huh.NewInput().Key(key).Title(title).Value(value)
	if required {
		input.Validate(validateRequired)
	}
	return input
}

// portInput creates a port field with its valid lower bound.
func portInput(key, title string, value *string, minimum int) *huh.Input {
	return huh.NewInput().Key(key).Title(title).Value(value).
		Validate(func(text string) error { return validatePort(text, minimum) })
}

// validateRequired rejects whitespace-only values.
func validateRequired(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("this field is required")
	}
	return nil
}

// validatePort checks a numeric TCP port against the requested range.
func validatePort(text string, minimum int) error {
	port, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || port < minimum || port > domain.MaximumPort {
		return fmt.Errorf("enter a port from %d to %d", minimum, domain.MaximumPort)
	}
	return nil
}

// Entry converts the form values into a validated configuration entry.
func (v *configFormValues) Entry(initial configmanager.Entry) (configmanager.Entry, error) {
	remotePort, err := strconv.Atoi(strings.TrimSpace(v.remotePort))
	if err != nil {
		return configmanager.Entry{}, fmt.Errorf("invalid remote port: %w", err)
	}
	return v.entryWithPorts(initial, remotePort)
}

// entryWithPorts parses the optional local port and applies every form value.
func (v *configFormValues) entryWithPorts(initial configmanager.Entry, remotePort int) (configmanager.Entry, error) {
	localPort, err := strconv.Atoi(strings.TrimSpace(v.localPort))
	if err != nil {
		return configmanager.Entry{}, fmt.Errorf("invalid local port: %w", err)
	}
	entry := initial
	entry.Name, entry.Description, entry.Server = strings.TrimSpace(v.name), strings.TrimSpace(v.description), strings.TrimSpace(v.server)
	entry.User, entry.KeyFile, entry.RemoteHost = strings.TrimSpace(v.user), strings.TrimSpace(v.keyFile), strings.TrimSpace(v.remoteHost)
	entry.RemotePort, entry.LocalPort = remotePort, localPort
	return entry, entry.Validate()
}

// PromptConfig runs the shared Bubble Tea form for a standalone CLI command.
func PromptConfig(initial configmanager.Entry, editing bool) (configmanager.Entry, error) {
	form, values := newConfigurationForm(initial, editing)
	final, err := tea.NewProgram(&configPromptModel{form: form, values: values, initial: initial}).Run()
	if err != nil {
		return configmanager.Entry{}, fmt.Errorf("run configuration form: %w", err)
	}
	return promptResult(final)
}

// promptResult retrieves the submitted configuration from the final model.
func promptResult(final tea.Model) (configmanager.Entry, error) {
	model, ok := final.(*configPromptModel)
	if !ok {
		return configmanager.Entry{}, errors.New("configuration form closed unexpectedly")
	}
	return model.entry, model.err
}

// configPromptModel adapts Huh's form model to the Bubble Tea CLI program.
type configPromptModel struct {
	form       *huh.Form
	picker     *keyFilePickerModel
	pickerOpen bool
	height     int
	values     *configFormValues
	initial    configmanager.Entry
	entry      configmanager.Entry
	err        error
}

// Init starts the Huh form event loop.
func (m *configPromptModel) Init() tea.Cmd { return m.form.Init() }

// Update forwards events to Huh and exits after submission or cancellation.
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

// updatePromptSize remembers terminal height while Huh owns input.
func (m *configPromptModel) updatePromptSize(msg tea.Msg) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = size.Height
	}
}

// updatePromptPicker advances the file browser and retains its selected path.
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

// openPromptPicker opens the private-key browser for the standalone form.
func (m *configPromptModel) openPromptPicker() (tea.Model, tea.Cmd) {
	m.picker, m.pickerOpen = newKeyFilePicker(m.values.keyFile, m.height), true
	return m, m.picker.Init()
}

// finishPrompt stores the result and exits when the form reaches a terminal state.
func (m *configPromptModel) finishPrompt(command tea.Cmd) (tea.Model, tea.Cmd) {
	if m.form.State == huh.StateCompleted {
		m.entry, m.err = m.values.Entry(m.initial)
		return m, tea.Batch(command, tea.Quit)
	}
	if m.form.State == huh.StateAborted {
		m.err = huh.ErrUserAborted
		return m, tea.Batch(command, tea.Quit)
	}
	return m, command
}

// View renders the active form in the alternate screen.
func (m *configPromptModel) View() tea.View {
	content := m.form.View()
	if m.pickerOpen {
		content = keyFilePickerView(m.picker)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

// updateHuhForm applies an event and returns Huh's updated concrete form.
func updateHuhForm(form *huh.Form, msg tea.Msg) (*huh.Form, tea.Cmd) {
	updated, command := form.Update(msg)
	if current, ok := updated.(*huh.Form); ok {
		form = current
	}
	return form, command
}
