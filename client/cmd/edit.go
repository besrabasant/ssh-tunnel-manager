// SPDX-License-Identifier: MIT
// Version: 1.0.0

package cmd

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/besrabasant/ssh-tunnel-manager/client/tui"
	"github.com/spf13/cobra"
)

// EditConfigurationsCmd updates a saved tunnel profile interactively.
var EditConfigurationsCmd = &cobra.Command{
	Use: "edit <configuration name>", Aliases: []string{"e"}, Short: "Edit an SSH tunnel configuration",
	Long: "Edit a saved configuration with the same validated terminal form used by the dashboard.",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		entry, err := tui.LoadConfig(args[0])
		if err != nil {
			printCommandError(cmd, err)
			return
		}
		result, err := tui.PromptConfig(entry, true)
		if errors.Is(err, huh.ErrUserAborted) {
			return
		}
		if err != nil {
			printCommandError(cmd, err)
			return
		}
		if err := tui.SaveConfigForm(result, true); err != nil {
			printCommandError(cmd, err)
			return
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Updated configuration %q.\n", result.Entry.Name)
	},
}
