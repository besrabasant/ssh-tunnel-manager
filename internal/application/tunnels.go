// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

const (
	noConnectionByProfile = "Did not find any connection for configuration %s"
	noConnectionByPort    = "Did not find any connection on port %d"
)

// StartTunnel resolves a profile and starts one tunnel while serializing profile changes.
func (s *Service) StartTunnel(ctx context.Context, name string, requestedPort int32) (string, error) {
	if !validRequestedPort(requestedPort) {
		return "", domain.ErrInvalidRequestedPort
	}
	var output string
	err := s.withProfileLock(ctx, name, func() error {
		var startErr error
		output, startErr = s.startTunnel(ctx, name, requestedPort, true)
		return startErr
	})
	return output, err
}

func validRequestedPort(port int32) bool {
	return port == domain.UseSavedLocalPort || port >= domain.AutomaticLocalPort && port <= domain.MaximumPort
}

func (s *Service) startTunnel(ctx context.Context, name string, requestedPort int32, persist bool) (string, error) {
	profile, err := s.GetProfile(ctx, name)
	if err != nil {
		return "", err
	}
	port := configuredPort(requestedPort, profile.LocalPort)
	if activePort, active, err := s.activePort(ctx, port); err != nil || active {
		return portConflictResult(activePort, active), err
	}
	if activePort, active, err := s.activeProfilePort(ctx, name); err != nil || active {
		return profileConflictResult(name, activePort, active), err
	}
	output, err := s.startRuntimeWithPlugins(ctx, profile, int(port))
	if err != nil {
		return output, fmt.Errorf("failed to start tunnel: %w", err)
	}
	if !persist {
		return output, nil
	}
	s.removePendingRestore(name)
	return output, s.PersistTunnels(ctx)
}

func (s *Service) startRuntimeWithPlugins(ctx context.Context, profile domain.Profile, port int) (string, error) {
	if len(s.plugins.snapshot()) == 0 {
		return s.runtime.Start(ctx, profile, port)
	}
	session := newTunnelSession(profile, port)
	if err := s.beforeTunnelStart(ctx, session); err != nil {
		return "", s.rollbackTunnelStart(ctx, session, err)
	}
	return s.startRuntimeAndRunHooks(ctx, session)
}

func (s *Service) startRuntimeAndRunHooks(ctx context.Context, session *TunnelSession) (string, error) {
	output, err := s.runtime.Start(ctx, session.Profile, session.RequestedLocalPort)
	if err != nil {
		return output, s.rollbackTunnelStart(ctx, session, err)
	}
	return s.finishHookedStart(ctx, session, output)
}

func (s *Service) finishHookedStart(ctx context.Context, session *TunnelSession, output string) (string, error) {
	active, err := s.activeTunnelForProfile(ctx, session.Profile.Name)
	if err != nil {
		return output, s.rollbackStartedTunnel(ctx, session, err)
	}
	session.Active = active
	s.rememberHookSession(session.Profile.Name, session)
	if err := s.afterTunnelStart(ctx, session); err != nil {
		return output, s.rollbackStartedTunnel(ctx, session, err)
	}
	return output, nil
}

func (s *Service) rollbackStartedTunnel(ctx context.Context, session *TunnelSession, cause error) error {
	s.forgetHookSession(session.Profile.Name)
	_, _, stopErr := s.runtime.Stop(ctx, session.Profile.Name, int32(session.Active.LocalPort))
	return errors.Join(s.rollbackTunnelStart(ctx, session, cause), stopErr)
}

// StopTunnel stops a tunnel by profile or port and persists the resulting state.
func (s *Service) StopTunnel(ctx context.Context, name string, port int32) (string, error) {
	active, ok, err := s.findTunnel(ctx, name, port)
	if err != nil || !ok {
		return missingTunnelResult(name, port, ok), err
	}
	var output string
	err = s.withProfileLock(ctx, active.ConfigName, func() error {
		var stopErr error
		output, stopErr = s.stopTunnel(ctx, active.ConfigName, int32(active.LocalPort))
		return stopErr
	})
	return output, err
}

func (s *Service) stopTunnel(ctx context.Context, name string, port int32) (string, error) {
	session := s.hookSession(name)
	var beforeErr error
	if session != nil {
		beforeErr = s.beforeTunnelStop(ctx, session)
	}
	output, stopped, stopErr := s.runtime.Stop(ctx, name, port)
	if !stopped {
		failure := errors.Join(beforeErr, stopErr)
		return output, errors.Join(failure, s.failTunnelHooks(ctx, session, failure))
	}
	return s.finishTunnelStop(ctx, name, session, beforeErr, stopErr, output)
}

func (s *Service) finishTunnelStop(ctx context.Context, name string, session *TunnelSession, beforeErr, stopErr error, output string) (string, error) {
	var closeErr, afterErr error
	if session != nil {
		closeErr = session.Close(ctx)
		afterErr = s.afterTunnelStop(ctx, session, errors.Join(stopErr, closeErr))
		s.forgetHookSession(name)
	}
	return output, errors.Join(beforeErr, stopErr, closeErr, afterErr, s.PersistTunnels(ctx))
}

// ListActiveTunnels returns runtime snapshots without exposing runtime state.
func (s *Service) ListActiveTunnels(ctx context.Context) ([]domain.ActiveTunnel, error) {
	return s.runtime.ListActive(ctx)
}

// PersistTunnels saves the current runtime snapshot through the storage port.
func (s *Service) PersistTunnels(ctx context.Context) error {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	active, err := s.runtime.ListActive(ctx)
	if err != nil {
		return err
	}
	return s.state.Save(ctx, mergeRestoringTunnels(active, s.pendingRestores()))
}

// Shutdown delegates process shutdown to the runtime adapter.
func (s *Service) Shutdown() {
	s.restoreMu.Lock()
	s.shutdown = true
	if s.restoreCancel != nil {
		s.restoreCancel()
	}
	s.restoreMu.Unlock()
	s.restoreWG.Wait()
	if err := s.closeAllTunnelHooks(); err != nil && s.report != nil {
		s.report(fmt.Errorf("close plugins during shutdown: %w", err))
	}
	if err := s.plugins.Close(); err != nil && s.report != nil {
		s.report(fmt.Errorf("stop plugin processes during shutdown: %w", err))
	}
	s.runtime.Shutdown()
}
