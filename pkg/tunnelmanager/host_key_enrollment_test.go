// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"testing"
)

// TestTrustSSHHostContextHonorsCancellation prevents key scans outliving their caller.
func TestTrustSSHHostContextHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := TrustSSHHostContext(ctx, t.TempDir(), "127.0.0.1:22", testManagedHostFingerprint)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled enrollment error = %v", err)
	}
}
