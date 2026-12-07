// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

const restoreTestTimeout = 2 * time.Second

type restoreTestProfiles map[string]domain.Profile

func (p restoreTestProfiles) ListProfiles(context.Context) ([]domain.Profile, error) { return nil, nil }
func (p restoreTestProfiles) GetProfile(_ context.Context, name string) (domain.Profile, error) {
	return p[name], nil
}
func (p restoreTestProfiles) CreateProfile(context.Context, domain.Profile) error { return nil }
func (p restoreTestProfiles) UpdateProfile(context.Context, domain.Profile) error { return nil }
func (p restoreTestProfiles) DeleteProfile(context.Context, string) error         { return nil }

type restoreTestRuntime struct {
	mu       sync.Mutex
	active   []domain.ActiveTunnel
	started  chan struct{}
	startErr error
}

func (r *restoreTestRuntime) Start(_ context.Context, profile domain.Profile, port int) (string, error) {
	r.mu.Lock()
	if r.startErr == nil {
		r.active = append(r.active, domain.ActiveTunnel{ConfigName: profile.Name, LocalPort: port})
	}
	err := r.startErr
	r.mu.Unlock()
	r.started <- struct{}{}
	return "", err
}
func (r *restoreTestRuntime) Stop(context.Context, string, int32) (string, bool, error) {
	return "", false, nil
}
func (r *restoreTestRuntime) ListActive(context.Context) ([]domain.ActiveTunnel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.ActiveTunnel(nil), r.active...), nil
}
func (r *restoreTestRuntime) Shutdown() {}

type restoreTestStore struct {
	saved   []domain.ActiveTunnel
	savedCh chan []domain.ActiveTunnel
}

func (s *restoreTestStore) Load(context.Context) ([]domain.ActiveTunnel, error) {
	return append([]domain.ActiveTunnel(nil), s.saved...), nil
}
func (s *restoreTestStore) Save(_ context.Context, tunnels []domain.ActiveTunnel) error {
	snapshot := append([]domain.ActiveTunnel(nil), tunnels...)
	s.saved = snapshot
	s.savedCh <- snapshot
	return nil
}

// TestRestoreTunnelsRestoresSavedTunnel verifies saved tunnel data starts through the runtime.
func TestRestoreTunnelsRestoresSavedTunnel(t *testing.T) {
	tunnel := domain.ActiveTunnel{ConfigName: "local", LocalPort: 2200}
	store := &restoreTestStore{saved: []domain.ActiveTunnel{tunnel}, savedCh: make(chan []domain.ActiveTunnel, 2)}
	runtime := &restoreTestRuntime{started: make(chan struct{}, 1)}
	profiles := restoreTestProfiles{"local": {Name: "local", Server: "localhost", User: "user", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22}}
	service := NewTunnelApplication(profiles, runtime, store, nil)
	defer service.Shutdown()
	if err := service.RestoreTunnels(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitForRestoreEvent(t, runtime.started)
	assertRestoredState(t, store.savedCh)
}

// TestRestoreTunnelsPreservesUnavailableTunnel verifies failed startups remain recoverable.
func TestRestoreTunnelsPreservesUnavailableTunnel(t *testing.T) {
	tunnel := domain.ActiveTunnel{ConfigName: "local", LocalPort: 2200}
	store := &restoreTestStore{saved: []domain.ActiveTunnel{tunnel}, savedCh: make(chan []domain.ActiveTunnel, 2)}
	runtime := &restoreTestRuntime{started: make(chan struct{}, 1), startErr: errors.New("temporary connection failure")}
	profiles := restoreTestProfiles{"local": {Name: "local", Server: "localhost", User: "user", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22}}
	service := NewTunnelApplication(profiles, runtime, store, nil)
	defer service.Shutdown()
	if err := service.RestoreTunnels(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitForRestoreEvent(t, runtime.started)
	assertPendingState(t, store.savedCh)
}

func waitForRestoreEvent(t *testing.T, events <-chan struct{}) {
	t.Helper()
	select {
	case <-events:
	case <-time.After(restoreTestTimeout):
		t.Fatal("saved tunnel was not started")
	}
}

func assertRestoredState(t *testing.T, events <-chan []domain.ActiveTunnel) {
	t.Helper()
	select {
	case saved := <-events:
		if len(saved) != 1 || saved[0].ConfigName != "local" || saved[0].LocalPort != 2200 {
			t.Fatalf("unexpected persisted restored state: %#v", saved)
		}
	case <-time.After(restoreTestTimeout):
		t.Fatal("restored tunnel state was not persisted")
	}
}

func assertPendingState(t *testing.T, events <-chan []domain.ActiveTunnel) {
	t.Helper()
	select {
	case saved := <-events:
		if len(saved) != 1 || saved[0].ConfigName != "local" || saved[0].LocalPort != 2200 {
			t.Fatalf("pending tunnel was not preserved: %#v", saved)
		}
	case <-time.After(restoreTestTimeout):
		t.Fatal("pending tunnel state was not persisted")
	}
}

// TestMergeRestoringTunnelsPreservesPending verifies active saves do not discard retries.
func TestMergeRestoringTunnelsPreservesPending(t *testing.T) {
	active := []domain.ActiveTunnel{{ConfigName: "ready", LocalPort: 2200}}
	pending := []domain.ActiveTunnel{{ConfigName: "waiting", LocalPort: 3300}}
	merged := mergeRestoringTunnels(active, pending)
	if len(merged) != 2 || merged[0].ConfigName != "ready" || merged[1].ConfigName != "waiting" {
		t.Fatalf("unexpected merged tunnel state: %#v", merged)
	}
}
