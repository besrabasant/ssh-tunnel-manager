// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import "testing"

func TestEnsureServerAddressSupportsIPv6(t *testing.T) {
	address, err := ensureServerAddress("2001:db8::1")
	if err != nil || address != "[2001:db8::1]:22" {
		t.Fatalf("address = %q, err = %v", address, err)
	}
}

func TestEnsureServerAddressRejectsInvalidPort(t *testing.T) {
	if _, err := ensureServerAddress("example.com:65536"); err == nil {
		t.Fatal("expected invalid SSH port to be rejected")
	}
}
