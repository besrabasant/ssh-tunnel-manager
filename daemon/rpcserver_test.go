// SPDX-License-Identifier: MIT
// Version: 1.0.0

package main

import (
	"fmt"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/tunnelmanager"
	"github.com/besrabasant/ssh-tunnel-manager/rpc"
)

const testPresentedHostFingerprint = "SHA256:02P0RCfg8/RrJXgR5ylWDb+Scd2xzd6s9GXbkoXn87k"

// TestStartTunnelErrorPreservesHostTrustDetails checks the daemon sends structured fingerprint metadata.
func TestStartTunnelErrorPreservesHostTrustDetails(t *testing.T) {
	sshError := &tunnelmanager.UntrustedHostKeyError{Address: "host:22", PresentedFingerprint: testPresentedHostFingerprint}
	challenge, ok := rpc.HostKeyTrustChallengeFromError(startTunnelError(fmt.Errorf("start failed: %w", sshError)))
	if !ok || challenge.Address != sshError.Address || challenge.Fingerprint != sshError.PresentedFingerprint {
		t.Fatalf("host key challenge = %#v, valid = %v", challenge, ok)
	}
}
