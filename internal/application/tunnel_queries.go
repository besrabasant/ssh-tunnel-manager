// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

const missingActivePort = -1

func (s *Service) activePort(ctx context.Context, port int32) (int, bool, error) {
	if port == domain.AutomaticLocalPort {
		return missingActivePort, false, nil
	}
	active, err := s.runtime.ListActive(ctx)
	return findPort(active, port), containsPort(active, port), err
}

func (s *Service) activeProfilePort(ctx context.Context, name string) (int, bool, error) {
	active, err := s.runtime.ListActive(ctx)
	return findProfilePort(active, name), containsProfile(active, name), err
}

func (s *Service) findTunnel(ctx context.Context, name string, port int32) (domain.ActiveTunnel, bool, error) {
	active, err := s.runtime.ListActive(ctx)
	return findTunnel(active, name, port), tunnelExists(active, name, port), err
}

func findPort(active []domain.ActiveTunnel, port int32) int {
	for _, tunnel := range active {
		if tunnel.LocalPort == int(port) {
			return tunnel.LocalPort
		}
	}
	return missingActivePort
}

func containsPort(active []domain.ActiveTunnel, port int32) bool {
	return findPort(active, port) != missingActivePort
}

func findProfilePort(active []domain.ActiveTunnel, name string) int {
	for _, tunnel := range active {
		if tunnel.ConfigName == name {
			return tunnel.LocalPort
		}
	}
	return missingActivePort
}

func containsProfile(active []domain.ActiveTunnel, name string) bool {
	return findProfilePort(active, name) != missingActivePort
}

func findTunnel(active []domain.ActiveTunnel, name string, port int32) domain.ActiveTunnel {
	for _, tunnel := range active {
		if tunnelMatches(tunnel, name, port) {
			return tunnel
		}
	}
	return domain.ActiveTunnel{}
}

func tunnelExists(active []domain.ActiveTunnel, name string, port int32) bool {
	return findTunnel(active, name, port).ConfigName != ""
}

func tunnelMatches(tunnel domain.ActiveTunnel, name string, port int32) bool {
	return name != "" && tunnel.ConfigName == name || name == "" && tunnel.LocalPort == int(port)
}

func configuredPort(requested int32, saved int) int32 {
	if requested == domain.UseSavedLocalPort {
		return int32(saved)
	}
	return requested
}

func portConflictResult(port int, active bool) string {
	if !active {
		return ""
	}
	return fmt.Sprintf("\nCannot start tunnel as connection is already open on port %d\n", port)
}

func profileConflictResult(name string, port int, active bool) string {
	if !active {
		return ""
	}
	return fmt.Sprintf("\nCannot start tunnel: configuration %q is already active on port %d\n", name, port)
}

func missingTunnelResult(name string, port int32, exists bool) string {
	if exists {
		return ""
	}
	if name != "" {
		return fmt.Sprintf(noConnectionByProfile, name)
	}
	return fmt.Sprintf(noConnectionByPort, port)
}
