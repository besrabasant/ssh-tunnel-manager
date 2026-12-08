// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"sync"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

// RestoreErrorReporter receives per-tunnel restoration failures.
type RestoreErrorReporter func(error)

// Service coordinates profile and tunnel use cases through outbound ports.
type Service struct {
	profiles       ProfileRepository
	runtime        TunnelRuntime
	state          ActiveTunnelStore
	report         RestoreErrorReporter
	plugins        *TunnelPluginRegistry
	sessionMu      sync.Mutex
	hookSessions   map[string]*TunnelSession
	locks          *profileLocks
	stateMu        sync.Mutex
	restoreMu      sync.Mutex
	restoreCancel  context.CancelFunc
	restorePending map[string]domain.ActiveTunnel
	restoreWG      sync.WaitGroup
	restoreSlots   chan struct{}
	shutdown       bool
}

// NewTunnelApplication wires outbound ports into the application use cases.
func NewTunnelApplication(profiles ProfileRepository, runtime TunnelRuntime, state ActiveTunnelStore, report RestoreErrorReporter) *Service {
	return NewTunnelApplicationWithPlugins(profiles, runtime, state, report, nil)
}

// NewTunnelApplicationWithPlugins wires registered lifecycle plugins into the application.
func NewTunnelApplicationWithPlugins(profiles ProfileRepository, runtime TunnelRuntime, state ActiveTunnelStore, report RestoreErrorReporter, plugins *TunnelPluginRegistry) *Service {
	return &Service{
		profiles:       profiles,
		runtime:        runtime,
		state:          state,
		report:         report,
		plugins:        plugins,
		hookSessions:   make(map[string]*TunnelSession),
		locks:          newProfileLocks(),
		restorePending: make(map[string]domain.ActiveTunnel),
		restoreSlots:   make(chan struct{}, restoreAttemptConcurrency),
	}
}

// ListTunnelPlugins reports plugins discovered when the daemon started.
func (s *Service) ListTunnelPlugins(ctx context.Context) ([]TunnelPluginStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.plugins.Statuses(), nil
}
