// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"fmt"
	"strconv"

	"github.com/besrabasant/ssh-tunnel-manager/client/formatters"
	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
	"github.com/spf13/cobra"
)

// maximumTunnelCommandArguments allows a profile name and optional local port.
const maximumTunnelCommandArguments = 2

// StartSshTunnelCmd starts a saved SSH tunnel from the command line.
var StartSshTunnelCmd = &cobra.Command{
	Use:           "tunnel <configuration name> [local port]",
	Aliases:       []string{"t"},
	Short:         "Start an SSH tunnel using a saved configuration, optionally specifying a local port.",
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("configuration name is required")
		}
		localPort := requestedLocalPort(args)
		c, cleanup, err := lib.CreateDaemonServiceClient()
		if err != nil {
			return err
		}
		defer cleanup()
		request := &pb.StartTunnelRequest{ConfigName: args[0], LocalPort: int32(localPort)}
		response, err := startTunnelWithHostTrust(cmd, c, request)
		if err != nil {
			return fmt.Errorf("could not execute command: %w", err)
		}
		output := cmd.OutOrStdout()
		_, err = fmt.Fprint(output, formatters.NewOperationFormatter(output).Format(formatters.OperationFromStart(response)))
		return err
	},
	Args: cobra.MaximumNArgs(maximumTunnelCommandArguments),
	Long: `
Start an SSH tunnel using a predefined configuration, with the option to specify a local port for forwarding.

When a server's key is not trusted, an interactive terminal asks you to verify the displayed SHA-256 fingerprint with the server administrator. The [Y/n] prompt pins that exact key and retries the connection on Y or Enter. Non-interactive use never prompts or trusts a key automatically.

Usage:
- sshtm tunnel my_configuration
- sshtm tunnel my_configuration 8080
- sshtm t my_configuration
`,
}

// requestedLocalPort parses an override or uses the profile's saved port.
func requestedLocalPort(args []string) int {
	if len(args) < 2 {
		return domain.UseSavedLocalPort
	}
	port, err := strconv.Atoi(args[1])
	if err != nil {
		return domain.UseSavedLocalPort
	}
	return port
}
