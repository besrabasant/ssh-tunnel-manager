// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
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
	if err := manager.registerConnection(41002, &ConnectionInfo{}); err == nil {
		t.Fatal("manager accepted a tunnel after shutdown")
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
