// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package pluginhost discovers and starts separately installed sshtm plugins.
package pluginhost

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

const pluginExecutable = "sshtm-plugin"

// Load installs every valid plugin process found beneath the private plugin directory.
func Load(configDir string) (*application.TunnelPluginRegistry, error) {
	resolvedDir, err := utils.ResolveDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("resolve plugin config directory: %w", err)
	}
	root, err := ensurePluginDirectory(resolvedDir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read plugin directory: %w", err)
	}
	return loadEntries(root, entries)
}

func ensurePluginDirectory(configDir string) (string, error) {
	root := filepath.Join(configDir, "plugins")
	if err := os.MkdirAll(root, config.PrivateDirectoryMode); err != nil {
		return "", fmt.Errorf("create plugin directory: %w", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("inspect plugin directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("plugin path %q is not a directory", root)
	}
	if err := verifyPluginOwner(info); err != nil {
		return "", fmt.Errorf("verify plugin directory owner: %w", err)
	}
	if err := os.Chmod(root, config.PrivateDirectoryMode); err != nil {
		return "", fmt.Errorf("restrict plugin directory: %w", err)
	}
	return root, nil
}

func loadEntries(root string, entries []os.DirEntry) (*application.TunnelPluginRegistry, error) {
	loaded := make([]application.TunnelPlugin, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		plugin, err := loadPlugin(root, entry.Name())
		if err != nil {
			plugin = &externalPlugin{id: entry.Name(), loadErr: err}
		}
		if plugin != nil {
			loaded = append(loaded, plugin)
		}
	}
	registry, err := application.NewTunnelPluginRegistry(loaded...)
	if err != nil {
		closeLoaded(loaded)
		return nil, err
	}
	return registry, nil
}

func loadPlugin(root, name string) (application.TunnelPlugin, error) {
	dir := filepath.Join(root, name)
	executable := filepath.Join(dir, pluginExecutable)
	if err := validatePluginDirectory(dir, executable); err != nil {
		if os.IsNotExist(err) {
			return &externalPlugin{id: name, loadErr: fmt.Errorf("plugin executable %q is missing", executable)}, nil
		}
		return &externalPlugin{id: name, loadErr: err}, nil
	}
	environment, err := readManifest(dir, name)
	if err != nil {
		return &externalPlugin{id: name, loadErr: err}, nil
	}
	return &externalPlugin{id: name, executable: executable, configDir: dir,
		environment: environment, sessions: make(map[string]pluginapi.TunnelSession),
		reconciled: make(map[string]struct{})}, nil
}

type pluginManifest struct {
	PluginID    string   `toml:"plugin_id"`
	Version     string   `toml:"version"`
	APIVersion  int      `toml:"api_version"`
	Environment []string `toml:"environment"`
}

func readManifest(dir, id string) ([]string, error) {
	path := filepath.Join(dir, "plugin.toml")
	if err := validateManifestFile(path); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var manifest pluginManifest
	metadata, err := toml.DecodeFile(path, &manifest)
	if err != nil {
		return nil, fmt.Errorf("read plugin manifest %q: %w", path, err)
	}
	if err := validateManifest(path, id, manifest, metadata); err != nil {
		return nil, err
	}
	return manifest.Environment, nil
}

func validateManifest(path, id string, manifest pluginManifest, metadata toml.MetaData) error {
	if undecoded := metadata.Undecoded(); len(undecoded) != 0 {
		return fmt.Errorf("plugin manifest %q has unknown field %q", path, undecoded[0])
	}
	if manifest.PluginID != id || strings.TrimSpace(manifest.Version) == "" {
		return fmt.Errorf("plugin manifest %q must declare matching plugin_id and a version", path)
	}
	if manifest.APIVersion != pluginapi.ProtocolVersion {
		return fmt.Errorf("plugin %q requires hook API %d; sshtm supports %d", id, manifest.APIVersion, pluginapi.ProtocolVersion)
	}
	for _, name := range manifest.Environment {
		if !validEnvironmentName(name) || strings.EqualFold(name, pluginConfigDirName) {
			return fmt.Errorf("plugin %q manifest has invalid environment variable %q", id, name)
		}
	}
	return nil
}

// validateManifestFile rejects writable, non-regular, or foreign-owned manifests.
func validateManifestFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("plugin manifest %q must be a private regular file", path)
	}
	return verifyPluginOwner(info)
}

const pluginConfigDirName = "SSHTM_PLUGIN_CONFIG_DIR"

func validEnvironmentName(name string) bool {
	if name == "" || !isEnvStart(rune(name[0])) {
		return false
	}
	for _, char := range name[1:] {
		if !isEnvStart(char) && (char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func isEnvStart(char rune) bool {
	return char == '_' || char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z'
}

func validatePluginDirectory(dir, executable string) error {
	if err := verifyPluginDirectoryOwner(dir); err != nil {
		return err
	}
	if err := os.Chmod(dir, config.PrivateDirectoryMode); err != nil {
		return fmt.Errorf("restrict plugin directory %q: %w", dir, err)
	}
	return validatePluginExecutable(executable)
}

func verifyPluginDirectoryOwner(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("plugin path %q is not a directory", dir)
	}
	return verifyPluginOwner(info)
}

func validatePluginExecutable(executable string) error {
	info, err := os.Lstat(executable)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&0111 == 0 || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("plugin executable %q must be a regular executable file", executable)
	}
	return verifyPluginOwner(info)
}

func closeLoaded(plugins []application.TunnelPlugin) {
	for index := len(plugins) - 1; index >= 0; index-- {
		if closer, ok := plugins[index].(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}
}
