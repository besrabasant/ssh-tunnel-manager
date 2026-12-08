// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

var errTunnelSessionClosed = errors.New("tunnel plugin session is closing")

// ManagedTunnelResource is a plugin-owned resource closed with its tunnel.
type ManagedTunnelResource interface {
	Close(context.Context) error
}

type tunnelResource struct {
	name string
	item ManagedTunnelResource
}

// TunnelSession exposes immutable profile data and plugin-owned cleanup handles.
type TunnelSession struct {
	// Profile is the SSH profile associated with this tunnel.
	Profile domain.Profile
	// RequestedLocalPort records the local port requested for the SSH runtime.
	RequestedLocalPort int
	// Active is the registered runtime tunnel after startup succeeds.
	Active         domain.ActiveTunnel
	lifetimeCtx    context.Context
	cancelLifetime context.CancelFunc

	mu        sync.Mutex
	resources []tunnelResource
	closed    bool
	closeOnce sync.Once
	closeDone chan struct{}
	closeErr  error
}

func newTunnelSession(profile domain.Profile, requestedPort int) *TunnelSession {
	lifetimeCtx, cancel := context.WithCancel(context.Background())
	return &TunnelSession{Profile: profile, RequestedLocalPort: requestedPort, lifetimeCtx: lifetimeCtx,
		cancelLifetime: cancel, closeDone: make(chan struct{})}
}

// Context returns a lifetime context that survives the start RPC completing.
func (session *TunnelSession) Context() context.Context { return session.lifetimeCtx }

// AddResource transfers cleanup ownership to sshtm for the active tunnel.
func (session *TunnelSession) AddResource(ctx context.Context, name string, resource ManagedTunnelResource) error {
	if resource == nil {
		return fmt.Errorf("plugin resource %q is nil", name)
	}
	session.mu.Lock()
	if session.closed {
		session.mu.Unlock()
		return errors.Join(errTunnelSessionClosed, resource.Close(ctx))
	}
	session.resources = append(session.resources, tunnelResource{name: name, item: resource})
	session.mu.Unlock()
	return nil
}

// Close releases plugin resources in reverse registration order.
func (session *TunnelSession) Close(ctx context.Context) error {
	session.closeOnce.Do(func() { session.closeResources(ctx) })
	select {
	case <-session.closeDone:
		return session.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (session *TunnelSession) closeResources(ctx context.Context) {
	session.mu.Lock()
	session.closed = true
	resources := session.resources
	session.resources = nil
	session.mu.Unlock()
	session.cancelLifetime()
	for index := len(resources) - 1; index >= 0; index-- {
		resource := resources[index]
		if err := resource.item.Close(ctx); err != nil {
			session.closeErr = errors.Join(session.closeErr, fmt.Errorf("close plugin resource %q: %w", resource.name, err))
		}
	}
	close(session.closeDone)
}
