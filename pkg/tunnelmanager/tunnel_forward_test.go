// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"errors"
	"testing"
)

func TestDialSSHClientReturnsSentinelWhenConnectionHasNoClient(t *testing.T) {
	t.Parallel()

	_, err := dialSSHClient(&ConnectionInfo{})
	if !errors.Is(err, ErrSSHClientUnavailable) {
		t.Fatalf("dialSSHClient() error = %v, want %v", err, ErrSSHClientUnavailable)
	}
}
