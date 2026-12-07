// SPDX-License-Identifier: MIT
// Version: 1.0.0

package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// DaemonSettings controls the local gRPC listener.
type DaemonSettings struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
}

// Settings stores user-editable sshtm settings.
type Settings struct {
	Daemon DaemonSettings `toml:"daemon"`
}

// LoadDaemonSettings loads settings.toml or creates it with secure defaults.
func LoadDaemonSettings() (Settings, error) {
	dir, err := settingsDirectory()
	if err != nil {
		return Settings{}, err
	}
	return LoadDaemonSettingsFromDir(dir)
}

// LoadDaemonSettingsFromDir loads or initializes daemon settings in dir.
func LoadDaemonSettingsFromDir(dir string) (Settings, error) {
	if err := ensureSettingsDirectory(dir); err != nil {
		return Settings{}, err
	}
	path := filepath.Join(dir, SettingsFile)
	settings, err := readDaemonSettings(path)
	if err != nil {
		return Settings{}, err
	}
	if err := validateDaemonSettings(settings); err != nil {
		return Settings{}, err
	}
	if err := os.Chmod(path, PrivateFileMode); err != nil {
		return Settings{}, fmt.Errorf("restrict settings permissions: %w", err)
	}
	return settings, nil
}

func readDaemonSettings(path string) (Settings, error) {
	settings := Settings{Daemon: DaemonSettings{Host: DefaultDaemonHost, Port: DefaultDaemonPort}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, writeDefaultSettings(path, settings)
	}
	if err != nil {
		return Settings{}, err
	}
	metadata, err := toml.Decode(string(data), &settings)
	if err != nil {
		return Settings{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if unknown := metadata.Undecoded(); len(unknown) > 0 {
		return Settings{}, fmt.Errorf("unknown settings in %s: %v", path, unknown)
	}
	if !metadata.IsDefined("daemon", "host") {
		settings.Daemon.Host = DefaultDaemonHost
	}
	if !metadata.IsDefined("daemon", "port") {
		settings.Daemon.Port = DefaultDaemonPort
	}
	return settings, nil
}

func validateDaemonSettings(settings Settings) error {
	if !isLoopbackHost(settings.Daemon.Host) {
		return fmt.Errorf("daemon host %q must be a loopback IP address", settings.Daemon.Host)
	}
	if settings.Daemon.Port < domain.MinimumPort || settings.Daemon.Port > domain.MaximumPort {
		return fmt.Errorf("daemon port %d is outside %d-%d", settings.Daemon.Port, domain.MinimumPort, domain.MaximumPort)
	}
	return nil
}

func isLoopbackHost(host string) bool {
	return host == LocalhostName || (net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback())
}

// LoadOrCreateDaemonToken returns the persistent owner-only gRPC token.
func LoadOrCreateDaemonToken() (string, error) {
	dir, err := settingsDirectory()
	if err != nil {
		return "", err
	}
	return LoadOrCreateDaemonTokenFromDir(dir)
}

// LoadOrCreateDaemonTokenFromDir atomically creates or reads a private token.
func LoadOrCreateDaemonTokenFromDir(dir string) (string, error) {
	if err := ensureSettingsDirectory(dir); err != nil {
		return "", err
	}
	path := filepath.Join(dir, DaemonTokenFile)
	if token, err := readDaemonToken(path); err == nil || !errors.Is(err, os.ErrNotExist) {
		return token, err
	}
	return createDaemonToken(path)
}

func settingsDirectory() (string, error) {
	dir, err := utils.ResolveDir(ConfigDirectory())
	if err != nil {
		return "", err
	}
	return dir, ensureSettingsDirectory(dir)
}

// ConfigDirectory returns the configured data directory or the secure default.
func ConfigDirectory() string {
	if directory := os.Getenv(ConfigDirFlagName); directory != "" {
		return directory
	}
	return DefaultConfigDir
}

func ensureSettingsDirectory(dir string) error {
	if err := os.MkdirAll(dir, PrivateDirectoryMode); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	return os.Chmod(dir, PrivateDirectoryMode)
}

func writeDefaultSettings(path string, settings Settings) error {
	data, err := toml.Marshal(settings)
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(path, data, PrivateFileMode)
}

func readDaemonToken(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := string(data)
	if len(token) < MinimumDaemonTokenLength {
		return "", fmt.Errorf("daemon token at %s is invalid", path)
	}
	return token, os.Chmod(path, PrivateFileMode)
}

func createDaemonToken(path string) (string, error) {
	data := make([]byte, DaemonTokenEntropyBytes)
	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("generate daemon token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(data)
	if err := linkDaemonToken(path, token); err != nil {
		if errors.Is(err, os.ErrExist) {
			return readDaemonToken(path)
		}
		return "", err
	}
	return token, nil
}

func linkDaemonToken(path, token string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".daemon-token.tmp-")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(PrivateFileMode); err != nil {
		file.Close()
		return err
	}
	if _, err := file.WriteString(token); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Link(tempPath, path)
}
