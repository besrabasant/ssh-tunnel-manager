// SPDX-License-Identifier: MIT
// Version: 1.0.0

package main

import (
	"context"
	"errors"

	"github.com/besrabasant/ssh-tunnel-manager/daemon/tasks"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	rpc.UnimplementedDaemonServiceServer
	service application.TunnelApplication
}

func (s *server) RegisterTunnelService(service application.TunnelApplication) {
	s.service = service
}

func (s *server) ListConfigurations(ctx context.Context, req *rpc.ListConfigurationsRequest) (*rpc.ListConfigurationsResponse, error) {
	return tasks.ListConfigurationTask(ctx, req, s.service)
}

func (s *server) ListConfigurationsJSON(ctx context.Context, req *rpc.ListConfigurationsJSONRequest) (*rpc.ListConfigurationsJSONResponse, error) {
	return tasks.ListConfigurationsJSONTask(ctx, req, s.service)
}

func (s *server) FetchConfiguration(ctx context.Context, req *rpc.FetchConfigurationRequest) (*rpc.FetchConfigurationResponse, error) {
	return tasks.FetchTunnelConfigTask(ctx, req, s.service)
}

func (s *server) UpdateConfiguration(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest) (*rpc.AddOrUpdateConfigurationResponse, error) {
	return tasks.UpdateConfiguration(ctx, req, s.service)
}

func (s *server) UpdateConfigurationJSON(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest) (*rpc.MutationResponse, error) {
	return tasks.UpdateConfigurationJSON(ctx, req, s.service)
}

func (s *server) AddConfiguration(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest) (*rpc.AddOrUpdateConfigurationResponse, error) {
	return tasks.AddConfiguration(ctx, req, s.service)
}

func (s *server) AddConfigurationJSON(ctx context.Context, req *rpc.AddOrUpdateConfigurationRequest) (*rpc.MutationResponse, error) {
	return tasks.AddConfigurationJSON(ctx, req, s.service)
}

func (s *server) DeleteConfiguration(ctx context.Context, req *rpc.DeleteConfigurationRequest) (*rpc.DeleteConfigurationResponse, error) {
	return tasks.DeleteTunnelConfigTask(ctx, req, s.service)
}

func (s *server) DeleteConfigurationJSON(ctx context.Context, req *rpc.DeleteConfigurationRequest) (*rpc.MutationResponse, error) {
	return tasks.DeleteConfigurationJSON(ctx, req, s.service)
}

// Tunneling
func (s *server) StartTunnel(ctx context.Context, req *rpc.StartTunnelRequest) (*rpc.StartTunnelResponse, error) {
	response, err := tasks.StartTunnelTask(ctx, req, s.service)
	if err != nil {
		return nil, startTunnelError(err)
	}
	return response, nil
}

func startTunnelError(err error) error {
	var untrusted *tunnelmanager.UntrustedHostKeyError
	if !errors.As(err, &untrusted) {
		return err
	}
	return hostKeyTrustStatus(err, untrusted)
}

func hostKeyTrustStatus(err error, untrusted *tunnelmanager.UntrustedHostKeyError) error {
	metadata := map[string]string{
		rpc.HostKeyAddressMetadata:            untrusted.Address,
		rpc.HostKeyFingerprintMetadata:        untrusted.PresentedFingerprint,
		rpc.HostKeyTrustedFingerprintMetadata: untrusted.TrustedFingerprint,
	}
	statusError, detailsErr := status.New(codes.FailedPrecondition, err.Error()).WithDetails(&errdetails.ErrorInfo{
		Reason: rpc.HostKeyUntrustedReason, Domain: rpc.HostKeyErrorDomain, Metadata: metadata,
	})
	if detailsErr != nil {
		return err
	}
	return statusError.Err()
}

func (s *server) KillTunnel(ctx context.Context, req *rpc.KillTunnelRequest) (*rpc.KillTunnelResponse, error) {
	return tasks.KillTunnelTask(ctx, req, s.service)
}

func (s *server) ListActiveTunnels(ctx context.Context, req *rpc.ListActiveTunnelsRequest) (*rpc.ListActiveTunnelsResponse, error) {
	return tasks.ListActiveTunnelsTask(ctx, req, s.service)
}

func (s *server) ListActiveTunnelsJSON(ctx context.Context, req *rpc.ListActiveTunnelsJSONRequest) (*rpc.ListActiveTunnelsJSONResponse, error) {
	return tasks.ListActiveTunnelsJSONTask(ctx, req, s.service)
}

func (s *server) ListPlugins(ctx context.Context, _ *rpc.ListPluginsRequest) (*rpc.ListPluginsResponse, error) {
	plugins, err := s.service.ListTunnelPlugins(ctx)
	if err != nil {
		return nil, err
	}
	response := &rpc.ListPluginsResponse{Plugins: make([]*rpc.PluginInfo, 0, len(plugins))}
	for _, plugin := range plugins {
		response.Plugins = append(response.Plugins, mapPluginStatus(plugin))
	}
	return response, nil
}

// mapPluginStatus adapts a registry status for the dashboard RPC response.
func mapPluginStatus(plugin application.TunnelPluginStatus) *rpc.PluginInfo {
	info := &rpc.PluginInfo{Id: plugin.ID, Running: plugin.Running, DetailsError: plugin.DetailsError}
	for _, connection := range plugin.Connections {
		info.Connections = append(info.Connections, mapPluginConnection(connection))
	}
	return info
}

// mapPluginConnection converts one connection status to its protobuf representation.
func mapPluginConnection(connection application.TunnelConnectionStatus) *rpc.PluginConnection {
	return &rpc.PluginConnection{
		ProfileName: connection.ProfileName, ContextName: connection.ContextName,
		Namespace: connection.Namespace, ResourceKind: connection.ResourceKind,
		ResourceName: connection.ResourceName, Address: connection.Address,
		LocalPort: connection.LocalPort, RemotePort: connection.RemotePort,
		State: string(connection.State),
	}
}
