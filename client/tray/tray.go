// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package tray provides a desktop status indicator for daemon-managed tunnels.
package tray

import (
	"fmt"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/client/tui"
	"github.com/gogpu/systray"
)

const refreshInterval = 3 * time.Second

// BackgroundFlagName selects the detached tray process launched by Start.
const BackgroundFlagName = "internal-tray-runner"

// Run starts a desktop tray indicator and refreshes it from daemon state.
func Run() error {
	refresh := make(chan struct{}, 1)
	indicator := systray.New()
	indicator.SetIcon(statusIcon(false)).SetTooltip(applicationTitle)
	indicator.SetMenu(buildMenu(nil, nil, refresh, indicator))
	indicator.Show()
	go refreshLoop(indicator, refresh)
	if err := indicator.Run(); err != nil {
		return fmt.Errorf("run desktop tray: %w", err)
	}
	return nil
}

func refreshLoop(indicator *systray.SystemTray, refresh chan struct{}) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	refreshIndicator(indicator, refresh)
	for {
		select {
		case <-ticker.C:
			refreshIndicator(indicator, refresh)
		case <-refresh:
			refreshIndicator(indicator, refresh)
		}
	}
}

func refreshIndicator(indicator *systray.SystemTray, refresh chan<- struct{}) {
	active, err := tui.LoadActive()
	indicator.SetIcon(statusIcon(err == nil && len(active) > 0))
	indicator.SetTooltip(formatTooltip(active, err))
	indicator.SetMenu(buildMenu(active, err, refresh, indicator))
}
