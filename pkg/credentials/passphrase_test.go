// SPDX-License-Identifier: MIT
// Version: 1.0.0

package credentials

import "testing"

func TestNewPassphraseReferenceReturnsUniqueOpaqueIDs(t *testing.T) {
	first, err := NewPassphraseReference()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewPassphraseReference()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != referenceByteLength*2 || first == second {
		t.Fatalf("references are not unique opaque IDs: %q, %q", first, second)
	}
}
