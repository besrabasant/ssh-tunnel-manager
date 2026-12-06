// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

// TunnelManager defines low-level SSH forwarding operations for the runtime adapter.
type TunnelManager interface {
	CreateResultChannels() (chan string, chan error)
	StartTunneling(context.Context, configmanager.Entry, int, chan<- string, chan<- error)
	SaveActiveTunnels(string) error
	GetConnections() SSHConnections
	StopConnection(int, string) bool
	Shutdown()
}

// TunnelService preserves the high-level API used by existing Go callers.
type TunnelService interface {
	StartTunnel(context.Context, string, int32) (string, error)
	StopTunnel(context.Context, string, int32) (string, error)
	ListActiveTunnels(context.Context) ([]domain.ActiveTunnel, error)
	RestoreTunnels(context.Context) error
	PersistTunnels() error
	GetManager() TunnelManager
	Shutdown()
}
