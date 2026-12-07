// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/spf13/cobra"
)

const noTrustedHostsMessage = "No trusted SSH hosts are configured."

// ListTrustedSSHHostsCmd lists the application's approved SSH host identities.
var ListTrustedSSHHostsCmd = &cobra.Command{
	Use:   "trusted-hosts",
	Short: "List approved SSH host keys",
	Args:  cobra.NoArgs,
	RunE:  runListTrustedSSHHosts,
}

func runListTrustedSSHHosts(cmd *cobra.Command, _ []string) error {
	hosts, err := tunnelmanager.ListTrustedSSHHosts(configuredConfigDir())
	if err != nil {
		return err
	}
	return printTrustedSSHHosts(cmd, hosts)
}

func printTrustedSSHHosts(cmd *cobra.Command, hosts []tunnelmanager.TrustedSSHHost) error {
	if len(hosts) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), noTrustedHostsMessage)
		return err
	}
	for _, host := range hosts {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", host.Address, host.KeyType, host.Fingerprint); err != nil {
			return err
		}
	}
	return nil
}

// RevokeTrustedSSHHostCmd removes one application's approved SSH host identity.
var RevokeTrustedSSHHostCmd = &cobra.Command{
	Use:   "untrust-host <server[:port]>",
	Short: "Remove an approved SSH host key",
	Args:  cobra.ExactArgs(1),
	RunE:  runRevokeTrustedSSHHost,
}

func runRevokeTrustedSSHHost(cmd *cobra.Command, args []string) error {
	if err := tunnelmanager.RevokeTrustedSSHHost(configuredConfigDir(), args[0]); err != nil {
		return err
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Removed SSH host key pin for %s\n", args[0])
	return err
}
