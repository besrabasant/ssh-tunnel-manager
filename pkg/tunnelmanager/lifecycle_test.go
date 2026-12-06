// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

func TestOldWorkerCannotRemoveReplacementTunnel(t *testing.T) {
	manager := &tunnelManager{Connections: make(SSHConnections)}
	old, replacement := &ConnectionInfo{}, &ConnectionInfo{}
	if err := manager.registerConnection(41000, old); err != nil {
		t.Fatal(err)
	}
	manager.removeConnection(41000, "")
	if err := manager.registerConnection(41000, replacement); err != nil {
		t.Fatal(err)
	}
	manager.removeConnectionIfCurrent(41000, old)
	if manager.GetConnections()[41000] == nil {
		t.Fatal("replacement tunnel was removed by stale worker cleanup")
	}
}

// TestRegisterConnectionRejectsDuplicateConfigurationConcurrently permits one active profile.
func TestRegisterConnectionRejectsDuplicateConfigurationConcurrently(t *testing.T) {
	manager := &tunnelManager{Connections: make(SSHConnections)}
	var wait sync.WaitGroup
	results := make(chan bool, 8)
	for port := 42000; port < 42008; port++ {
		wait.Add(1)
		go func(port int) {
			defer wait.Done()
			results <- registerNamedTestConnection(manager, port)
		}(port)
	}
	wait.Wait()
	close(results)
	registered := 0
	for succeeded := range results {
		if succeeded {
			registered++
		}
	}
	if registered != 1 || len(manager.GetConnections()) != 1 {
		t.Fatalf("registered = %d, connections = %d; want exactly one", registered, len(manager.GetConnections()))
	}
}

// registerNamedTestConnection attempts to register one shared profile.
func registerNamedTestConnection(manager *tunnelManager, port int) bool {
	connection := &ConnectionInfo{Config: configmanager.Entry{Name: "shared"}}
	return manager.registerConnection(port, connection) == nil
}

func TestGetConnectionsReturnsIndependentSnapshot(t *testing.T) {
	manager := &tunnelManager{Connections: make(SSHConnections)}
	if err := manager.registerConnection(41001, &ConnectionInfo{Config: configmanager.Entry{Name: "active"}}); err != nil {
		t.Fatal(err)
	}
	snapshot := manager.GetConnections()
	delete(snapshot, 41001)
	snapshot = manager.GetConnections()
	snapshot[41001].Config.Name = "mutated"
	if manager.GetConnections()[41001].Config.Name != "active" {
		t.Fatal("caller mutation changed manager tunnel state")
	}
}

func TestShutdownRejectsTunnelRegistration(t *testing.T) {
	manager := &tunnelManager{Connections: make(SSHConnections)}
	manager.Shutdown()
	if err := manager.registerConnection(41002, &ConnectionInfo{}); !errors.Is(err, ErrTunnelManagerShuttingDown) {
		t.Fatalf("registration error = %v, want %v", err, ErrTunnelManagerShuttingDown)
	}
}

func TestStartTunnelHonorsCanceledContext(t *testing.T) {
	manager := &tunnelManager{Connections: make(SSHConnections)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := manager.startTunnel(ctx, configmanager.Entry{}, 0, nil); err != context.Canceled {
		t.Fatalf("start error = %v, want context canceled", err)
	}
}
