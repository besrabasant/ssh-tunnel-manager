// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	pluginShutdownTimeout = 10 * time.Second
	pluginStatusTimeout   = 2 * time.Second
)

// TunnelHooks lets a plugin participate in managed tunnel lifecycle events.
type TunnelHooks struct {
	// BeforeStart runs before the SSH runtime starts a profile.
	BeforeStart func(context.Context, *TunnelSession) error
	// AfterStart runs after the SSH runtime registers the active tunnel.
	AfterStart func(context.Context, *TunnelSession) error
	// BeforeStop runs before the SSH runtime stops a profile.
	BeforeStop func(context.Context, *TunnelSession) error
	// AfterStop runs after the SSH runtime has stopped a profile.
	AfterStop func(context.Context, *TunnelSession, error) error
	// OnFailure receives a rolled-back start or a stop attempt that left the tunnel active.
	OnFailure func(context.Context, *TunnelSession, error)
}

// TunnelPlugin registers hooks that extend a tunnel's lifecycle.
type TunnelPlugin interface {
	PluginID() string
	TunnelHooks() TunnelHooks
}

// TunnelPluginStatus describes a plugin registered with the daemon.
type TunnelPluginStatus struct {
	// ID is the plugin identifier from its installation directory.
	ID string
	// Running reports whether the plugin process remains alive.
	Running bool
	// Connections contains details reported through the status hook.
	Connections []TunnelConnectionStatus
	// DetailsError reports why active connection details could not be read.
	DetailsError string
}

// TunnelConnectionState describes the lifecycle state of one plugin-managed connection.
type TunnelConnectionState string

// Stable states for plugin-managed connections.
const (
	TunnelConnectionStarting TunnelConnectionState = "starting"
	TunnelConnectionRunning  TunnelConnectionState = "running"
	TunnelConnectionStopped  TunnelConnectionState = "stopped"
)

// TunnelConnectionStatus describes one plugin-managed local-to-remote port forward.
type TunnelConnectionStatus struct {
	ProfileName  string                // ProfileName identifies the associated SSH profile.
	ContextName  string                // ContextName identifies the kubeconfig context.
	Namespace    string                // Namespace identifies the Kubernetes namespace.
	ResourceKind string                // ResourceKind identifies the forward target kind.
	ResourceName string                // ResourceName identifies the configured target.
	Address      string                // Address is the local listener bind address.
	LocalPort    string                // LocalPort is the listener port on this host.
	RemotePort   string                // RemotePort is the Kubernetes target port.
	State        TunnelConnectionState // State describes whether the forward workers are active.
}

// TunnelConnectionStatusProvider optionally reports connection details for a plugin.
type TunnelConnectionStatusProvider interface {
	ConnectionStatuses(context.Context) ([]TunnelConnectionStatus, error)
}

type registeredTunnelPlugin struct {
	id     string
	hooks  TunnelHooks
	plugin TunnelPlugin
}

// TunnelPluginRegistry holds plugins wired into the daemon at startup.
type TunnelPluginRegistry struct {
	plugins []registeredTunnelPlugin
	ids     map[string]struct{}
}

// NewTunnelPluginRegistry creates a registry and validates plugin identifiers.
func NewTunnelPluginRegistry(plugins ...TunnelPlugin) (*TunnelPluginRegistry, error) {
	registry := &TunnelPluginRegistry{ids: make(map[string]struct{}, len(plugins))}
	for _, plugin := range plugins {
		if err := registry.Register(plugin); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

// Register adds a plugin once before the registry is passed to the application.
func (registry *TunnelPluginRegistry) Register(plugin TunnelPlugin) error {
	if plugin == nil || strings.TrimSpace(plugin.PluginID()) == "" {
		return fmt.Errorf("tunnel plugin must have a non-empty ID")
	}
	id := plugin.PluginID()
	if _, exists := registry.ids[id]; exists {
		return fmt.Errorf("tunnel plugin %q is already registered", id)
	}
	registry.ids[id] = struct{}{}
	registry.plugins = append(registry.plugins, registeredTunnelPlugin{id: id, hooks: plugin.TunnelHooks(), plugin: plugin})
	return nil
}

// Close stops registered external plugin processes in reverse registration order.
func (registry *TunnelPluginRegistry) Close() error {
	if registry == nil {
		return nil
	}
	var closeErr error
	for index := len(registry.plugins) - 1; index >= 0; index-- {
		if closer, ok := registry.plugins[index].plugin.(interface{ Close() error }); ok {
			closeErr = errors.Join(closeErr, wrapPluginHook(registry.plugins[index].id, "close", closer.Close()))
		}
	}
	return closeErr
}

func (registry *TunnelPluginRegistry) snapshot() []registeredTunnelPlugin {
	if registry == nil {
		return nil
	}
	return append([]registeredTunnelPlugin(nil), registry.plugins...)
}

// Statuses returns registered plugin identities and their process state.
func (registry *TunnelPluginRegistry) Statuses(ctx context.Context) ([]TunnelPluginStatus, error) {
	plugins := registry.snapshot()
	statuses := make([]TunnelPluginStatus, 0, len(plugins))
	for _, registered := range plugins {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		statuses = append(statuses, pluginStatus(ctx, registered))
	}
	return statuses, ctx.Err()
}

func pluginStatus(ctx context.Context, registered registeredTunnelPlugin) TunnelPluginStatus {
	status := TunnelPluginStatus{ID: registered.id, Running: true}
	if process, ok := registered.plugin.(interface{ Running() bool }); ok {
		status.Running = process.Running()
	}
	status.readConnections(ctx, registered.plugin)
	if process, ok := registered.plugin.(interface{ Running() bool }); ok {
		status.Running = process.Running()
	}
	return status
}

// readConnections queries optional status providers without blocking dashboard requests indefinitely.
func (status *TunnelPluginStatus) readConnections(ctx context.Context, plugin TunnelPlugin) {
	provider, ok := plugin.(TunnelConnectionStatusProvider)
	if !ok {
		return
	}
	statusCtx, cancel := context.WithTimeout(ctx, pluginStatusTimeout)
	defer cancel()
	connections, err := provider.ConnectionStatuses(statusCtx)
	status.Connections = connections
	if err != nil {
		status.DetailsError = err.Error()
	}
}
