// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tui

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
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

// LoadConfigs now uses daemon RPC (JSON) instead of reading files directly.
// The dir parameter is ignored on purpose; the daemon is the source of truth.
func LoadConfigs(_ string) ([]configmanager.Entry, error) {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return nil, fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()

	rj, err := c.ListConfigurationsJSON(ctx, &pb.ListConfigurationsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list configurations (json) rpc: %w", err)
	}

	outs := make([]configmanager.Entry, 0, len(rj.GetConfigs()))
	for _, tc := range rj.GetConfigs() {
		outs = append(outs, configmanager.Entry{
			Name:        tc.GetName(),
			Description: tc.GetDescription(),
			Server:      tc.GetServer(),
			User:        tc.GetUser(),
			KeyFile:     tc.GetKeyFile(),
			RemoteHost:  tc.GetRemoteHost(),
			RemotePort:  int(tc.GetRemotePort()),
			LocalPort:   int(tc.GetLocalPort()),
		})
	}
	return outs, nil
}

// LoadConfig returns the saved profile with the requested name.
func LoadConfig(name string) (configmanager.Entry, error) {
	configs, err := LoadConfigs("")
	if err != nil {
		return configmanager.Entry{}, err
	}
	for _, entry := range configs {
		if entry.Name == name {
			return entry, nil
		}
	}
	return configmanager.Entry{}, fmt.Errorf("configuration %q not found", name)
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

func AddConfig(_ string, e configmanager.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()

	resp, err := c.AddConfigurationJSON(ctx, &pb.AddOrUpdateConfigurationRequest{
		Name: e.Name,
		Data: &pb.TunnelConfig{
			Name:        e.Name,
			Description: e.Description,
			Server:      e.Server,
			User:        e.User,
			KeyFile:     e.KeyFile,
			RemoteHost:  e.RemoteHost,
			RemotePort:  int32(e.RemotePort),
			LocalPort:   int32(e.LocalPort),
		},
	})
	if err != nil {
		return fmt.Errorf("add config (json) rpc: %w", err)
	}
	if resp.GetStatus() == pb.ResponseStatus_Error {
		return fmt.Errorf("%s", resp.GetMessage())
	}
	return nil
}

// client/tui/service.go (UpdateConfig only)
func UpdateConfig(_ string, e configmanager.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()

	resp, err := c.UpdateConfigurationJSON(ctx, &pb.AddOrUpdateConfigurationRequest{
		Name: e.Name,
		Data: &pb.TunnelConfig{
			Name:        e.Name,
			Description: e.Description,
			Server:      e.Server,
			User:        e.User,
			KeyFile:     e.KeyFile,
			RemoteHost:  e.RemoteHost,
			RemotePort:  int32(e.RemotePort),
			LocalPort:   int32(e.LocalPort),
		},
	})
	if err != nil {
		return fmt.Errorf("update config (json) rpc: %w", err)
	}
	if resp.GetStatus() == pb.ResponseStatus_Error {
		return fmt.Errorf("%s", resp.GetMessage())
	}
	return nil
}

func DeleteConfig(_ string, name string) error {
	c, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return fmt.Errorf("rpc connect: %w", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), config.DashboardRequestTimeout)
	defer cancel()

	resp, err := c.DeleteConfigurationJSON(ctx, &pb.DeleteConfigurationRequest{
		Name: name,
	})
	if err != nil {
		return fmt.Errorf("delete config (json) rpc: %w", err)
	}
	if resp.GetStatus() == pb.ResponseStatus_Error {
		return fmt.Errorf("%s", resp.GetMessage())
	}
	return nil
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
