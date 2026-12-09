// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

// externalPlugin supervises one installed plugin process and replays its active sessions.
type externalPlugin struct {
	id          string
	executable  string
	configDir   string
	environment []string
	loadErr     error
	mu          sync.Mutex // mu protects the child process and retry state.
	gateOnce    sync.Once  // gateOnce initializes the context-aware operation gate.
	gate        chan struct{}
	client      *pluginapi.Client
	sessions    map[string]pluginapi.TunnelSession
	retryAt     time.Time
	retryDelay  time.Duration
	lastErr     error
	reconciled  map[string]struct{} // profiles restored in the current child process.
}

const (
	// pluginRetryInitial bounds the first retry delay after a process failure.
	pluginRetryInitial = time.Second
	// pluginRetryMaximum caps repeated process-start retries.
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
	if err := plugin.acquire(ctx); err != nil {
		return err
	}
	defer plugin.release()
	err := plugin.invokeLocked(ctx, pluginapi.HookAfterStart, session, nil)
	if err == nil {
		plugin.sessions[session.Profile.Name] = pluginSession(session)
		plugin.reconciled[session.Profile.Name] = struct{}{}
	}
	return err
}

func (plugin *externalPlugin) beforeStop(ctx context.Context, session *application.TunnelSession) error {
	return plugin.invoke(ctx, pluginapi.HookBeforeStop, session, nil)
}

func (plugin *externalPlugin) afterStop(ctx context.Context, session *application.TunnelSession, cause error) error {
	if err := plugin.acquire(ctx); err != nil {
		return err
	}
	defer plugin.release()
	err := plugin.invokeLocked(ctx, pluginapi.HookAfterStop, session, cause)
	delete(plugin.sessions, session.Profile.Name)
	delete(plugin.reconciled, session.Profile.Name)
	return err
}

func (plugin *externalPlugin) onFailure(ctx context.Context, session *application.TunnelSession, cause error) {
	if err := plugin.invoke(ctx, pluginapi.HookFailure, session, cause); err != nil {
		log.Printf("plugin %q failure hook: %v", plugin.id, err)
	}
}

// ConnectionStatuses requests active connection details through the plugin status hook.
func (plugin *externalPlugin) ConnectionStatuses(ctx context.Context) ([]application.TunnelConnectionStatus, error) {
	if err := plugin.acquire(ctx); err != nil {
		return nil, err
	}
	defer plugin.release()
	client, err := plugin.ensureClient(ctx)
	if err != nil {
		return nil, err
	}
	connections, err := client.ConnectionStatuses(ctx)
	if err != nil {
		if !shouldKeepClient(err) {
			plugin.discardClient()
			plugin.rememberFailure(err)
		}
		return nil, err
	}
	return mapConnectionStatuses(connections), nil
}

func (plugin *externalPlugin) invoke(ctx context.Context, hook pluginapi.Hook, session *application.TunnelSession, cause error) error {
	if err := plugin.acquire(ctx); err != nil {
		return err
	}
	defer plugin.release()
	return plugin.invokeLocked(ctx, hook, session, cause)
}

func (plugin *externalPlugin) invokeLocked(ctx context.Context, hook pluginapi.Hook, session *application.TunnelSession, cause error) error {
	client, err := plugin.ensureClient(ctx)
	if err != nil {
		return err
	}
	err = client.HandleHook(ctx, pluginapi.HookRequest{Hook: hook, Session: pluginSession(session), Cause: errorText(cause)})
	if err != nil && !shouldKeepClient(err) {
		plugin.discardClient()
		plugin.rememberFailure(err)
	}
	return err
}

// acquire serializes plugin operations without ignoring caller cancellation.
func (plugin *externalPlugin) acquire(ctx context.Context) error {
	plugin.gateOnce.Do(func() { plugin.gate = make(chan struct{}, 1) })
	select {
	case plugin.gate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// release allows the next lifecycle or status operation to proceed.
func (plugin *externalPlugin) release() { <-plugin.gate }

// shouldKeepClient preserves processes after hook errors and cooperative cancellation.
func shouldKeepClient(err error) bool {
	var hookErr *pluginapi.HookError
	return errors.As(err, &hookErr) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// pluginSession copies the tunnel fields exposed by the plugin protocol.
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
	client := plugin.client
	plugin.client = nil
	plugin.mu.Unlock()
	if client == nil {
		return nil
	}
	return client.Close()
}

// Running reports whether the external plugin process is alive.
func (plugin *externalPlugin) Running() bool {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
	return plugin.loadErr == nil && plugin.client != nil && plugin.client.Running()
}
