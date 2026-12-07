// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"fmt"
	"os"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/spf13/cobra"
)

// TrustSSHHostCmd pins a host key after an operator verifies its fingerprint independently.
var TrustSSHHostCmd = &cobra.Command{
	Use:   "trust-host <server[:port]> <SHA256-fingerprint>",
	Short: "Trust an SSH host key fingerprint",
	Long:  "Verify the fingerprint with the server administrator before running this command. The selected key must also be offered by the server.",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := tunnelmanager.TrustSSHHost(configuredConfigDir(), args[0], args[1]); err != nil {
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Trusted SSH host %s with fingerprint %s\n", args[0], args[1])
		return err
	},
}

func configuredConfigDir() string {
	if value := os.Getenv(config.ConfigDirFlagName); value != "" {
		return value
	}
	return config.DefaultConfigDir
}
