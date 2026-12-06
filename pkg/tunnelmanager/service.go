// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

type tunnelService struct {
	manager   TunnelManager
	cfgMgr    configmanager.ConfigManager
	configDir string
}

func NewTunnelService(manager TunnelManager, cfgMgr configmanager.ConfigManager, configDir string) TunnelService {
	return &tunnelService{
		manager:   manager,
		cfgMgr:    cfgMgr,
		configDir: configDir,
	}
}

func (s *tunnelService) StartTunnel(ctx context.Context, configName string, localPort int32) (string, error) {
	cfg, err := s.cfgMgr.GetConfiguration(configName)
	if err != nil {
		return "", fmt.Errorf("couldn't get configuration %q: %v", configName, err)
	}
	actualPort := configuredPort(localPort, cfg.LocalPort)
	if s.portIsActive(actualPort) {
		return portConflictMessage(actualPort), nil
	}
	if port, active := s.configurationIsActive(configName); active {
		return configurationConflictMessage(configName, port), nil
	}
	return s.startTunnel(ctx, cfg, actualPort)
}

// configurationIsActive finds the existing listener for a saved profile.
func (s *tunnelService) configurationIsActive(name string) (int, bool) {
	for port, connection := range s.manager.GetConnections() {
		if connection.Config.Name == name {
			return port, true
		}
	}
	return 0, false
}

func configuredPort(requested int32, saved int) int32 {
	if requested == -1 {
		return int32(saved)
	}
	return requested
}

func (s *tunnelService) portIsActive(port int32) bool {
	if port == 0 {
		return false
	}
	_, exists := s.manager.GetConnections()[int(port)]
	return exists
}

func portConflictMessage(port int32) string {
	return fmt.Sprintf("\nCannot start tunnel as connection is already open on port %d\n", port)
}

// configurationConflictMessage describes an already-running profile.
func configurationConflictMessage(name string, port int) string {
	return fmt.Sprintf("\nCannot start tunnel: configuration %q is already active on port %d\n", name, port)
}

func (s *tunnelService) startTunnel(ctx context.Context, cfg configmanager.Entry, port int32) (string, error) {
	resultChan, errChan := s.manager.CreateResultChannels()
	go s.manager.StartTunneling(ctx, cfg, int(port), resultChan, errChan)
	output, startErr := collectStartResult(resultChan, errChan)
	if startErr != nil {
		return output, fmt.Errorf("failed to start tunnel: %w", startErr)
	}
	if err := s.PersistTunnels(); err != nil {
		return output, fmt.Errorf("persist active tunnels: %w", err)
	}
	return output, nil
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

func (s *tunnelService) StopTunnel(ctx context.Context, configName string, localPort int32) (string, error) {
	connPort, connInfo := s.findConnection(configName, localPort)
	if connInfo == nil {
		if configName != "" {
			return fmt.Sprintf("Did not find any connection for configuration %s", configName), nil
		}
		return fmt.Sprintf("Did not find any connection on port %d", localPort), nil
	}

	output := fmt.Sprintf("\nClosing existing connection on port %d for %s\n", connPort, connInfo.Config.Name)
	if !s.manager.StopConnection(connPort, connInfo.Config.Name) {
		return "", fmt.Errorf("tunnel on port %d changed while stopping", connPort)
	}
	if err := s.PersistTunnels(); err != nil {
		return output, fmt.Errorf("persist active tunnels: %w", err)
	}
	return output, nil
}

func (s *tunnelService) findConnection(name string, localPort int32) (int, *ConnectionInfo) {
	connections := s.manager.GetConnections()
	if name == "" {
		port := int(localPort)
		return port, connections[port]
	}
	for port, connection := range connections {
		if connection.Config.Name == name {
			return port, connection
		}
	}
	return 0, nil
}

func (s *tunnelService) ListActiveTunnels(ctx context.Context) ([]ActiveTunnel, error) {
	tunnels := make([]ActiveTunnel, 0)
	for port, ci := range s.manager.GetConnections() {
		tunnels = append(tunnels, ActiveTunnel{
			ConfigName: ci.Config.Name,
			LocalPort:  port,
			LocalAddr:  ci.LocalAddr,
			RemoteAddr: ci.RemoteAddr,
			Server:     ci.Config.Server,
			User:       ci.Config.User,
		})
	}
	return tunnels, nil
}

func (s *tunnelService) RestoreTunnels(ctx context.Context) error {
	configdir, err := utils.ResolveDir(s.configDir)
	if err != nil {
		return err
	}
	activeFile := filepath.Join(configdir, config.ActiveTunnelsFile)
	tunnels, err := LoadActiveTunnels(activeFile)
	if err != nil {
		return err
	}
	s.restoreTunnels(ctx, tunnels)
	return nil
}

func (s *tunnelService) restoreTunnels(ctx context.Context, tunnels []ActiveTunnel) {
	for _, tunnel := range tunnels {
		go s.restoreTunnel(ctx, tunnel)
	}
}

func (s *tunnelService) restoreTunnel(ctx context.Context, tunnel ActiveTunnel) {
	if _, err := s.StartTunnel(ctx, tunnel.ConfigName, int32(tunnel.LocalPort)); err != nil {
		fmt.Printf("failed to restore tunnel %q: %v\n", tunnel.ConfigName, err)
	}
}

func (s *tunnelService) PersistTunnels() error {
	configdir, err := utils.ResolveDir(s.configDir)
	if err != nil {
		return err
	}
	return s.manager.SaveActiveTunnels(filepath.Join(configdir, config.ActiveTunnelsFile))
}
func (s *tunnelService) GetManager() TunnelManager {
	return s.manager
}
