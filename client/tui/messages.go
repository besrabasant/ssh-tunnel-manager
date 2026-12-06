// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import "github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"

// dataLoadedMsg carries a daemon snapshot into the dashboard update loop.
type dataLoadedMsg struct {
	configs []configmanager.Entry
	active  map[string]int
	err     error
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
	kind    actionKind
	message string
	err     error
}

// refreshTickMsg schedules another daemon state refresh.
type refreshTickMsg struct{}
