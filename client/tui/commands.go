// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// loadDataCmd requests saved configurations and running tunnels asynchronously.
func loadDataCmd() tea.Cmd { return func() tea.Msg { return loadData() } }

// loadData reads configuration and active tunnel state from the daemon.
func loadData() dataLoadedMsg {
	configs, err := LoadConfigs("")
	if err != nil {
		return dataLoadedMsg{err: err}
	}
	active, err := LoadActive()
	if err != nil {
		return dataLoadedMsg{err: err}
	}
	ports := make(map[string]int, len(active))
	for _, tunnel := range active {
		ports[tunnel.Name] = tunnel.LocalPort
	}
	return dataLoadedMsg{configs: configs, active: ports}
}

// refreshTickCmd schedules the next periodic refresh.
func refreshTickCmd() tea.Cmd {
	return tea.Tick(config.TunnelRefreshInterval, func(time.Time) tea.Msg { return refreshTickMsg{} })
}

// saveConfigCmd performs an add or edit through the existing daemon service.
func saveConfigCmd(entry configmanager.Entry, editing bool) tea.Cmd {
	return func() tea.Msg { return saveConfig(entry, editing) }
}

// saveConfig selects the corresponding configuration mutation RPC.
func saveConfig(entry configmanager.Entry, editing bool) actionFinishedMsg {
	if editing {
		return mutationResult(actionSave, "Configuration updated", UpdateConfig("", entry))
	}
	return mutationResult(actionSave, "Configuration added", AddConfig("", entry))
}

// deleteConfigCmd removes a profile after its confirmation prompt.
func deleteConfigCmd(name string) tea.Cmd {
	return func() tea.Msg { return mutationResult(actionDelete, "Configuration deleted", DeleteConfig("", name)) }
}

// tunnelCmd starts or stops a tunnel without blocking the UI event loop.
func tunnelCmd(name string, localPort int, active bool) tea.Cmd {
	return func() tea.Msg { return runTunnel(name, localPort, active) }
}

// runTunnel executes the selected start or stop operation.
func runTunnel(name string, localPort int, active bool) actionFinishedMsg {
	if active {
		message, err := KillTunnel(name, domain.AutomaticLocalPort)
		return tunnelResult(name, message, err)
	}
	if localPort == domain.AutomaticLocalPort {
		localPort = domain.UseSavedLocalPort
	}
	message, err := StartTunnel(name, localPort)
	if err != nil {
		if challenge, ok := rpc.HostKeyTrustChallengeFromError(err); ok {
			return actionFinishedMsg{kind: actionTunnel, hostTrust: &hostTrustRequest{configName: name, localPort: localPort, challenge: challenge}}
		}
	}
	return tunnelResult(name, message, err)
}

// tunnelResult formats a tunnel operation result for the dashboard.
func tunnelResult(name string, message string, err error) actionFinishedMsg {
	return actionFinishedMsg{kind: actionTunnel, message: name + ": " + message, err: err}
}

// mutationResult wraps a profile mutation result with its completion message.
func mutationResult(kind actionKind, message string, err error) actionFinishedMsg {
	return actionFinishedMsg{kind: kind, message: message, err: err}
}
