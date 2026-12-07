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

func loadProfiles() ([]configmanager.Entry, error) {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	defer cancel()
	response, err := client.ListConfigurationsJSON(ctx, &pb.ListConfigurationsJSONRequest{})
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	return mapProfiles(response.GetConfigs()), nil
}

func mapProfiles(configs []*pb.TunnelConfig) []configmanager.Entry {
	entries := make([]configmanager.Entry, 0, len(configs))
	for _, item := range configs {
		entries = append(entries, configmanager.Entry{Name: item.GetName(), Description: item.GetDescription(), Server: item.GetServer(), User: item.GetUser(), KeyFile: item.GetKeyFile(), RemoteHost: item.GetRemoteHost(), RemotePort: int(item.GetRemotePort()), LocalPort: int(item.GetLocalPort())})
	}
	return entries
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

func mapActive(tunnels []*pb.ActiveTunnel) []activeTunnel {
	active := make([]activeTunnel, 0, len(tunnels))
	for _, item := range tunnels {
		active = append(active, activeTunnel{Name: item.GetName(), LocalPort: int(item.GetLocalPort()), Connections: int(item.GetOpenConnections()), BytesSent: item.GetBytesSent(), BytesReceived: item.GetBytesReceived()})
	}
	return active
}

func saveProfile(entry configmanager.Entry, editing bool) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return err
	}
	defer cleanup()
	defer cancel()
	request := &pb.AddOrUpdateConfigurationRequest{Name: entry.Name, Data: profileMessage(entry)}
	return mutateProfile(ctx, client, request, editing)
}

func profileMessage(entry configmanager.Entry) *pb.TunnelConfig {
	return &pb.TunnelConfig{Name: entry.Name, Description: entry.Description, Server: entry.Server, User: entry.User, KeyFile: entry.KeyFile, RemoteHost: entry.RemoteHost, RemotePort: int32(entry.RemotePort), LocalPort: int32(entry.LocalPort)}
}

func mutateProfile(ctx context.Context, client pb.DaemonServiceClient, request *pb.AddOrUpdateConfigurationRequest, editing bool) error {
	response, err := updateProfile(ctx, client, request, editing)
	if err != nil {
		return fmt.Errorf("save profile: %w", err)
	}
	return mutationError(response.GetMessage(), response.GetStatus())
}

func updateProfile(ctx context.Context, client pb.DaemonServiceClient, request *pb.AddOrUpdateConfigurationRequest, editing bool) (*pb.MutationResponse, error) {
	if editing {
		return client.UpdateConfigurationJSON(ctx, request)
	}
	return client.AddConfigurationJSON(ctx, request)
}

func mutationError(message string, status pb.ResponseStatus) error {
	if status == pb.ResponseStatus_Error {
		return errors.New(message)
	}
	return nil
}

func deleteProfile(name string) error {
	client, cleanup, ctx, cancel, err := daemonRequest(config.DashboardRequestTimeout)
	if err != nil {
		return err
	}
	defer cleanup()
	defer cancel()
	response, err := client.DeleteConfigurationJSON(ctx, &pb.DeleteConfigurationRequest{Name: name})
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	return mutationError(response.GetMessage(), response.GetStatus())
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
