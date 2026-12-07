// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func (d *dashboard) toggleTunnel(entry configmanager.Entry, running bool) {
	label := activityStartTunnel
	if running {
		label = activityStopTunnel
	}
	go d.performTunnel(entry, running, d.activity.start(label))
}

func (d *dashboard) performTunnel(entry configmanager.Entry, running bool, finish func()) {
	err := runTunnel(entry, running)
	var trust *hostTrustError
	if errors.As(err, &trust) {
		finish()
		fyne.Do(func() { d.confirmHostTrust(trust) })
		return
	}
	fyne.Do(func() { finish(); d.finishAction("Tunnel operation complete", err) })
}

func (d *dashboard) confirmHostTrust(trust *hostTrustError) {
	challenge := trust.challenge
	content := widget.NewLabel(hostTrustMessage(challenge))
	dialog.ShowCustomConfirm("Trust SSH host key?", "Y", "n", content, func(approved bool) {
		if !approved {
			d.status.SetText("SSH host trust declined")
			return
		}
		go d.finishApprovedTrust(trust, d.activity.start(activityTrustHost))
	}, d.window)
}

func hostTrustMessage(challenge rpc.HostKeyTrustChallenge) string {
	message := fmt.Sprintf("SSH server: %s\nFingerprint: %s", challenge.Address, challenge.Fingerprint)
	if challenge.TrustedFingerprint != "" {
		message += "\nCurrently trusted: " + challenge.TrustedFingerprint
	}
	return message + "\n\nVerify this fingerprint with the server administrator before trusting it."
}

func (d *dashboard) finishApprovedTrust(trust *hostTrustError, finish func()) {
	err := approveHost(trust.name, trust.port, trust.challenge)
	fyne.Do(func() { finish(); d.finishAction("Tunnel operation complete", err) })
}

func (d *dashboard) finishAction(message string, err error) {
	if err != nil {
		d.showError(err)
		return
	}
	d.status.SetText(message)
	d.refresh()
}

func (d *dashboard) confirmDelete(name string) {
	dialog.ShowConfirm("Delete profile", "Delete "+name+"?", func(confirmed bool) {
		if confirmed {
			go d.removeProfile(name, d.activity.start(activityDeleteProfile))
		}
	}, d.window)
}

func (d *dashboard) removeProfile(name string, finish func()) {
	err := deleteProfile(name)
	fyne.Do(func() { finish(); d.finishAction("Profile deleted", err) })
}
