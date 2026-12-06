// SPDX-License-Identifier: MIT
// Version: 1.0.0

package configmanager

import "testing"

func validEntry() Entry {
	return Entry{Name: "api", Server: "example.com", User: "tester", KeyFile: "id_ed25519", RemoteHost: "::1", RemotePort: 443}
}

func TestEntryValidateRejectsInvalidRemotePort(t *testing.T) {
	entry := validEntry()
	entry.RemotePort = 0
	if err := entry.Validate(); err == nil {
		t.Fatal("remote port zero was accepted")
	}
}

func TestEntryValidateRejectsInvalidLocalPort(t *testing.T) {
	entry := validEntry()
	entry.LocalPort = 65536
	if err := entry.Validate(); err == nil {
		t.Fatal("local port above 65535 was accepted")
	}
}
