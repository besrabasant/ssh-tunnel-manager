// SPDX-License-Identifier: MIT
// Version: 1.0.0

package configmanager

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestNewManagerResolvesAndCreatesHomeRelativeDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	manager := NewManager("~/.ssh-tunnel-manager").(*manager)
	expected := filepath.Join(home, ".ssh-tunnel-manager")

	if manager.dir != expected {
		t.Fatalf("expected manager directory %q, got %q", expected, manager.dir)
	}
	if _, err := os.Stat(expected); err != nil {
		t.Fatalf("expected manager directory to exist: %v", err)
	}
}

// TestConcurrentAddsCreateOnlyOneProfile verifies duplicate checks are atomic.
func TestConcurrentAddsCreateOnlyOneProfile(t *testing.T) {
	manager := NewManager(t.TempDir())
	entries := []Entry{validTestEntry("first.example"), validTestEntry("second.example")}
	results := make(chan error, len(entries))
	var wait sync.WaitGroup
	for _, entry := range entries {
		wait.Add(1)
		go func(entry Entry) {
			defer wait.Done()
			results <- manager.AddConfiguration(entry)
		}(entry)
	}
	wait.Wait()
	close(results)
	if successfulAdds(results) != 1 {
		t.Fatal("concurrent additions should create exactly one profile")
	}
}

// validTestEntry supplies one valid profile with a distinct SSH server.
func validTestEntry(server string) Entry {
	return Entry{Name: "dev", Server: server, User: "user", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22}
}

// successfulAdds counts how many concurrent profile writes succeeded.
func successfulAdds(results <-chan error) int {
	count := 0
	for err := range results {
		if err == nil {
			count++
		}
	}
	return count
}

// TestAddConfigurationDoesNotOverwriteExistingProfile protects saved profile data.
func TestAddConfigurationDoesNotOverwriteExistingProfile(t *testing.T) {
	manager := NewManager(t.TempDir())
	first := Entry{Name: "dev", Server: "first.example", User: "user", KeyFile: "/key", RemoteHost: "localhost", RemotePort: 22}
	second := first
	second.Server = "second.example"
	if err := manager.AddConfiguration(first); err != nil {
		t.Fatal(err)
	}
	if err := manager.AddConfiguration(second); err == nil {
		t.Fatal("AddConfiguration accepted an existing profile name")
	}
	saved, err := manager.GetConfiguration(first.Name)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Server != first.Server {
		t.Fatalf("saved server = %q, want %q", saved.Server, first.Server)
	}
}

func TestProfilePassphraseReferenceRoundTripsWithoutStoringSecret(t *testing.T) {
	manager := NewManager(t.TempDir())
	entry := validTestEntry("example.com")
	entry.KeyPassphraseRef = "opaque-reference"
	if err := manager.AddConfiguration(entry); err != nil {
		t.Fatal(err)
	}
	loaded, err := manager.GetConfiguration(entry.Name)
	if err != nil || loaded.KeyPassphraseRef != entry.KeyPassphraseRef {
		t.Fatalf("loaded profile = %#v, err = %v", loaded, err)
	}
}

// TestGetConfigurationRestrictsLegacyProfilePermissions secures direct profile reads.
func TestGetConfigurationRestrictsLegacyProfilePermissions(t *testing.T) {
	manager, path := makeLegacyProfile(t)
	if _, err := manager.GetConfiguration("dev"); err != nil {
		t.Fatal(err)
	}
	assertPrivateProfile(t, path)
}

// TestGetConfigurationsRestrictsLegacyProfilePermissions secures profile listings.
func TestGetConfigurationsRestrictsLegacyProfilePermissions(t *testing.T) {
	manager, path := makeLegacyProfile(t)
	if _, err := manager.GetConfigurations(); err != nil {
		t.Fatal(err)
	}
	assertPrivateProfile(t, path)
}

// makeLegacyProfile creates a valid profile with historical permissive mode.
func makeLegacyProfile(t *testing.T) (ConfigManager, string) {
	t.Helper()
	directory := t.TempDir()
	manager := NewManager(directory)
	if err := manager.AddConfiguration(validTestEntry("legacy.example")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "dev.json")
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	return manager, path
}

// assertPrivateProfile checks that a profile is restricted to its owner.
func assertPrivateProfile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("profile permissions = %o, want 600", info.Mode().Perm())
	}
}
