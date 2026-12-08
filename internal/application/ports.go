// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package application defines use-case ports and coordinates domain operations.
package application

import (
	"context"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

// ProfileRepository stores profiles without exposing its persistence format.
type ProfileRepository interface {
	ListProfiles(context.Context) ([]domain.Profile, error)
	GetProfile(context.Context, string) (domain.Profile, error)
	CreateProfile(context.Context, domain.Profile) error
	UpdateProfile(context.Context, domain.Profile) error
	DeleteProfile(context.Context, string) error
}

// TunnelRuntime controls SSH forwarding without exposing its implementation.
type TunnelRuntime interface {
	Start(context.Context, domain.Profile, int) (string, error)
	Stop(context.Context, string, int32) (string, bool, error)
	ListActive(context.Context) ([]domain.ActiveTunnel, error)
	Shutdown()
}

// ActiveTunnelStore persists the tunnel state needed for daemon restoration.
type ActiveTunnelStore interface {
	Load(context.Context) ([]domain.ActiveTunnel, error)
	Save(context.Context, []domain.ActiveTunnel) error
}

// TunnelApplication exposes use cases to inbound adapters.
type TunnelApplication interface {
	ListProfiles(context.Context) ([]domain.Profile, error)
	GetProfile(context.Context, string) (domain.Profile, error)
	AddProfile(context.Context, domain.Profile) error
	UpdateProfile(context.Context, domain.Profile) error
	DeleteProfile(context.Context, string) error
	StartTunnel(context.Context, string, int32) (string, error)
	StopTunnel(context.Context, string, int32) (string, error)
	ListActiveTunnels(context.Context) ([]domain.ActiveTunnel, error)
	ListTunnelPlugins(context.Context) ([]TunnelPluginStatus, error)
	RestoreTunnels(context.Context) error
	PersistTunnels(context.Context) error
	Shutdown()
}
