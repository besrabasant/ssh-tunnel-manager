// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// dataLoadedMsg carries a daemon snapshot into the dashboard update loop.
type dataLoadedMsg struct {
	configs []configmanager.Entry
	active  map[string]Active
	plugins []Plugin
	err     error
}

// Plugin contains the daemon's view of one loaded tunnel plugin.
type Plugin struct {
	ID           string
	Running      bool
	Connections  []PluginConnection
	DetailsError string
}

// PluginConnection describes one Kubernetes forward reported by an external plugin.
type PluginConnection struct {
	ProfileName  string
	ContextName  string
	Namespace    string
	ResourceKind string
	ResourceName string
	Address      string
	LocalPort    string
	RemotePort   string
	State        string
}

// actionKind identifies which configuration or tunnel operation completed.
type actionKind uint8

const (
	actionSave actionKind = iota
	actionDelete
	actionTunnel
)

// actionFinishedMsg reports the result of an asynchronous daemon operation.
type actionFinishedMsg struct {
	kind      actionKind
	message   string
	err       error
	hostTrust *hostTrustRequest
}

type hostTrustRequest struct {
	configName string
	localPort  int
	challenge  rpc.HostKeyTrustChallenge
}

// refreshTickMsg schedules another daemon state refresh.
type refreshTickMsg struct{}
