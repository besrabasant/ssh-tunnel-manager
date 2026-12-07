// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

const (
	restoreRetryInterval      = 10 * time.Second
	restoreMaximumRetryDelay  = 2 * time.Minute
	restoreRetryDelayMultiple = 2
	restoreAttemptConcurrency = 4
)

// RestoreTunnels retries saved tunnels until they start or the service shuts down.
func (s *Service) RestoreTunnels(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.loadAndStartRestore(ctx)
}

func (s *Service) loadAndStartRestore(ctx context.Context) error {
	active, err := s.state.Load(ctx)
	if err != nil {
		return err
	}
	s.restoreMu.Lock()
	restoreCtx, err := s.prepareRestoreLocked(ctx, active)
	s.restoreMu.Unlock()
	if err != nil || restoreCtx == nil {
		return err
	}
	return s.PersistTunnels(ctx)
}

func (s *Service) prepareRestoreLocked(ctx context.Context, active []domain.ActiveTunnel) (context.Context, error) {
	if s.shutdown {
		return nil, context.Canceled
	}
	if s.restoreCancel != nil {
		return nil, nil
	}
	restoreCtx, cancel := context.WithCancel(ctx)
	s.restoreCancel = cancel
	s.addPendingRestores(active)
	s.startRestoreWorkers(restoreCtx)
	return restoreCtx, nil
}

func (s *Service) addPendingRestores(active []domain.ActiveTunnel) {
	for _, tunnel := range active {
		if tunnel.ConfigName == "" || tunnel.LocalPort < domain.MinimumPort || tunnel.LocalPort > domain.MaximumPort {
			continue
		}
		s.restorePending[tunnel.ConfigName] = tunnel
	}
}

func (s *Service) startRestoreWorkers(ctx context.Context) {
	for _, tunnel := range s.restorePending {
		s.restoreWG.Add(1)
		go s.restoreTunnel(ctx, tunnel)
	}
}

func (s *Service) restoreTunnel(ctx context.Context, tunnel domain.ActiveTunnel) {
	defer s.restoreWG.Done()
	reported := false
	delay := restoreRetryInterval
	for {
		err := s.restoreAttemptWithSlot(ctx, tunnel)
		if err == nil || ctx.Err() != nil {
			return
		}
		reported = s.reportRestoreFailure(tunnel.ConfigName, err, reported)
		if !waitForRestoreRetry(ctx, delay) {
			return
		}
		delay = nextRestoreRetryDelay(delay)
	}
}

func (s *Service) restoreAttemptWithSlot(ctx context.Context, tunnel domain.ActiveTunnel) error {
	select {
	case s.restoreSlots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.restoreSlots }()
	return s.restoreAttempt(ctx, tunnel)
}

func nextRestoreRetryDelay(delay time.Duration) time.Duration {
	if delay >= restoreMaximumRetryDelay/time.Duration(restoreRetryDelayMultiple) {
		return restoreMaximumRetryDelay
	}
	return delay * time.Duration(restoreRetryDelayMultiple)
}

func (s *Service) restoreAttempt(ctx context.Context, tunnel domain.ActiveTunnel) error {
	if !s.isPendingRestore(tunnel.ConfigName) {
		return nil
	}
	return s.withProfileLock(ctx, tunnel.ConfigName, func() error {
		return s.restoreLocked(ctx, tunnel)
	})
}

func (s *Service) restoreLocked(ctx context.Context, tunnel domain.ActiveTunnel) error {
	if !s.isPendingRestore(tunnel.ConfigName) {
		return nil
	}
	if _, err := s.startTunnel(ctx, tunnel.ConfigName, int32(tunnel.LocalPort), false); err != nil {
		return err
	}
	return s.finishRestore(ctx, tunnel.ConfigName)
}

func (s *Service) finishRestore(ctx context.Context, name string) error {
	active, err := s.runtime.ListActive(ctx)
	if err != nil {
		return err
	}
	if !containsProfile(active, name) {
		return ErrTunnelStateChanged
	}
	s.removePendingRestore(name)
	return s.PersistTunnels(ctx)
}

func (s *Service) reportRestoreFailure(name string, err error, reported bool) bool {
	if reported || s.report == nil {
		return reported
	}
	s.report(fmt.Errorf("restore tunnel %q; retrying: %w", name, err))
	return true
}

func waitForRestoreRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (s *Service) isPendingRestore(name string) bool {
	s.restoreMu.Lock()
	defer s.restoreMu.Unlock()
	_, ok := s.restorePending[name]
	return ok
}

func (s *Service) removePendingRestore(name string) {
	s.restoreMu.Lock()
	delete(s.restorePending, name)
	s.restoreMu.Unlock()
}

func (s *Service) pendingRestores() []domain.ActiveTunnel {
	s.restoreMu.Lock()
	defer s.restoreMu.Unlock()
	tunnels := make([]domain.ActiveTunnel, 0, len(s.restorePending))
	for _, tunnel := range s.restorePending {
		tunnels = append(tunnels, tunnel)
	}
	return tunnels
}

func mergeRestoringTunnels(active, restoring []domain.ActiveTunnel) []domain.ActiveTunnel {
	byName := make(map[string]domain.ActiveTunnel, len(active)+len(restoring))
	for _, tunnel := range restoring {
		byName[tunnel.ConfigName] = tunnel
	}
	for _, tunnel := range active {
		byName[tunnel.ConfigName] = tunnel
	}
	merged := make([]domain.ActiveTunnel, 0, len(byName))
	for _, tunnel := range byName {
		merged = append(merged, tunnel)
	}
	sort.Slice(merged, func(left, right int) bool {
		return merged[left].ConfigName < merged[right].ConfigName
	})
	return merged
}
