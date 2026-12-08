// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

func (s *Service) beforeTunnelStart(ctx context.Context, session *TunnelSession) error {
	for _, plugin := range s.plugins.snapshot() {
		if hook := plugin.hooks.BeforeStart; hook != nil {
			if err := hook(ctx, session); err != nil {
				return fmt.Errorf("plugin %q before tunnel start: %w", plugin.id, err)
			}
		}
	}
	return nil
}

func (s *Service) afterTunnelStart(ctx context.Context, session *TunnelSession) error {
	for _, plugin := range s.plugins.snapshot() {
		if hook := plugin.hooks.AfterStart; hook != nil {
			if err := hook(ctx, session); err != nil {
				return fmt.Errorf("plugin %q after tunnel start: %w", plugin.id, err)
			}
		}
	}
	return nil
}

func (s *Service) beforeTunnelStop(ctx context.Context, session *TunnelSession) error {
	if session == nil {
		return nil
	}
	var hookErr error
	for _, plugin := range s.plugins.snapshot() {
		if hook := plugin.hooks.BeforeStop; hook != nil {
			hookErr = errors.Join(hookErr, wrapPluginHook(plugin.id, "before tunnel stop", hook(ctx, session)))
		}
	}
	return hookErr
}

func (s *Service) afterTunnelStop(ctx context.Context, session *TunnelSession, stopErr error) error {
	if session == nil {
		return nil
	}
	var hookErr error
	plugins := s.plugins.snapshot()
	for index := len(plugins) - 1; index >= 0; index-- {
		plugin := plugins[index]
		if hook := plugin.hooks.AfterStop; hook != nil {
			hookErr = errors.Join(hookErr, wrapPluginHook(plugin.id, "after tunnel stop", hook(ctx, session, stopErr)))
		}
	}
	return hookErr
}

func (s *Service) failTunnelHooks(ctx context.Context, session *TunnelSession, cause error) error {
	if session == nil {
		return nil
	}
	plugins := s.plugins.snapshot()
	for index := len(plugins) - 1; index >= 0; index-- {
		plugin := plugins[index]
		if hook := plugin.hooks.OnFailure; hook != nil {
			hook(ctx, session, cause)
		}
	}
	return nil
}

func wrapPluginHook(pluginID, phase string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("plugin %q %s: %w", pluginID, phase, err)
}

func (s *Service) rememberHookSession(name string, session *TunnelSession) {
	s.sessionMu.Lock()
	s.hookSessions[name] = session
	s.sessionMu.Unlock()
}

func (s *Service) hookSession(name string) *TunnelSession {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	return s.hookSessions[name]
}

func (s *Service) forgetHookSession(name string) {
	s.sessionMu.Lock()
	delete(s.hookSessions, name)
	s.sessionMu.Unlock()
}

func (s *Service) activeTunnelForProfile(ctx context.Context, name string) (domain.ActiveTunnel, error) {
	active, err := s.runtime.ListActive(ctx)
	if err != nil {
		return domain.ActiveTunnel{}, err
	}
	return findActiveTunnel(active, name)
}

func findActiveTunnel(active []domain.ActiveTunnel, name string) (domain.ActiveTunnel, error) {
	for _, tunnel := range active {
		if tunnel.ConfigName == name {
			return tunnel, nil
		}
	}
	return domain.ActiveTunnel{}, fmt.Errorf("started tunnel %q was not registered by its runtime", name)
}

func (s *Service) rollbackTunnelStart(ctx context.Context, session *TunnelSession, cause error) error {
	closeErr := session.Close(ctx)
	return errors.Join(cause, closeErr, s.failTunnelHooks(ctx, session, cause))
}

func (s *Service) closeAllTunnelHooks() error {
	ctx, cancel := context.WithTimeout(context.Background(), pluginShutdownTimeout)
	defer cancel()
	s.sessionMu.Lock()
	sessions := s.hookSessions
	s.hookSessions = make(map[string]*TunnelSession)
	s.sessionMu.Unlock()
	var allErr error
	for name, session := range sessions {
		beforeErr := s.beforeTunnelStop(ctx, session)
		resourceErr := session.Close(ctx)
		afterErr := s.afterTunnelStop(ctx, session, errors.Join(beforeErr, resourceErr))
		if err := errors.Join(beforeErr, resourceErr, afterErr); err != nil {
			allErr = errors.Join(allErr, fmt.Errorf("close plugin hooks for tunnel %q: %w", name, err))
		}
	}
	return allErr
}
