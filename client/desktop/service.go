// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/client/lib"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
)

// hostTrustTimeout bounds fingerprint pinning before tunnel retry.
const hostTrustTimeout = 30 * time.Second

type activeTunnel struct {
	Name          string
	LocalPort     int
	Connections   int
	BytesSent     uint64
	BytesReceived uint64
}

func loadActive() ([]activeTunnel, error) {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	defer cancel()
	response, err := client.ListActiveTunnelsJSON(ctx, &pb.ListActiveTunnelsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list active tunnels: %w", err)
	}
	return mapActive(response.GetTunnels()), nil
}

type pluginStatus struct {
	ID           string
	Running      bool
	Connections  []pluginConnection
	DetailsError string
}

type pluginConnection struct {
	ProfileName  string
	ContextName  string
	Namespace    string
	ResourceKind string
	ResourceName string
	Address      string
	LocalPort    string
	RemotePort   string
	State        string
}

func loadPlugins() ([]pluginStatus, error) {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	defer cancel()
	response, err := client.ListPlugins(ctx, &pb.ListPluginsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list plugins: %w", err)
	}
	return mapPlugins(response.GetPlugins()), nil
}

func mapPlugins(plugins []*pb.PluginInfo) []pluginStatus {
	statuses := make([]pluginStatus, 0, len(plugins))
	for _, plugin := range plugins {
		statuses = append(statuses, mapPlugin(plugin))
	}
	return statuses
}

// mapPlugin adapts one daemon plugin record for the desktop dashboard.
func mapPlugin(plugin *pb.PluginInfo) pluginStatus {
	status := pluginStatus{ID: plugin.GetId(), Running: plugin.GetRunning(), DetailsError: plugin.GetDetailsError()}
	for _, connection := range plugin.GetConnections() {
		status.Connections = append(status.Connections, mapPluginConnection(connection))
	}
	return status
}

// mapPluginConnection converts one protobuf connection to the desktop model.
func mapPluginConnection(connection *pb.PluginConnection) pluginConnection {
	return pluginConnection{
		ProfileName: connection.GetProfileName(), ContextName: connection.GetContextName(),
		Namespace: connection.GetNamespace(), ResourceKind: connection.GetResourceKind(),
		ResourceName: connection.GetResourceName(), Address: connection.GetAddress(),
		LocalPort: connection.GetLocalPort(), RemotePort: connection.GetRemotePort(),
		State: connection.GetState(),
	}
}

func mapActive(tunnels []*pb.ActiveTunnel) []activeTunnel {
	active := make([]activeTunnel, 0, len(tunnels))
	for _, item := range tunnels {
		active = append(active, activeTunnel{Name: item.GetName(), LocalPort: int(item.GetLocalPort()), Connections: int(item.GetOpenConnections()), BytesSent: item.GetBytesSent(), BytesReceived: item.GetBytesReceived()})
	}
	return active
}

func runTunnel(entry configmanager.Entry, active bool) error {
	if active {
		return invokeTunnel(entry.Name, domain.AutomaticLocalPort, true)
	}
	err := invokeTunnel(entry.Name, domain.UseSavedLocalPort, false)
	challenge, ok := pb.HostKeyTrustChallengeFromError(err)
	if ok {
		return &hostTrustError{name: entry.Name, port: domain.UseSavedLocalPort, challenge: challenge}
	}
	return err
}

func invokeTunnel(name string, port int, stop bool) error {
	client, cleanup, ctx, cancel, err := daemonRequest(config.TunnelOperationTimeout)
	if err != nil {
		return err
	}
	defer cleanup()
	defer cancel()
	return invokeTunnelRPC(ctx, client, name, port, stop)
}

func invokeTunnelRPC(ctx context.Context, client pb.DaemonServiceClient, name string, port int, stop bool) error {
	if stop {
		response, err := client.KillTunnel(ctx, &pb.KillTunnelRequest{ConfigName: name, LocalPort: int32(port)})
		if err != nil {
			return err
		}
		return tunnelResponseError(response.GetMessage(), response.GetStatus(), nil)
	}
	response, err := client.StartTunnel(ctx, &pb.StartTunnelRequest{ConfigName: name, LocalPort: int32(port)})
	if err != nil {
		return err
	}
	return tunnelResponseError(response.GetMessage(), response.GetStatus(), nil)
}

func tunnelResponseError(message string, status pb.ResponseStatus, err error) error {
	if err != nil {
		return err
	}
	if status == pb.ResponseStatus_Error {
		return errors.New(message)
	}
	return nil
}

func approveHost(name string, port int, challenge pb.HostKeyTrustChallenge) error {
	ctx, cancel := context.WithTimeout(context.Background(), hostTrustTimeout)
	defer cancel()
	if err := tunnelmanager.TrustSSHHostContext(ctx, config.ConfigDirectory(), challenge.Address, challenge.Fingerprint); err != nil {
		return err
	}
	return invokeTunnel(name, port, false)
}

func daemonRequest(timeout time.Duration) (pb.DaemonServiceClient, func(), context.Context, context.CancelFunc, error) {
	client, cleanup, err := lib.CreateDaemonServiceClient()
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("connect to daemon: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return client, cleanup, ctx, cancel, nil
}

type hostTrustError struct {
	name      string
	port      int
	challenge pb.HostKeyTrustChallenge
}

func (e *hostTrustError) Error() string { return "SSH host key requires approval" }
