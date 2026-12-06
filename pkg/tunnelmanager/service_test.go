// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
)

const wantActiveProfileMessage = "\nCannot start tunnel: configuration \"auto\" is already active on port 43000\n"

func TestCollectStartResultReadsFailureAfterClosedResultChannel(t *testing.T) {
	wantErr := errors.New("startup failed")
	results := make(chan string, 1)
	failures := make(chan error, 1)
	results <- "starting"
	failures <- wantErr
	close(results)
	close(failures)
	output, err := collectStartResult(results, failures)
	if output != "starting\n" || !errors.Is(err, wantErr) {
		t.Fatalf("output = %q, err = %v", output, err)
	}
}

// TestStartTunnelRejectsActiveConfigurationWithAutomaticPort preserves one tunnel per profile.
func TestStartTunnelRejectsActiveConfigurationWithAutomaticPort(t *testing.T) {
	configDir := t.TempDir()
	cfgManager := configmanager.NewManager(filepath.Join(configDir, "profiles"))
	entry := configmanager.Entry{Name: "auto", Server: "example.org", User: "user", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22}
	if err := cfgManager.AddConfiguration(entry); err != nil {
		t.Fatal(err)
	}
	manager := &tunnelManager{Connections: SSHConnections{
		43000: {Config: entry},
	}}
	service := NewTunnelService(manager, cfgManager, configDir)
	message, err := service.StartTunnel(context.Background(), entry.Name, -1)
	if err != nil {
		t.Fatalf("StartTunnel() error = %v", err)
	}
	if message != wantActiveProfileMessage {
		t.Fatalf("StartTunnel() = %q, want duplicate configuration message", message)
	}
}
