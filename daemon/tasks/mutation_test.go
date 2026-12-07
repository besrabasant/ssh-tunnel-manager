package tasks

import (
	"context"
	"strings"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

func TestAddConfigurationPopulatesLegacyAndStructuredOutput(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv(config.ConfigDirFlagName, t.TempDir())

	data := &rpc.TunnelConfig{
		Name:       "dev",
		Server:     "example.com:22",
		User:       "root",
		KeyFile:    "/tmp/id_ed25519",
		RemoteHost: "127.0.0.1",
		RemotePort: 6443,
		LocalPort:  6444,
	}
	app := newTestApplication(t, t.TempDir(), tunnelmanager.NewTunnelManager())
	response, err := AddConfiguration(context.Background(), &rpc.AddOrUpdateConfigurationRequest{
		Name: "dev",
		Data: data,
	}, app)
	if err != nil {
		t.Fatal(err)
	}

	if response.GetStatus() != rpc.ResponseStatus_Success {
		t.Fatalf("expected success status, got %v", response.GetStatus())
	}
	if response.GetData().GetName() != "dev" {
		t.Fatalf("expected structured config data, got %#v", response.GetData())
	}
	if !strings.Contains(response.GetResult(), "Successfully add new configuration dev") {
		t.Fatalf("expected legacy result, got %q", response.GetResult())
	}
	if response.GetMessage() != "Successfully added new configuration dev" {
		t.Fatalf("expected structured message, got %q", response.GetMessage())
	}
	duplicate, err := AddConfigurationJSON(context.Background(), &rpc.AddOrUpdateConfigurationRequest{Name: "dev", Data: data}, app)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.GetMessage() != "A configuration already exists with name \"dev\"" {
		t.Fatalf("expected legacy duplicate message, got %q", duplicate.GetMessage())
	}
}

func TestMutationJSONKeepsActivePortMessages(t *testing.T) {
	dir := t.TempDir()
	entry := profileFromRPC(&rpc.TunnelConfig{Name: "dev", Server: "example.com:22", User: "root", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22})
	manager := activeProfileManager{TunnelManager: tunnelmanager.NewTunnelManager()}
	profiles := configmanager.NewManager(dir)
	if err := profiles.AddConfiguration(entry); err != nil {
		t.Fatal(err)
	}
	manager.connections = tunnelmanager.SSHConnections{5432: {Config: entry}}
	app := newTestApplication(t, dir, manager)
	request := &rpc.AddOrUpdateConfigurationRequest{Name: entry.Name, Data: profileToRPC(entry)}
	updated, err := UpdateConfigurationJSON(context.Background(), request, app)
	if err != nil {
		t.Fatal(err)
	}
	if updated.GetMessage() != "Cannot update configuration: connection open on port 5432" {
		t.Fatalf("update message = %q", updated.GetMessage())
	}
	deleted, err := DeleteConfigurationJSON(context.Background(), &rpc.DeleteConfigurationRequest{Name: entry.Name}, app)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.GetMessage() != "Cannot delete configuration: connection open on port 5432" {
		t.Fatalf("delete message = %q", deleted.GetMessage())
	}
}

func TestProfileRPCPreservesKeyPassphraseReference(t *testing.T) {
	entry := profileFromRPC(&rpc.TunnelConfig{Name: "dev", KeyPassphraseRef: "opaque-reference"})
	if got := profileToRPC(entry).GetKeyPassphraseRef(); got != "opaque-reference" {
		t.Fatalf("keyring reference = %q", got)
	}
}

type activeProfileManager struct {
	tunnelmanager.TunnelManager
	connections tunnelmanager.SSHConnections
}

func (m activeProfileManager) GetConnections() tunnelmanager.SSHConnections { return m.connections }
