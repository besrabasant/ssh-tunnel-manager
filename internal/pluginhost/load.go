// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package pluginhost discovers and starts separately installed sshtm plugins.
package pluginhost

import (
	"fmt"
	"os"
	"path/filepath"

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
			closeLoaded(loaded)
			return nil, err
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
			return nil, nil
		}
		return nil, err
	}
	client, err := pluginapi.NewClient(executable, dir)
	if err != nil {
		return nil, fmt.Errorf("start plugin %q: %w", name, err)
	}
	return &externalPlugin{id: name, client: client}, nil
}

func validatePluginDirectory(dir, executable string) error {
	if err := os.Chmod(dir, config.PrivateDirectoryMode); err != nil {
		return fmt.Errorf("restrict plugin directory %q: %w", dir, err)
	}
	info, err := os.Lstat(executable)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&0111 == 0 || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("plugin executable %q must be a regular executable file", executable)
	}
	return nil
}

func closeLoaded(plugins []application.TunnelPlugin) {
	for index := len(plugins) - 1; index >= 0; index-- {
		if closer, ok := plugins[index].(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}
}
