// SPDX-License-Identifier: MIT
// Version: 1.0.0
//go:build desktop

package desktop

import "fmt"

const bytesPerUnit = 1000

var byteUnits = [...]string{"B", "KB", "MB", "GB", "TB"}

// formatBytes displays byte counters with two decimal places and decimal units.
func formatBytes(bytes uint64) string {
	value := float64(bytes)
	unit := 0
	for value >= bytesPerUnit && unit < len(byteUnits)-1 {
		value /= bytesPerUnit
		unit++
	}
	return fmt.Sprintf("%.2f %s", value, byteUnits[unit])
}
