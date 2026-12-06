// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import "sync"

// RestoreErrorReporter receives per-tunnel restoration failures.
type RestoreErrorReporter func(error)

// Service coordinates profile and tunnel use cases through outbound ports.
type Service struct {
	profiles ProfileRepository
	runtime  TunnelRuntime
	state    ActiveTunnelStore
	report   RestoreErrorReporter
	locks    *profileLocks
	stateMu  sync.Mutex
}

// NewTunnelApplication wires outbound ports into the application use cases.
func NewTunnelApplication(profiles ProfileRepository, runtime TunnelRuntime, state ActiveTunnelStore, report RestoreErrorReporter) *Service {
	return &Service{profiles: profiles, runtime: runtime, state: state, report: report, locks: newProfileLocks()}
}
