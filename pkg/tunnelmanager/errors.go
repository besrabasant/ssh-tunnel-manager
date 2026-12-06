// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import "errors"

// ErrSSHClientUnavailable indicates that a tunnel was stopped before forwarding could dial.
var ErrSSHClientUnavailable = errors.New("SSH client is closed")
