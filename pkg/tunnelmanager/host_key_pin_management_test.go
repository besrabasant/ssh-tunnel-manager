// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"errors"
	"testing"

	"golang.org/x/crypto/ssh"
)

const testManagedHostFingerprint = "SHA256:02P0RCfg8/RrJXgR5ylWDb+Scd2xzd6s9GXbkoXn87k"

// TestListAndRevokeTrustedSSHHosts verifies pins can be inspected and explicitly removed.
func TestListAndRevokeTrustedSSHHosts(t *testing.T) {
	configDir := t.TempDir()
	store := &hostKeyPinStore{configDir: configDir}
	pin := hostKeyPin{Address: "host:22", KeyType: ssh.KeyAlgoED25519, Fingerprint: testManagedHostFingerprint}
	if err := store.save(pin); err != nil {
		t.Fatal(err)
	}
	hosts, err := ListTrustedSSHHosts(configDir)
	if err != nil || len(hosts) != 1 || hosts[0].Address != pin.Address || hosts[0].Fingerprint != pin.Fingerprint {
		t.Fatalf("listed hosts = %#v, error = %v", hosts, err)
	}
	if err := RevokeTrustedSSHHost(configDir, "host"); err != nil {
		t.Fatal(err)
	}
	if err := RevokeTrustedSSHHost(configDir, "host:22"); !errors.Is(err, ErrSSHHostPinNotFound) {
		t.Fatalf("missing pin error = %v", err)
	}
}
