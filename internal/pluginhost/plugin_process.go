// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"context"
	"sort"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

// discardClient terminates the process and clears per-process reconciliation state.
func (plugin *externalPlugin) discardClient() {
	plugin.reconciled = make(map[string]struct{})
	plugin.mu.Lock()
	client := plugin.client
	plugin.client = nil
	plugin.mu.Unlock()
	if client != nil {
		_ = client.Close()
	}
}

func (plugin *externalPlugin) ensureClient(ctx context.Context) (*pluginapi.Client, error) {
	if plugin.loadErr != nil {
		return nil, plugin.loadErr
	}
	plugin.mu.Lock()
	client, retryAt, lastErr := plugin.client, plugin.retryAt, plugin.lastErr
	plugin.mu.Unlock()
	if client != nil && client.Running() {
		return plugin.reconcileExisting(ctx, client)
	}
	if time.Now().Before(retryAt) {
		return nil, lastErr
	}
	return plugin.startClient(ctx)
}

// startClient launches the process, then restores active sessions before use.
func (plugin *externalPlugin) startClient(ctx context.Context) (*pluginapi.Client, error) {
	plugin.discardClient()
	client, err := pluginapi.NewClientContext(ctx, plugin.executable, plugin.configDir, plugin.environment)
	if err != nil {
		return nil, plugin.rememberFailure(err)
	}
	plugin.mu.Lock()
	plugin.client = client
	plugin.mu.Unlock()
	plugin.reconciled = make(map[string]struct{}, len(plugin.sessions))
	if err := plugin.reconcile(ctx, client); err != nil {
		return plugin.reconcileFailure(err)
	}
	plugin.mu.Lock()
	plugin.retryAt = time.Time{}
	plugin.retryDelay = 0
	plugin.lastErr = nil
	plugin.mu.Unlock()
	return client, nil
}

// reconcileFailure retains the process for hook errors and restarts after transport failures.
func (plugin *externalPlugin) reconcileFailure(err error) (*pluginapi.Client, error) {
	if shouldKeepClient(err) {
		return nil, err
	}
	plugin.discardClient()
	return nil, plugin.rememberFailure(err)
}

// reconcileExisting retries incomplete active-session restoration on a running process.
func (plugin *externalPlugin) reconcileExisting(ctx context.Context, client *pluginapi.Client) (*pluginapi.Client, error) {
	if err := plugin.reconcile(ctx, client); err != nil {
		return plugin.reconcileFailure(err)
	}
	return client, nil
}

func (plugin *externalPlugin) rememberFailure(err error) error {
	plugin.mu.Lock()
	defer plugin.mu.Unlock()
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

// reconcile replays sessions not yet restored in the current plugin process.
func (plugin *externalPlugin) reconcile(ctx context.Context, client *pluginapi.Client) error {
	profiles := make([]string, 0, len(plugin.sessions))
	for profile := range plugin.sessions {
		profiles = append(profiles, profile)
	}
	sort.Strings(profiles)
	for _, profile := range profiles {
		if _, done := plugin.reconciled[profile]; done {
			continue
		}
		session := plugin.sessions[profile]
		if err := client.HandleHook(ctx, pluginapi.HookRequest{Hook: pluginapi.HookAfterStart, Session: session}); err != nil {
			return err
		}
		plugin.reconciled[profile] = struct{}{}
	}
	return nil
}
