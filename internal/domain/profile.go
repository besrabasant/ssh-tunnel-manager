// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package domain contains profile and tunnel values with no adapter dependencies.
package domain

import (
	"errors"
	"strings"
)

const (
	MinimumPort        = 1
	MinimumRemotePort  = MinimumPort
	AutomaticLocalPort = 0
	MaximumPort        = 65535
	UseSavedLocalPort  = -1
	// UnavailablePort marks a lookup that did not find an active tunnel.
	UnavailablePort = -1
)

var (
	ErrProfileFieldsRequired = errors.New("name, server, user, key file, and remote host are required")
	ErrInvalidProfilePorts   = errors.New("remote port must be 1-65535 and local port must be 0-65535")
	ErrInvalidRequestedPort  = errors.New("requested local port must be -1 or 0-65535")
)

// Profile is a saved SSH forwarding configuration.
type Profile struct {
	Name        string
	Description string
	Server      string
	User        string
	KeyFile     string
	// KeyPassphraseRef identifies a passphrase stored in the user's OS keyring.
	KeyPassphraseRef string `json:",omitempty"`
	RemoteHost       string
	RemotePort       int
	LocalPort        int
}

// Validate checks the required profile fields and TCP port bounds.
func (p Profile) Validate() error {
	if profileFieldsMissing(p) {
		return ErrProfileFieldsRequired
	}
	if !validProfilePorts(p) {
		return ErrInvalidProfilePorts
	}
	return nil
}

func profileFieldsMissing(p Profile) bool {
	return strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Server) == "" ||
		strings.TrimSpace(p.User) == "" || strings.TrimSpace(p.KeyFile) == "" || strings.TrimSpace(p.RemoteHost) == ""
}

func validProfilePorts(p Profile) bool {
	return p.RemotePort >= MinimumRemotePort && p.RemotePort <= MaximumPort &&
		p.LocalPort >= AutomaticLocalPort && p.LocalPort <= MaximumPort
}
