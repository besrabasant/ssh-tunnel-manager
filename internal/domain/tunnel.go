// SPDX-License-Identifier: MIT
// Version: 1.0.0

package domain

import "time"

// ActiveTunnel describes a forwarding tunnel restored by the daemon.
type ActiveTunnel struct {
	ConfigName string        `json:"config_name"`
	LocalPort  int           `json:"local_port"`
	LocalAddr  string        `json:"local_addr,omitempty"`
	RemoteAddr string        `json:"remote_addr,omitempty"`
	Server     string        `json:"server,omitempty"`
	User       string        `json:"user,omitempty"`
	SavedAt    string        `json:"saved_at,omitempty"`
	Metrics    TunnelMetrics `json:"-"`
}

// TunnelMetrics contains counters measured for one live tunnel session.
type TunnelMetrics struct {
	OpenConnections int       // Number of local TCP streams currently being forwarded.
	BytesSent       uint64    // Bytes accepted by the remote side of the tunnel.
	BytesReceived   uint64    // Bytes accepted by the local side of the tunnel.
	StartedAt       time.Time // Time the SSH session became ready.
}
