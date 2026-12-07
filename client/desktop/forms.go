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
	remotePort, localPort                                *widget.Entry
}

func newProfileForm(entry configmanager.Entry) *profileForm {
	form := &profileForm{name: widget.NewEntry(), description: widget.NewEntry(), server: widget.NewEntry(), user: widget.NewEntry(), keyFile: widget.NewEntry(), remoteHost: widget.NewEntry(), remotePort: widget.NewEntry(), localPort: widget.NewEntry()}
	form.setValues(entry)
	return form
}

func (f *profileForm) setValues(entry configmanager.Entry) {
	f.name.SetText(entry.Name)
	f.description.SetText(entry.Description)
	f.server.SetText(entry.Server)
	f.user.SetText(entry.User)
	f.keyFile.SetText(entry.KeyFile)
	f.remoteHost.SetText(entry.RemoteHost)
	f.remotePort.SetText(strconv.Itoa(entry.RemotePort))
	f.localPort.SetText(strconv.Itoa(entry.LocalPort))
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
	return []*widget.FormItem{{Text: "Name", Widget: f.name}, {Text: "Description", Widget: f.description}, {Text: "SSH server", Widget: f.server}, {Text: "User", Widget: f.user}, {Text: "Private key", Widget: f.keyPicker(d)}, {Text: "Remote host", Widget: f.remoteHost}, {Text: "Remote port", Widget: f.remotePort}, {Text: "Local port", Widget: f.localPort}}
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
	entry, err := form.entry()
	if err != nil {
		d.showError(err)
		return
	}
	go d.persistForm(entry, editing, d.activity.start(activitySaveProfile))
}

func (f *profileForm) entry() (configmanager.Entry, error) {
	remotePort, err := strconv.Atoi(f.remotePort.Text)
	if err != nil {
		return configmanager.Entry{}, fmt.Errorf("invalid remote port: %w", err)
	}
	localPort, err := strconv.Atoi(f.localPort.Text)
	if err != nil {
		return configmanager.Entry{}, fmt.Errorf("invalid local port: %w", err)
	}
	return configmanager.Entry{Name: f.name.Text, Description: f.description.Text, Server: f.server.Text, User: f.user.Text, KeyFile: f.keyFile.Text, RemoteHost: f.remoteHost.Text, RemotePort: remotePort, LocalPort: localPort}, nil
}

func (d *dashboard) persistForm(entry configmanager.Entry, editing bool, finish func()) {
	err := saveProfile(entry, editing)
	fyne.Do(func() { finish(); d.finishAction("Profile saved", err) })
}
