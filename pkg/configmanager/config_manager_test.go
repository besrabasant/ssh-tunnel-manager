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
