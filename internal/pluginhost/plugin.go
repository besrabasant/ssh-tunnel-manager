// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"context"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

type externalPlugin struct {
	id     string
	client *pluginapi.Client
}

func (plugin *externalPlugin) PluginID() string { return plugin.id }

func (plugin *externalPlugin) TunnelHooks() application.TunnelHooks {
	return application.TunnelHooks{
		BeforeStart: plugin.beforeStart,
		AfterStart:  plugin.afterStart,
		BeforeStop:  plugin.beforeStop,
		AfterStop:   plugin.afterStop,
		OnFailure:   plugin.onFailure,
	}
}

func (plugin *externalPlugin) beforeStart(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookBeforeStart, session, nil)
}

func (plugin *externalPlugin) afterStart(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookAfterStart, session, nil)
}

func (plugin *externalPlugin) beforeStop(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookBeforeStop, session, nil)
}

func (plugin *externalPlugin) afterStop(ctx context.Context, session *application.TunnelSession, cause error) error {
	return plugin.invoke(ctx, pluginapi.HookAfterStop, session, cause)
}

func (plugin *externalPlugin) onFailure(ctx context.Context, session *application.TunnelSession, cause error) {
	_ = plugin.invoke(ctx, pluginapi.HookFailure, session, cause)
}

// ConnectionStatuses requests active connection details through the plugin status hook.
func (plugin *externalPlugin) ConnectionStatuses(ctx context.Context) ([]application.TunnelConnectionStatus, error) {
	connections, err := plugin.client.ConnectionStatuses(ctx)
	if err != nil {
		return nil, err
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
	return application.TunnelConnectionStatus{
		ProfileName: connection.ProfileName, ContextName: connection.ContextName,
		Namespace: connection.Namespace, ResourceKind: string(connection.ResourceKind),
		ResourceName: connection.ResourceName, Address: connection.Address,
		LocalPort: connection.LocalPort, RemotePort: connection.RemotePort,
		State: application.TunnelConnectionState(connection.State),
	}
}

func (plugin *externalPlugin) invoke(ctx context.Context, hook pluginapi.Hook, session *application.TunnelSession, cause error) error {
	return plugin.client.HandleHook(ctx, pluginapi.HookRequest{Hook: hook, Session: pluginSession(session), Cause: errorText(cause)})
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

func (plugin *externalPlugin) Close() error { return plugin.client.Close() }
