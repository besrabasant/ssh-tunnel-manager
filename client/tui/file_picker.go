// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// Picker dimensions and navigation values define the file browser's fallback layout.
const (
	defaultPickerHeight   = 14
	minimumPickerHeight   = 1
	pickerHeightPadding   = 6
	selectionStepUp       = -1
	selectionStepDown     = 1
	unknownTerminalHeight = 0
	firstPickerSelection  = 0
)

// keyFilePickerModel owns directory entries, fuzzy search, and keyboard selection.
type keyFilePickerModel struct {
	directory string
	entries   []os.DirEntry
	query     string
	selected  int
	height    int
	err       error
}

// pickerDirectoryMsg returns asynchronously loaded directory entries.
type pickerDirectoryMsg struct {
	directory string
	entries   []os.DirEntry
	err       error
}

// shouldBrowseKeyFile detects the browse shortcut on the private-key field.
func shouldBrowseKeyFile(msg tea.Msg, form *huh.Form) bool {
	key, ok := msg.(tea.KeyPressMsg)
	return ok && key.String() == "ctrl+o" && form.GetFocusedField() != nil &&
		form.GetFocusedField().GetKey() == "key"
}

// newKeyFilePicker opens beside the current key file or in the home directory.
func newKeyFilePicker(keyFile string, terminalHeight int) *keyFilePickerModel {
	picker := &keyFilePickerModel{directory: initialPickerDirectory(keyFile)}
	picker.height = initialPickerHeight(terminalHeight)
	return picker
}

// initialPickerHeight reserves space for title, path, search, border, and help.
func initialPickerHeight(terminalHeight int) int {
	if terminalHeight <= unknownTerminalHeight {
		return defaultPickerHeight
	}
	return max(minimumPickerHeight, terminalHeight-pickerHeightPadding)
}

// initialPickerDirectory finds a usable starting directory for the picker.
func initialPickerDirectory(keyFile string) string {
	candidate := pickerStartCandidate(keyFile)
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		if absolute, err := filepath.Abs(candidate); err == nil {
			return absolute
		}
	}
	if current, err := os.Getwd(); err == nil {
		return current
	}
	return "."
}

// pickerStartCandidate chooses the current key directory or the home directory.
func pickerStartCandidate(keyFile string) string {
	if keyFile != "" {
		return filepath.Dir(keyFile)
	}
	home, err := os.UserHomeDir()
	if err == nil {
		return home
	}
	return ""
}

// Init loads the starting directory asynchronously.
func (p *keyFilePickerModel) Init() tea.Cmd { return readPickerDirectory(p.directory) }

// Update handles picker messages and returns a selected file path when complete.
func (p *keyFilePickerModel) Update(msg tea.Msg) (string, bool, tea.Cmd, error) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.height = initialPickerHeight(msg.Height)
	case pickerDirectoryMsg:
		p.applyDirectory(msg)
	case tea.KeyPressMsg:
		return p.updateKey(msg)
	}
	return "", false, nil, nil
}

// applyDirectory accepts only the latest requested directory result.
func (p *keyFilePickerModel) applyDirectory(msg pickerDirectoryMsg) {
	if msg.directory != p.directory {
		return
	}
	p.entries, p.err, p.selected = msg.entries, msg.err, firstPickerSelection
}

// updateKey handles search editing, directory navigation, selection, and cancel.
func (p *keyFilePickerModel) updateKey(key tea.KeyPressMsg) (string, bool, tea.Cmd, error) {
	keyName := key.String()
	if keyName == "esc" {
		return "", true, nil, nil
	}
	switch keyName {
	case "up", "down":
		p.moveSelection(keyDirection(keyName))
	case "enter", "right":
		return p.openSelection()
	default:
		return p.updateSearchOrParent(key, keyName)
	}
	return "", false, nil, nil
}

// updateSearchOrParent handles directory return and query editing keys.
func (p *keyFilePickerModel) updateSearchOrParent(key tea.KeyPressMsg, keyName string) (string, bool, tea.Cmd, error) {
	switch keyName {
	case "left":
		return p.goParent()
	case "backspace":
		return p.backspace()
	case "ctrl+u":
		p.clearSearch()
	default:
		p.appendSearch(key)
	}
	return "", false, nil, nil
}

// keyDirection converts vertical navigation into a signed selection step.
func keyDirection(key string) int {
	if key == "up" {
		return selectionStepUp
	}
	return selectionStepDown
}

// goParent navigates to the parent directory without leaving the filesystem root.
func (p *keyFilePickerModel) goParent() (string, bool, tea.Cmd, error) {
	return "", false, p.changeDirectory(filepath.Dir(p.directory)), nil
}

// clearSearch removes the query and returns selection to the first entry.
func (p *keyFilePickerModel) clearSearch() { p.query, p.selected = "", firstPickerSelection }

// moveSelection keeps the selected row within the current fuzzy result set.
func (p *keyFilePickerModel) moveSelection(delta int) {
	count := len(p.filteredEntries())
	if count == 0 {
		return
	}
	p.selected = (p.selected + delta + count) % count
}

// openSelection descends into a directory or returns the selected file path.
func (p *keyFilePickerModel) openSelection() (string, bool, tea.Cmd, error) {
	entry, ok := p.selectedEntry()
	if !ok {
		return "", false, nil, nil
	}
	path := filepath.Join(p.directory, entry.Name())
	if pickerEntryIsDir(path, entry) {
		return "", false, p.changeDirectory(path), nil
	}
	absolute, err := filepath.Abs(path)
	return absolute, true, nil, err
}

// selectedEntry returns the highlighted entry in the current search results.
func (p *keyFilePickerModel) selectedEntry() (os.DirEntry, bool) {
	entries := p.filteredEntries()
	if p.selected < firstPickerSelection || p.selected >= len(entries) {
		return nil, false
	}
	return entries[p.selected], true
}

// backspace edits the search query or navigates to the parent directory.
func (p *keyFilePickerModel) backspace() (string, bool, tea.Cmd, error) {
	if p.query == "" {
		return "", false, p.changeDirectory(filepath.Dir(p.directory)), nil
	}
	_, size := utf8.DecodeLastRuneInString(p.query)
	p.query, p.selected = p.query[:len(p.query)-size], firstPickerSelection
	return "", false, nil, nil
}

// appendSearch adds printable keystrokes and resets the active result.
func (p *keyFilePickerModel) appendSearch(key tea.KeyPressMsg) {
	if key.Key().Text == "" || strings.Contains(key.String(), "+") {
		return
	}
	p.query += key.Key().Text
	p.selected = firstPickerSelection
}

// changeDirectory resets search state and reads the requested directory.
func (p *keyFilePickerModel) changeDirectory(directory string) tea.Cmd {
	p.directory, p.query, p.selected = directory, "", firstPickerSelection
	p.entries, p.err = nil, nil
	return readPickerDirectory(directory)
}

// readPickerDirectory loads visible and hidden entries for one directory.
func readPickerDirectory(directory string) tea.Cmd {
	return func() tea.Msg {
		entries, err := os.ReadDir(directory)
		return pickerDirectoryMsg{directory: directory, entries: entries, err: err}
	}
}

// pickerEntryIsDir follows directory symlinks so they can be browsed.
func pickerEntryIsDir(path string, entry os.DirEntry) bool {
	if entry.IsDir() {
		return true
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// updateKeyFilePicker writes a selected absolute path into the focused form field.
func updateKeyFilePicker(picker *keyFilePickerModel, form *huh.Form, values *configFormValues, msg tea.Msg) (string, bool, tea.Cmd, error) {
	path, done, command, err := picker.Update(msg)
	if path != "" && err == nil {
		err = setKeyFileValue(form, values, path)
	}
	return path, done, command, err
}

// setKeyFileValue synchronizes the selected path with Huh and form storage.
func setKeyFileValue(form *huh.Form, values *configFormValues, path string) error {
	input, err := focusedKeyFileInput(form)
	if err != nil {
		return err
	}
	values.keyFile = path
	input.Value(&values.keyFile)
	return nil
}

// focusedKeyFileInput retrieves the active private-key form input.
func focusedKeyFileInput(form *huh.Form) (*huh.Input, error) {
	input, ok := form.GetFocusedField().(*huh.Input)
	if !ok {
		return nil, fmt.Errorf("private-key input is not focused")
	}
	return input, nil
}
