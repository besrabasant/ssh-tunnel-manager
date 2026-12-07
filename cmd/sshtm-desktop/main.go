// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

// Command sshtm-desktop provides the graphical SSH Tunnel Manager client.
package main

import "github.com/besrabasant/ssh-tunnel-manager/client/desktop"

func main() { desktop.Run() }
