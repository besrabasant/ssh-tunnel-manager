// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"context"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

type externalPlugin struct {
	id          string
	executable  string
	configDir   string
	environment []string
	loadErr     error
	mu          sync.Mutex
	client      *pluginapi.Client
	sessions    map[string]pluginapi.TunnelSession
	retryAt     time.Time
	retryDelay  time.Duration
	lastErr     error
}

const (
	pluginRetryInitial = time.Second
	pluginRetryMaximum = time.Minute
)

func (plugin *externalPlugin) PluginID() string { return plugin.id }

func (plugin *externalPlugin) TunnelHooks() application.TunnelHooks {
	return application.TunnelHooks{BeforeStart: plugin.beforeStart, AfterStart: plugin.afterStart,
		BeforeStop: plugin.beforeStop, AfterStop: plugin.afterStop, OnFailure: plugin.onFailure}
}

func (plugin *externalPlugin) beforeStart(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookBeforeStart, session, nil)
}

func (plugin *externalPlugin) afterStart(ctx context.Context, session *application.TunnelSession) error {
	err := plugin.invoke(ctx, pluginapi.HookAfterStart, session, nil)
	if err == nil {
		plugin.mu.Lock()
		plugin.sessions[session.Profile.Name] = pluginSession(session)
		plugin.mu.Unlock()
	}
	return err
}

func (plugin *externalPlugin) beforeStop(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookBeforeStop, session, nil)
}

func (plugin *externalPlugin) afterStop(ctx context.Context, session *application.TunnelSession, cause error) error {
	err := plugin.invoke(ctx, pluginapi.HookAfterStop, session, cause)
	plugin.mu.Lock()
	delete(plugin.sessions, session.Profile.Name)
	plugin.mu.Unlock()
	return err
}

func (plugin *externalPlugin) onFailure(ctx context.Context, session *application.TunnelSession, cause error) {
	if err := plugin.invoke(ctx, pluginapi.HookFailure, session, cause); err != nil {
		log.Printf("plugin %q failure hook: %v", plugin.id, err)
	}
}

// ConnectionStatuses requests active connection details through the plugin status hook.
func (plugin *externalPlugin) ConnectionStatuses(ctx context.Context) ([]application.TunnelConnectionStatus, error) {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
	client, err := plugin.ensureClient(ctx)
	if err != nil {
		return nil, err
	}
	connections, err := client.ConnectionStatuses(ctx)
	if err != nil {
		plugin.discardClient()
		return nil, plugin.rememberFailure(err)
	}
	return mapConnectionStatuses(connections), nil
}

// mapConnectionStatuses adapts plugin SDK connection records to application values.
func mapConnectionStatuses(connections []pluginapi.ConnectionStatus) []application.TunnelConnectionStatus {
	statuses := make([]application.TunnelConnectionStatus, 0, len(connections))
	for _, connection := range connections {
		statuses = append(statuses, mapConnectionStatus(connection))
	}
	return statuses
}

// mapConnectionStatus converts one plugin SDK record to the application status model.
func mapConnectionStatus(connection pluginapi.ConnectionStatus) application.TunnelConnectionStatus {
	return application.TunnelConnectionStatus{ProfileName: connection.ProfileName, ContextName: connection.ContextName,
		Namespace: connection.Namespace, ResourceKind: string(connection.ResourceKind), ResourceName: connection.ResourceName,
		Address: connection.Address, LocalPort: connection.LocalPort, RemotePort: connection.RemotePort,
		State: application.TunnelConnectionState(connection.State)}
}

func (plugin *externalPlugin) invoke(ctx context.Context, hook pluginapi.Hook, session *application.TunnelSession, cause error) error {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
	client, err := plugin.ensureClient(ctx)
	if err != nil {
		return err
	}
	err = client.HandleHook(ctx, pluginapi.HookRequest{Hook: hook, Session: pluginSession(session), Cause: errorText(cause)})
	if err != nil {
		plugin.discardClient()
		plugin.rememberFailure(err)
	}
	return err
}

func (plugin *externalPlugin) discardClient() {
	if plugin.client != nil {
		_ = plugin.client.Close()
		plugin.client = nil
	}
}

func (plugin *externalPlugin) ensureClient(ctx context.Context) (*pluginapi.Client, error) {
	if plugin.loadErr != nil {
		return nil, plugin.loadErr
	}
	if plugin.client != nil && plugin.client.Running() {
		return plugin.client, nil
	}
	if time.Now().Before(plugin.retryAt) {
		return nil, plugin.lastErr
	}
	plugin.discardClient()
	client, err := pluginapi.NewClientContext(ctx, plugin.executable, plugin.configDir, plugin.environment)
	if err != nil {
		return nil, plugin.rememberFailure(err)
	}
	plugin.client = client
	if err := plugin.reconcile(ctx, client); err != nil {
		_ = client.Close()
		plugin.client = nil
		return nil, plugin.rememberFailure(err)
	}
	plugin.retryAt = time.Time{}
	plugin.retryDelay = 0
	plugin.lastErr = nil
	return client, nil
}

func (plugin *externalPlugin) rememberFailure(err error) error {
	plugin.lastErr = err
	if plugin.retryDelay == 0 {
		plugin.retryDelay = pluginRetryInitial
	} else if plugin.retryDelay < pluginRetryMaximum {
		plugin.retryDelay *= 2
		if plugin.retryDelay > pluginRetryMaximum {
			plugin.retryDelay = pluginRetryMaximum
		}
	}
	plugin.retryAt = time.Now().Add(plugin.retryDelay)
	return err
}

func (plugin *externalPlugin) reconcile(ctx context.Context, client *pluginapi.Client) error {
	profiles := make([]string, 0, len(plugin.sessions))
	for profile := range plugin.sessions {
		profiles = append(profiles, profile)
	}
	sort.Strings(profiles)
	for _, profile := range profiles {
		session := plugin.sessions[profile]
		if err := client.HandleHook(ctx, pluginapi.HookRequest{Hook: pluginapi.HookAfterStart, Session: session}); err != nil {
			return err
		}
	}
	return nil
}

func pluginSession(session *application.TunnelSession) pluginapi.TunnelSession {
	return pluginapi.TunnelSession{ProfileName: session.Profile.Name, RequestedLocalPort: session.RequestedLocalPort,
		ActiveLocalPort: session.Active.LocalPort, ActiveAddress: session.Active.LocalAddr}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (plugin *externalPlugin) Close() error {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
	if plugin.client == nil {
		return nil
	}
	err := plugin.client.Close()
	plugin.client = nil
	return err
}

// Running reports whether the external plugin process is alive.
func (plugin *externalPlugin) Running() bool {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
	return plugin.loadErr == nil && plugin.client != nil && plugin.client.Running()
}
