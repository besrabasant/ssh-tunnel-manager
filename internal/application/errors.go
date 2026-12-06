// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"errors"
	"fmt"
)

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

// ProfileActiveError identifies the active listener that blocks profile changes.
type ProfileActiveError struct{ Port int }

// Error reports which listener currently uses the profile.
func (e *ProfileActiveError) Error() string {
	return fmt.Sprintf("%s on port %d", ErrProfileActive, e.Port)
}

// Unwrap allows callers to classify active-profile conflicts with errors.Is.
func (e *ProfileActiveError) Unwrap() error { return ErrProfileActive }
