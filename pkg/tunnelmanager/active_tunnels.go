// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"encoding/json"
	"os"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// ActiveTunnel preserves the tunnelmanager-facing name for domain tunnel state.
type ActiveTunnel = domain.ActiveTunnel

// SaveActiveTunnels persists current active tunnels to the given file.
func (m *tunnelManager) SaveActiveTunnels(path string) error {
	m.persistMu.Lock()
	defer m.persistMu.Unlock()
	return writeActiveTunnels(path, m.activeTunnelSnapshots())
}

func (m *tunnelManager) activeTunnelSnapshots() []ActiveTunnel {
	tunnels := make([]ActiveTunnel, 0)
	savedAt := time.Now().UTC().Format(time.RFC3339)
	for port, ci := range m.GetConnections() {
		tunnels = append(tunnels, ActiveTunnel{
			ConfigName: ci.Config.Name,
			LocalPort:  port,
			LocalAddr:  ci.LocalAddr,
			RemoteAddr: ci.RemoteAddr,
			Server:     ci.Config.Server,
			User:       ci.Config.User,
			SavedAt:    savedAt,
		})
	}
	return tunnels
}

func writeActiveTunnels(path string, tunnels []ActiveTunnel) error {
	if len(tunnels) == 0 {
		// remove file if no active tunnels
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}

	data, err := json.MarshalIndent(tunnels, "", " ")
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(path, data, config.PrivateFileMode)
}

// LoadActiveTunnels reads persisted tunnels from the given file.
func LoadActiveTunnels(path string) ([]ActiveTunnel, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []ActiveTunnel{}, nil
		}
		return nil, err
	}
	var tunnels []ActiveTunnel
	if err := json.Unmarshal(b, &tunnels); err != nil {
		return nil, err
	}
	return tunnels, nil
}
