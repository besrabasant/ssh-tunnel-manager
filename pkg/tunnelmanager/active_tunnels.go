// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"encoding/json"
	"os"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// ActiveTunnel represents a tunnel that should be restored on restart.
type ActiveTunnel struct {
	ConfigName string `json:"config_name"`
	LocalPort  int    `json:"local_port"`
	LocalAddr  string `json:"local_addr,omitempty"`
	RemoteAddr string `json:"remote_addr,omitempty"`
	Server     string `json:"server,omitempty"`
	User       string `json:"user,omitempty"`
	SavedAt    string `json:"saved_at,omitempty"`
}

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
	return utils.WriteFileAtomic(path, data, 0600)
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
