// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package config defines shared application configuration values.
package config

// AppVersion is updated by the release workflow.
var AppVersion = "1.4.0"

// DefaultSSHPort is the SSH port used when none is supplied.
const DefaultSSHPort = "22"

// DefaultDaemonPort is the initial local gRPC port written to settings.toml.
const DefaultDaemonPort = 50051

// DefaultLocalHost confines local listeners to the machine.
const DefaultLocalHost = "127.0.0.1"

// DefaultDaemonHost confines the daemon API to the local machine.
const DefaultDaemonHost = DefaultLocalHost

// DaemonNetwork is the transport used by the local authenticated daemon.
const DaemonNetwork = "tcp"

// SettingsFile is the TOML file containing user-editable settings.
const SettingsFile = "settings.toml"

// DaemonTokenFile stores the private token used by local gRPC clients.
const DaemonTokenFile = "daemon.token"

const ConfigDirFlagName = "config-dir"

const DefaultConfigDir = "~/.ssh-tunnel-manager"

const ActiveTunnelsFile = "active_tunnels.json"

// PrivateDirectoryMode and PrivateFileMode restrict credentials and profiles to the owner.
const (
	PrivateDirectoryMode = 0700
	PrivateFileMode      = 0600
)
