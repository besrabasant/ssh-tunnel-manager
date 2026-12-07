package main

import (
	"fmt"
	"os"

	"github.com/besrabasant/ssh-tunnel-manager/client/cmd"
)

func main() {
	cmd.SshtmCmd.AddCommand(cmd.AddConfigurationsCmd)
	cmd.SshtmCmd.AddCommand(cmd.ListConfigurationsCmd)
	cmd.SshtmCmd.AddCommand(cmd.EditConfigurationsCmd)
	cmd.SshtmCmd.AddCommand(cmd.DeleteConfigurationsCmd)

	cmd.SshtmCmd.AddCommand(cmd.StartSshTunnelCmd)
	cmd.SshtmCmd.AddCommand(cmd.ListActiveSshTunnels)
	cmd.SshtmCmd.AddCommand(cmd.KillSshTunnelCmd)
	cmd.SshtmCmd.AddCommand(cmd.TrustSSHHostCmd)
	cmd.SshtmCmd.AddCommand(cmd.ListTrustedSSHHostsCmd)
	cmd.SshtmCmd.AddCommand(cmd.RevokeTrustedSSHHostCmd)
	cmd.SshtmCmd.AddCommand(cmd.TrayCmd)
	cmd.SshtmCmd.AddCommand(cmd.HelpCmd)
	cmd.SshtmCmd.Long = cmd.HelpCmd.Long

	cmd.SshtmCmd.AddCommand(cmd.VersionCmd)

	if err := cmd.SshtmCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
