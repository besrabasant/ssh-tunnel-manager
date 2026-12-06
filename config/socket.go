// SPDX-License-Identifier: MIT
// Version: 1.0.0

package config

import (
	"path/filepath"

	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// ResolveDaemonSocketPath returns the user-scoped Unix socket path for sshtmd.
func ResolveDaemonSocketPath() (string, error) {
	dir, err := utils.ResolveDir(DefaultConfigDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, DaemonSocketFile), nil
}
