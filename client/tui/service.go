// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// Active contains current runtime state and counters for one tunnel.
type Active struct {
	Name              string // Saved profile name.
	LocalPort         int    // Local listener port, or zero if the tunnel is inactive.
	OpenConnections   int    // Local TCP streams currently being forwarded.
	BytesSent         uint64 // Bytes forwarded from the local client to the remote host.
	BytesReceived     uint64 // Bytes forwarded from the remote host to the local client.
	StartedAtUnixNano int64  // SSH session start time in Unix nanoseconds.
}

func LoadActive() ([]Active, error) {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return nil, fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()

	rj, err := c.ListActiveTunnelsJSON(ctx, &pb.ListActiveTunnelsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list active tunnels (json) rpc: %w", err)
	}

	out := make([]Active, 0, len(rj.GetTunnels()))
	for _, t := range rj.GetTunnels() {
		out = append(out, Active{
			Name:              t.GetName(),
			LocalPort:         int(t.GetLocalPort()),
			OpenConnections:   int(t.GetOpenConnections()),
			BytesSent:         t.GetBytesSent(),
			BytesReceived:     t.GetBytesReceived(),
			StartedAtUnixNano: t.GetStartedAtUnixNano(),
		})
	}
	return out, nil
}

// LoadPlugins returns plugins discovered and monitored by the daemon.
func LoadPlugins() ([]Plugin, error) {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return nil, fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()
	response, err := c.ListPlugins(ctx, &pb.ListPluginsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list plugins rpc: %w", err)
	}
	return mapPlugins(response.GetPlugins()), nil
}

func mapPlugins(plugins []*pb.PluginInfo) []Plugin {
	result := make([]Plugin, 0, len(plugins))
	for _, plugin := range plugins {
		result = append(result, mapPlugin(plugin))
	}
	return result
}

// mapPlugin adapts one daemon plugin record for the TUI model.
func mapPlugin(plugin *pb.PluginInfo) Plugin {
	status := Plugin{ID: plugin.GetId(), Running: plugin.GetRunning(), DetailsError: plugin.GetDetailsError()}
	for _, connection := range plugin.GetConnections() {
		status.Connections = append(status.Connections, mapPluginConnection(connection))
	}
	return status
}

// mapPluginConnection converts one protobuf connection to the TUI model.
func mapPluginConnection(connection *pb.PluginConnection) PluginConnection {
	return PluginConnection{
		ProfileName: connection.GetProfileName(), ContextName: connection.GetContextName(),
		Namespace: connection.GetNamespace(), ResourceKind: connection.GetResourceKind(),
		ResourceName: connection.GetResourceName(), Address: connection.GetAddress(),
		LocalPort: connection.GetLocalPort(), RemotePort: connection.GetRemotePort(),
		State: connection.GetState(),
	}
}

func StartTunnel(name string, localPort int) (string, error) {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return "", fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.TunnelOperationTimeout)
	defer cancel()

	resp, err := c.StartTunnel(ctx, &pb.StartTunnelRequest{ConfigName: name, LocalPort: int32(localPort)})
	if err != nil {
		return "", fmt.Errorf("start failed: %w", err)
	}
	return resp.GetResult(), nil
}

func KillTunnel(name string, localPort int) (string, error) {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return "", fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.TunnelOperationTimeout)
	defer cancel()

	resp, err := c.KillTunnel(ctx, &pb.KillTunnelRequest{ConfigName: name, LocalPort: int32(localPort)})
	if err != nil {
		return "", fmt.Errorf("kill failed: %w", err)
	}
	return resp.GetResult(), nil
}
