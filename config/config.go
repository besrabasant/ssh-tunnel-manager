// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package config defines shared application configuration values.
package config

// AppVersion is updated by the release workflow.
var AppVersion = "1.1.6"

// DefaultSSHPort is the SSH port used when none is supplied.
const DefaultSSHPort = "22"

// Host and Port identify the legacy local gRPC endpoint.
const Host = "localhost"

const Port = "50051"

const Address = Host + ":" + Port

// DaemonSocketFile is the user-scoped daemon socket filename.
const DaemonSocketFile = "sshtmd.sock"

const ConfigDirFlagName = "config-dir"

const DefaultConfigDir = "~/.ssh-tunnel-manager"

const ActiveTunnelsFile = "active_tunnels.json"
