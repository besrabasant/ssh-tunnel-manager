// SPDX-License-Identifier: MIT
// Version: 1.0.0

//go:build unix

package pluginhost

import (
	"fmt"
	"os"
	"syscall"
)

// verifyPluginOwner rejects plugin files owned by another Unix account.
func verifyPluginOwner(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("plugin ownership metadata is unavailable")
	}
	if stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("plugin path is not owned by the daemon user")
	}
	return nil
}
