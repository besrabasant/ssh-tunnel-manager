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

const pluginShutdownTimeout = 10 * time.Second

// TunnelHooks lets a plugin participate in managed tunnel lifecycle events.
type TunnelHooks struct {
	BeforeStart func(context.Context, *TunnelSession) error
	AfterStart  func(context.Context, *TunnelSession) error
	BeforeStop  func(context.Context, *TunnelSession) error
	AfterStop   func(context.Context, *TunnelSession, error) error
	OnFailure   func(context.Context, *TunnelSession, error)
}

// TunnelPlugin registers hooks that extend a tunnel's lifecycle.
type TunnelPlugin interface {
	PluginID() string
	TunnelHooks() TunnelHooks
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
