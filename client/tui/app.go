// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package tui implements the interactive terminal interface.
package tui

import tea "charm.land/bubbletea/v2"

// Run starts the Bubble Tea tunnel and configuration dashboard.
func Run() error {
	_, err := tea.NewProgram(newDashboardModel()).Run()
	return err
}
