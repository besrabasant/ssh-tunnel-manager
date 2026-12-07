// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// activeTunnelProto maps live tunnel state and its runtime counters to the RPC model.
func activeTunnelProto(tunnel domain.ActiveTunnel) *rpc.ActiveTunnel {
	startedAt := int64(0)
	if !tunnel.Metrics.StartedAt.IsZero() {
		startedAt = tunnel.Metrics.StartedAt.UnixNano()
	}
	return &rpc.ActiveTunnel{
		Name: tunnel.ConfigName, LocalPort: int32(tunnel.LocalPort),
		RemoteAddr: tunnel.RemoteAddr, LocalAddr: tunnel.LocalAddr, Server: tunnel.Server,
		OpenConnections: uint32(tunnel.Metrics.OpenConnections), BytesSent: tunnel.Metrics.BytesSent,
		BytesReceived: tunnel.Metrics.BytesReceived, StartedAtUnixNano: startedAt,
	}
}
