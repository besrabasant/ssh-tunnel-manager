// SPDX-License-Identifier: MIT
// Version: 1.0.0

package configmanager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	return os.Chmod(path, 0600)
}
