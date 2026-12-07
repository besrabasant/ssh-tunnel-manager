// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import "errors"

var (
	// ErrSSHClientUnavailable indicates that a tunnel was stopped before forwarding could dial.
	ErrSSHClientUnavailable = errors.New("SSH client is closed")
	// ErrTunnelManagerShuttingDown indicates that tunnel registration was attempted after shutdown.
	ErrTunnelManagerShuttingDown = errors.New("tunnel manager is shutting down")
	// ErrSSHHostKeyUntrusted indicates no approved fingerprint matches the SSH server.
	ErrSSHHostKeyUntrusted = errors.New("SSH host key is not trusted")
	// ErrInvalidSSHHostFingerprint indicates a malformed SHA-256 SSH key fingerprint.
	ErrInvalidSSHHostFingerprint = errors.New("invalid SSH host fingerprint")
	// ErrSSHHostPinNotFound indicates no application trust pin exists for the server.
	ErrSSHHostPinNotFound = errors.New("SSH host key pin not found")
)
