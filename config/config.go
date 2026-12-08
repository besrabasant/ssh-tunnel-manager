// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package config defines shared application configuration values.
package config

import "time"

// AppVersion is updated by the release workflow.
var AppVersion = "1.10.0"

const (
	// DefaultSSHPort is the SSH port used when none is supplied.
	DefaultSSHPort = "22"
	// TCPNetwork names the stream transport used for local and SSH connections.
	TCPNetwork = "tcp"
	// DaemonNetwork is the transport used by the local authenticated daemon.
	DaemonNetwork = TCPNetwork
	// DaemonAuthorizationHeader is the metadata key carrying the daemon token.
	DaemonAuthorizationHeader = "authorization"
	// DaemonBearerTokenPrefix identifies the token scheme accepted by the daemon.
	DaemonBearerTokenPrefix = "Bearer "
)

// DefaultDaemonPort is the initial local gRPC port written to settings.toml.
const DefaultDaemonPort = 50051

// DefaultLocalHost confines local listeners to the machine.
const DefaultLocalHost = "127.0.0.1"

// LocalhostName is the hostname alias accepted for the daemon loopback address.
const LocalhostName = "localhost"

// DefaultDaemonHost confines the daemon API to the local machine.
const DefaultDaemonHost = DefaultLocalHost

// SettingsFile is the TOML file containing user-editable settings.
const SettingsFile = "settings.toml"

// DaemonTokenFile stores the private token used by local gRPC clients.
const DaemonTokenFile = "daemon.token"

const ConfigDirFlagName = "config-dir"

const DefaultConfigDir = "~/.ssh-tunnel-manager"

const ActiveTunnelsFile = "active_tunnels.json"

// TrustedHostKeysDirectory stores explicitly approved SSH host fingerprints.
const TrustedHostKeysDirectory = "trusted-host-keys"

// PrivateDirectoryMode and PrivateFileMode restrict credentials and profiles to the owner.
const (
	PrivateDirectoryMode = 0700
	PrivateFileMode      = 0600
	// MinimumDaemonTokenLength permits compatible existing tokens while rejecting short credentials.
	MinimumDaemonTokenLength = 40
	// DaemonTokenEntropyBytes is the number of cryptographically random token bytes.
	DaemonTokenEntropyBytes = 32
)

const (
	// DaemonConnectTimeout bounds the client's initial connection attempt.
	DaemonConnectTimeout = 3 * time.Second
	// DashboardRequestTimeout bounds configuration and status requests from the TUI.
	DashboardRequestTimeout = 8 * time.Second
	// DefaultRequestTimeout bounds ordinary CLI RPC calls.
	DefaultRequestTimeout = 10 * time.Second
	// TunnelOperationTimeout bounds tunnel start and stop RPC calls.
	TunnelOperationTimeout = 20 * time.Second
	// TunnelRefreshInterval controls periodic dashboard refreshes.
	TunnelRefreshInterval = 5 * time.Second
)
