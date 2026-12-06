// SPDX-License-Identifier: MIT
// Version: 1.0.0

package configmanager

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// configurationPath returns a profile path only when the name is one local path component.
func configurationPath(dir, name string) (string, error) {
	if name == "" || !filepath.IsLocal(name) || strings.ContainsAny(name, `/\\`) {
		return "", fmt.Errorf("invalid configuration name %q", name)
	}
	return filepath.Join(dir, name+".json"), nil
}

// writeConfigFile writes profile metadata with owner-only permissions.
func writeConfigFile(path string, data []byte) error {
	return utils.WriteFileAtomic(path, data, config.PrivateFileMode)
}
