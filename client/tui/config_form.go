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
	keyPassphrase                                        string
	removeKeyPassphrase                                  bool
	initialHasKeyPassphrase                              bool
	remotePort, localPort                                string
}

// ProfileFormResult keeps secrets transient and outside the persisted profile model.
type ProfileFormResult struct {
	Entry               configmanager.Entry
	KeyPassphrase       string
	RemoveKeyPassphrase bool
}

// newConfigurationForm builds the reusable guided configuration form.
func newConfigurationForm(initial configmanager.Entry, editing bool) (*huh.Form, *configFormValues) {
	values := &configFormValues{
		name: initial.Name, description: initial.Description, server: initial.Server,
		user: initial.User, keyFile: initial.KeyFile, remoteHost: initial.RemoteHost,
		initialHasKeyPassphrase: initial.KeyPassphraseRef != "",
		remotePort:              strconv.Itoa(initial.RemotePort), localPort: strconv.Itoa(initial.LocalPort),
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
	fields = append(fields, keyPassphraseFields(v, editing)...)
	if !editing {
		fields = append([]huh.Field{requiredInput("name", "Configuration name", &v.name, true)}, fields...)
	}
	return fields
}

// keyPassphraseFields adds a masked passphrase input and optional removal control.
func keyPassphraseFields(v *configFormValues, editing bool) []huh.Field {
	passphrase := huh.NewInput().Key("key-passphrase").Title("Encrypted key passphrase (saved in system keyring)").
		EchoMode(huh.EchoModePassword).Value(&v.keyPassphrase)
	fields := []huh.Field{passphrase}
	if editing && v.initialHasKeyPassphrase {
		fields = append(fields, huh.NewConfirm().Key("remove-key-passphrase").Title("Remove saved passphrase?").
			Affirmative("Remove").Negative("Keep").Value(&v.removeKeyPassphrase))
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

// Submission combines the profile with transient keyring input for saving.
func (v *configFormValues) Submission(initial configmanager.Entry) (ProfileFormResult, error) {
	entry, err := v.Entry(initial)
	if err != nil {
		return ProfileFormResult{}, err
	}
	result := ProfileFormResult{Entry: entry, KeyPassphrase: v.keyPassphrase, RemoveKeyPassphrase: v.removeKeyPassphrase}
	v.keyPassphrase = ""
	return result, nil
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

// updateHuhForm applies an event and returns Huh's updated concrete form.
func updateHuhForm(form *huh.Form, msg tea.Msg) (*huh.Form, tea.Cmd) {
	updated, command := form.Update(msg)
	if current, ok := updated.(*huh.Form); ok {
		form = current
	}
	return form, command
}
