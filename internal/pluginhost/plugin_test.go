// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

func TestReadManifestValidatesAPIAndEnvironment(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "plugin_id = \"k10ls\"\nversion = \"1.0.0\"\napi_version = 1\nenvironment = [\"KUBECONFIG\"]\n")
	environment, err := readManifest(dir, "k10ls")
	if err != nil || len(environment) != 1 || environment[0] != "KUBECONFIG" {
		t.Fatalf("readManifest() = (%v, %v)", environment, err)
	}
	if _, err := readManifest(dir, "other-plugin"); err == nil {
		t.Fatal("readManifest() accepted a manifest for another plugin")
	}
}

func TestReadManifestRejectsUnsupportedAPIVersion(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, "plugin_id = \"k10ls\"\nversion = \"1.0.0\"\napi_version = 2\n")
	if _, err := readManifest(dir, "k10ls"); err == nil {
		t.Fatal("readManifest() accepted an unsupported API version")
	}
}

func TestValidatePluginDirectoryRejectsWritableExecutables(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, pluginExecutable)
	if err := os.WriteFile(executable, []byte("plugin"), 0775); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(executable, 0775); err != nil {
		t.Fatal(err)
	}
	if err := validatePluginDirectory(dir, executable); err == nil {
		t.Fatal("validatePluginDirectory() accepted a group-writable executable")
	}
}

func TestShouldKeepClientClassifiesHookAndCancellationErrors(t *testing.T) {
	if !shouldKeepClient(&pluginapi.HookError{Message: "hook rejected"}) {
		t.Fatal("plugin hook error should preserve a running process")
	}
	if !shouldKeepClient(context.DeadlineExceeded) {
		t.Fatal("cooperative timeout should preserve a running process")
	}
	if shouldKeepClient(os.ErrNotExist) {
		t.Fatal("process startup error should not preserve a process")
	}
}

func TestPluginOperationGateHonorsContextCancellation(t *testing.T) {
	plugin := &externalPlugin{}
	if err := plugin.acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := plugin.acquire(ctx); err != context.Canceled {
		t.Fatalf("acquire() error = %v, want context.Canceled", err)
	}
	plugin.release()
}

func writeManifest(t *testing.T, dir, value string) {
	t.Helper()
	path := filepath.Join(dir, "plugin.toml")
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}
