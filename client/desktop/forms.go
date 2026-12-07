// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"fmt"
	"path/filepath"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

type profileForm struct {
	name, description, server, user, keyFile, remoteHost *widget.Entry
	keyPassphrase                                        *widget.Entry
	remotePort, localPort                                *widget.Entry
	removePassphrase                                     *widget.Check
	keyPassphraseRef                                     string
}

func newProfileForm(entry configmanager.Entry) *profileForm {
	form := &profileForm{name: widget.NewEntry(), description: widget.NewEntry(), server: widget.NewEntry(), user: widget.NewEntry(), keyFile: widget.NewEntry(), keyPassphrase: widget.NewPasswordEntry(), remoteHost: widget.NewEntry(), remotePort: widget.NewEntry(), localPort: widget.NewEntry(), removePassphrase: widget.NewCheck("Remove saved keyring passphrase", nil)}
	form.setValues(entry)
	return form
}

func (f *profileForm) setValues(entry configmanager.Entry) {
	f.name.SetText(entry.Name)
	f.description.SetText(entry.Description)
	f.server.SetText(entry.Server)
	f.user.SetText(entry.User)
	f.keyFile.SetText(entry.KeyFile)
	f.keyPassphraseRef = entry.KeyPassphraseRef
	f.keyPassphrase.SetPlaceHolder(passphrasePlaceholder(entry.KeyPassphraseRef))
	f.remoteHost.SetText(entry.RemoteHost)
	f.remotePort.SetText(strconv.Itoa(entry.RemotePort))
	f.localPort.SetText(strconv.Itoa(entry.LocalPort))
}

// passphrasePlaceholder explains whether the keyring already has a passphrase.
func passphrasePlaceholder(ref string) string {
	if ref != "" {
		return "Leave blank to keep the current passphrase"
	}
	return "Optional; only needed for encrypted keys"
}

func (d *dashboard) showForm(entry configmanager.Entry, editing bool) {
	form := newProfileForm(entry)
	if editing {
		form.name.Disable()
	}
	items := form.items(d)
	formDialog := dialog.NewForm("Tunnel profile", "Save", "Cancel", items, func(save bool) {
		if save {
			d.saveForm(form, editing)
		}
	}, d.window)
	formDialog.Resize(d.window.Canvas().Size())
	formDialog.Show()
}

func (f *profileForm) items(d *dashboard) []*widget.FormItem {
	items := []*widget.FormItem{{Text: "Name", Widget: f.name}, {Text: "Description", Widget: f.description}, {Text: "SSH server", Widget: f.server}, {Text: "User", Widget: f.user}, {Text: "Private key", Widget: f.keyPicker(d)}, {Text: "Encrypted key passphrase", Widget: f.keyPassphrase}}
	if f.keyPassphraseRef != "" {
		items = append(items, &widget.FormItem{Text: "Keyring", Widget: f.removePassphrase})
	}
	return append(items, &widget.FormItem{Text: "Remote host", Widget: f.remoteHost}, &widget.FormItem{Text: "Remote port", Widget: f.remotePort}, &widget.FormItem{Text: "Local port", Widget: f.localPort})
}

func (f *profileForm) keyPicker(d *dashboard) *fyne.Container {
	browse := widget.NewButton("Browse…", func() { d.pickKeyFile(f.keyFile) })
	browse.Importance = widget.HighImportance
	button := container.NewGridWrap(fyne.NewSize(comicBrowseButtonWidth, comicButtonHeight), browse)
	return container.NewBorder(nil, nil, nil, button, f.keyFile)
}

func (d *dashboard) pickKeyFile(field *widget.Entry) {
	picker := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			d.showError(err)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()
		path, pathErr := filepath.Abs(reader.URI().Path())
		if pathErr != nil {
			d.showError(pathErr)
			return
		}
		field.SetText(path)
	}, d.window)
	picker.Show()
}

func (d *dashboard) saveForm(form *profileForm, editing bool) {
	entry, passphrase, removePassphrase, err := form.submission()
	if err != nil {
		d.showError(err)
		return
	}
	go d.persistForm(entry, passphrase, removePassphrase, editing, d.activity.start(activitySaveProfile))
}

func (f *profileForm) submission() (configmanager.Entry, string, bool, error) {
	remotePort, err := strconv.Atoi(f.remotePort.Text)
	if err != nil {
		return configmanager.Entry{}, "", false, fmt.Errorf("invalid remote port: %w", err)
	}
	localPort, err := strconv.Atoi(f.localPort.Text)
	if err != nil {
		return configmanager.Entry{}, "", false, fmt.Errorf("invalid local port: %w", err)
	}
	entry := configmanager.Entry{Name: f.name.Text, Description: f.description.Text, Server: f.server.Text, User: f.user.Text, KeyFile: f.keyFile.Text, KeyPassphraseRef: f.keyPassphraseRef, RemoteHost: f.remoteHost.Text, RemotePort: remotePort, LocalPort: localPort}
	passphrase := f.keyPassphrase.Text
	f.keyPassphrase.SetText("")
	return entry, passphrase, f.removePassphrase.Checked, nil
}

func (d *dashboard) persistForm(entry configmanager.Entry, passphrase string, removePassphrase, editing bool, finish func()) {
	err := saveProfile(entry, passphrase, removePassphrase, editing)
	fyne.Do(func() { finish(); d.finishAction("Profile saved", err) })
}
