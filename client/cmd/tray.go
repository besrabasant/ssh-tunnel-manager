// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	indicator "github.com/besrabasant/ssh-tunnel-manager/client/tray"
	"github.com/spf13/cobra"
)

// TrayCmd opens the desktop indicator for daemon-managed tunnels.
var TrayCmd = &cobra.Command{
	Use:   "tray",
	Short: "Show active tunnel status in the system tray",
	RunE: func(_ *cobra.Command, _ []string) error {
		if runInBackground {
			return indicator.Run()
		}
		return indicator.Start()
	},
}

var runInBackground bool

func init() {
	flagName := indicator.BackgroundFlagName
	TrayCmd.Flags().BoolVar(&runInBackground, flagName, false, "")
	TrayCmd.Flags().Lookup(flagName).Hidden = true
}
