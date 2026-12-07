// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

type tunnelService struct {
	manager TunnelManager
	app     application.TunnelApplication
}

// NewTunnelService preserves the legacy Go API while delegating all use cases to the application layer.
func NewTunnelService(manager TunnelManager, configs configmanager.ConfigManager, configDir string) TunnelService {
	service, err := NewTunnelServiceWithError(manager, configs, configDir)
	if err != nil {
		panic(err)
	}
	return service
}

// NewTunnelServiceWithError creates the compatibility service and returns state-store setup errors.
func NewTunnelServiceWithError(manager TunnelManager, configs configmanager.ConfigManager, configDir string) (TunnelService, error) {
	state, err := NewActiveTunnelFileStore(configDir)
	if err != nil {
		return nil, err
	}
	app := application.NewTunnelApplication(configmanager.NewProfileRepository(configs), NewTunnelRuntime(manager), state, nil)
	return &tunnelService{manager: manager, app: app}, nil
}

func (s *tunnelService) StartTunnel(ctx context.Context, name string, port int32) (string, error) {
	return s.app.StartTunnel(ctx, name, port)
}
func (s *tunnelService) StopTunnel(ctx context.Context, name string, port int32) (string, error) {
	return s.app.StopTunnel(ctx, name, port)
}
func (s *tunnelService) ListActiveTunnels(ctx context.Context) ([]ActiveTunnel, error) {
	return s.app.ListActiveTunnels(ctx)
}
func (s *tunnelService) RestoreTunnels(ctx context.Context) error { return s.app.RestoreTunnels(ctx) }
func (s *tunnelService) PersistTunnels() error                    { return s.app.PersistTunnels(context.Background()) }
func (s *tunnelService) GetManager() TunnelManager                { return s.manager }
func (s *tunnelService) Shutdown()                                { s.app.Shutdown() }
func (s *tunnelService) ListProfiles(ctx context.Context) ([]domain.Profile, error) {
	return s.app.ListProfiles(ctx)
}
func (s *tunnelService) GetProfile(ctx context.Context, name string) (domain.Profile, error) {
	return s.app.GetProfile(ctx, name)
}
func (s *tunnelService) AddProfile(ctx context.Context, profile domain.Profile) error {
	return s.app.AddProfile(ctx, profile)
}
func (s *tunnelService) UpdateProfile(ctx context.Context, profile domain.Profile) error {
	return s.app.UpdateProfile(ctx, profile)
}
func (s *tunnelService) DeleteProfile(ctx context.Context, name string) error {
	return s.app.DeleteProfile(ctx, name)
}

func collectStartResult(results <-chan string, failures <-chan error) (string, error) {
	var output strings.Builder
	var startErr error
	for results != nil || failures != nil {
		collectStartMessage(&output, &startErr, &results, &failures)
	}
	return output.String(), startErr
}

func collectStartMessage(output *strings.Builder, startErr *error, results *<-chan string, failures *<-chan error) {
	select {
	case result, ok := <-*results:
		if ok {
			output.WriteString(result + "\n")
		} else {
			*results = nil
		}
	case err, ok := <-*failures:
		if ok && err != nil {
			*startErr = err
		} else if !ok {
			*failures = nil
		}
	}
}
