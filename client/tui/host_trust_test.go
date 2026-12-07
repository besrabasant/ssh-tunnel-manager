// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// TestApplyActionOpensHostTrustConfirmation surfaces a daemon challenge in the dashboard.
func TestApplyActionOpensHostTrustConfirmation(t *testing.T) {
	model := &dashboardModel{busy: true}
	request := &hostTrustRequest{challenge: rpc.HostKeyTrustChallenge{Address: "host:22", Fingerprint: "SHA256:fingerprint"}}
	updatedModel, command := model.applyAction(actionFinishedMsg{hostTrust: request})
	updated := updatedModel.(*dashboardModel)
	if command != nil || updated.pendingTrust != request || updated.busy || updated.statusErr {
		t.Fatalf("trust confirmation state = %#v, command = %v", updated, command)
	}
}

// TestUpdateHostTrustDeclinesWithoutEnrolling clears the prompt on N or Escape.
func TestUpdateHostTrustDeclinesWithoutEnrolling(t *testing.T) {
	model := &dashboardModel{pendingTrust: &hostTrustRequest{}}
	updatedModel, command := model.updateHostTrust(tea.KeyPressMsg{Code: 'n', Text: "n"})
	updated := updatedModel.(*dashboardModel)
	if command != nil || updated.pendingTrust != nil || updated.status != "SSH host trust declined" {
		t.Fatalf("declined trust state = %#v, command = %v", updated, command)
	}
}

// TestHostTrustPromptShowsExistingPin makes key rotations explicit before approval.
func TestHostTrustPromptShowsExistingPin(t *testing.T) {
	challenge := rpc.HostKeyTrustChallenge{Address: "host:22", Fingerprint: "new", TrustedFingerprint: "old"}
	content := hostTrustPromptContent(challenge)
	if !strings.Contains(content, "Fingerprint: new") || !strings.Contains(content, "Currently trusted: old") {
		t.Fatalf("host trust prompt omitted key comparison: %q", content)
	}
}
