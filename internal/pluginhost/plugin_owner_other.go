// SPDX-License-Identifier: MIT
// Version: 1.0.0

//go:build !unix

package pluginhost

import "os"

// verifyPluginOwner is a no-op where Go exposes no portable file-owner metadata.
func verifyPluginOwner(os.FileInfo) error { return nil }
