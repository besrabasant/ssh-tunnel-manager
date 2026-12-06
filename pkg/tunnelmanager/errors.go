// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import "errors"

var (
	// ErrSSHClientUnavailable indicates that a tunnel was stopped before forwarding could dial.
	ErrSSHClientUnavailable = errors.New("SSH client is closed")
	// ErrTunnelManagerShuttingDown indicates that tunnel registration was attempted after shutdown.
	ErrTunnelManagerShuttingDown = errors.New("tunnel manager is shutting down")
)
