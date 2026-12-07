// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/client/tui"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/spf13/cobra"
)

// AddConfigurationsCmd collects and saves a tunnel profile interactively.
var AddConfigurationsCmd = &cobra.Command{
	Use: "add", Aliases: []string{"a"}, Short: "Add an SSH tunnel configuration",
	Long: "Add a configuration with a validated, keyboard-friendly terminal form.",
	Args: cobra.NoArgs,
	Run: func(cmd *cobra.Command, _ []string) {
		result, err := tui.PromptConfig(configmanager.Entry{}, false)
		if errors.Is(err, huh.ErrUserAborted) {
			return
		}
		if err != nil {
			printCommandError(cmd, err)
			return
		}
		if err := tui.SaveConfigForm(result, false); err != nil {
			printCommandError(cmd, err)
			return
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Added configuration %q.\n", result.Entry.Name)
	},
}

// printCommandError sends an interactive command failure to Cobra's error stream.
func printCommandError(cmd *cobra.Command, err error) {
	fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
}
