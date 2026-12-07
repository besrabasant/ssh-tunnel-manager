// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"testing"
	"time"
)

// TestNextRestoreRetryDelayIncreasesAndCaps verifies retries back off to a finite maximum.
func TestNextRestoreRetryDelayIncreasesAndCaps(t *testing.T) {
	delay := restoreRetryInterval
	for range restoreRetryDelayMultiple * 8 {
		delay = nextRestoreRetryDelay(delay)
	}
	if delay != restoreMaximumRetryDelay {
		t.Fatalf("retry delay = %s, want maximum %s", delay, restoreMaximumRetryDelay)
	}
	if nextRestoreRetryDelay(time.Second) != time.Second*time.Duration(restoreRetryDelayMultiple) {
		t.Fatal("retry delay did not increase by the configured multiplier")
	}
}
