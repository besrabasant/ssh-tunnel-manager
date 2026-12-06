// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

type runtimeAdapter struct {
	manager TunnelManager
}

// NewTunnelRuntime adapts the SSH connection manager to the application port.
func NewTunnelRuntime(manager TunnelManager) application.TunnelRuntime {
	return &runtimeAdapter{manager: manager}
}

func (a *runtimeAdapter) Start(ctx context.Context, profile domain.Profile, port int) (string, error) {
	results, failures := a.manager.CreateResultChannels()
	go a.manager.StartTunneling(ctx, profile, port, results, failures)
	output, err := collectStartResult(results, failures)
	if err != nil {
		return output, fmt.Errorf("failed to start tunnel: %w", err)
	}
	return output, nil
}

func (a *runtimeAdapter) Stop(ctx context.Context, name string, port int32) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	actualPort, connection := findConnection(a.manager.GetConnections(), name, port)
	if connection == nil {
		return missingConnection(name, port), false, application.ErrTunnelStateChanged
	}
	output := fmt.Sprintf("\nClosing existing connection on port %d for %s\n", actualPort, connection.Config.Name)
	if !a.manager.StopConnection(actualPort, connection.Config.Name) {
		return "", false, application.ErrTunnelStateChanged
	}
	return output, true, nil
}

func (a *runtimeAdapter) ListActive(ctx context.Context) ([]domain.ActiveTunnel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return activeTunnelValues(a.manager.GetConnections()), nil
}

func (a *runtimeAdapter) Shutdown() { a.manager.Shutdown() }
