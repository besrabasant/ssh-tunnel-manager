// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"path/filepath"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

type activeTunnelFileStore struct{ path string }

// NewActiveTunnelFileStore adapts the daemon's private state file to its application port.
func NewActiveTunnelFileStore(configDir string) (application.ActiveTunnelStore, error) {
	dir, err := utils.ResolveDir(configDir)
	if err != nil {
		return nil, err
	}
	return &activeTunnelFileStore{path: filepath.Join(dir, config.ActiveTunnelsFile)}, nil
}

func (s *activeTunnelFileStore) Load(ctx context.Context) ([]domain.ActiveTunnel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return LoadActiveTunnels(s.path)
}

func (s *activeTunnelFileStore) Save(ctx context.Context, tunnels []domain.ActiveTunnel) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return writeActiveTunnels(s.path, withSavedAt(tunnels))
}

func withSavedAt(tunnels []domain.ActiveTunnel) []domain.ActiveTunnel {
	savedAt := time.Now().UTC().Format(time.RFC3339)
	updated := make([]domain.ActiveTunnel, len(tunnels))
	for index, tunnel := range tunnels {
		tunnel.SavedAt = savedAt
		updated[index] = tunnel
	}
	return updated
}
