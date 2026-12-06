// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import "errors"

var (
	// ErrProfileAlreadyExists classifies attempts to create duplicate profiles.
	ErrProfileAlreadyExists = errors.New("profile already exists")
	// ErrProfileNotFound classifies lookups and mutations for missing profiles.
	ErrProfileNotFound = errors.New("profile not found")
	// ErrProfileActive prevents changing a profile used by an active tunnel.
	ErrProfileActive = errors.New("profile has an active tunnel")
	// ErrTunnelStateChanged reports a tunnel removed between lookup and stop.
	ErrTunnelStateChanged = errors.New("tunnel state changed during operation")
)
