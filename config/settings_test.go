// SPDX-License-Identifier: MIT
// Version: 1.0.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDaemonSettingsDefaultsToTOML(t *testing.T) {
	dir := t.TempDir()
	settings, err := LoadDaemonSettingsFromDir(dir)
	if err != nil || settings.Daemon.Host != DefaultDaemonHost || settings.Daemon.Port != DefaultDaemonPort {
		t.Fatalf("settings = %#v, err = %v", settings, err)
	}
	info, err := os.Stat(filepath.Join(dir, SettingsFile))
	if err != nil {
		t.Fatalf("settings TOML was not created: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("settings file mode = %v", info.Mode().Perm())
	}
}

func TestLoadDaemonSettingsValidatesLoopbackHost(t *testing.T) {
	dir := t.TempDir()
	data := []byte("[daemon]\nhost = \"0.0.0.0\"\nport = 50051\n")
	if err := os.WriteFile(filepath.Join(dir, SettingsFile), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDaemonSettingsFromDir(dir); err == nil {
		t.Fatal("expected non-loopback host to be rejected")
	}
}

func TestLoadDaemonSettingsReadsCustomLoopbackEndpoint(t *testing.T) {
	dir := t.TempDir()
	data := []byte("[daemon]\nhost = \"::1\"\nport = 50123\n")
	if err := os.WriteFile(filepath.Join(dir, SettingsFile), data, 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := LoadDaemonSettingsFromDir(dir)
	if err != nil || settings.Daemon.Host != "::1" || settings.Daemon.Port != 50123 {
		t.Fatalf("settings = %#v, err = %v", settings, err)
	}
}

func TestLoadOrCreateDaemonTokenPersistsPrivateToken(t *testing.T) {
	dir := t.TempDir()
	token, err := LoadOrCreateDaemonTokenFromDir(dir)
	if err != nil || len(token) < 40 {
		t.Fatalf("token length = %d, err = %v", len(token), err)
	}
	readToken, err := LoadOrCreateDaemonTokenFromDir(dir)
	if err != nil || readToken != token {
		t.Fatalf("token changed across loads: err = %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, DaemonTokenFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("token file mode = %v", info.Mode().Perm())
	}
}
