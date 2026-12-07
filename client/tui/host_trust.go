// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
)

const hostTrustOperationTimeout = 30 * time.Second

func (m *dashboardModel) updateHostTrust(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch strings.ToLower(msg.String()) {
	case "y", "enter":
		request := m.pendingTrust
		m.pendingTrust = nil
		m.busy = true
		m.status = "Pinning verified SSH host key and retrying…"
		return m, approveHostTrustCmd(request)
	case "n", "esc", "escape":
		m.pendingTrust = nil
		m.status, m.statusErr = "SSH host trust declined", false
	}
	return m, nil
}

func approveHostTrustCmd(request *hostTrustRequest) tea.Cmd {
	return func() tea.Msg { return approveHostTrust(request) }
}

func approveHostTrust(request *hostTrustRequest) actionFinishedMsg {
	ctx, cancel := context.WithTimeout(context.Background(), hostTrustOperationTimeout)
	defer cancel()
	err := tunnelmanager.TrustSSHHostContext(ctx, config.ConfigDirectory(), request.challenge.Address, request.challenge.Fingerprint)
	if err != nil {
		return tunnelResult(request.configName, "", err)
	}
	message, err := StartTunnel(request.configName, request.localPort)
	return tunnelResult(request.configName, message, err)
}
