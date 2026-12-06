// SPDX-License-Identifier: MIT
// Version: 1.0.0

package domain

// ActiveTunnel describes a forwarding tunnel restored by the daemon.
type ActiveTunnel struct {
	ConfigName string `json:"config_name"`
	LocalPort  int    `json:"local_port"`
	LocalAddr  string `json:"local_addr,omitempty"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	Server     string `json:"server,omitempty"`
	User       string `json:"user,omitempty"`
	SavedAt    string `json:"saved_at,omitempty"`
}
