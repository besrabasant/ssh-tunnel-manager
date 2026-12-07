// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

// TestHostKeyPinStoreVerifiesOnlyThePinnedFingerprint checks exact host key matching.
func TestHostKeyPinStoreVerifiesOnlyThePinnedFingerprint(t *testing.T) {
	first := testHostPublicKey(t)
	second := testHostPublicKey(t)
	store := &hostKeyPinStore{configDir: t.TempDir()}
	fingerprint := ssh.FingerprintSHA256(first)
	if err := store.save(hostKeyPin{Address: "127.0.0.1:22", KeyType: first.Type(), Fingerprint: fingerprint}); err != nil {
		t.Fatal(err)
	}
	if err := store.verify("127.0.0.1", first); err != nil {
		t.Fatalf("trusted host key was rejected: %v", err)
	}
	if err := store.verify("127.0.0.1", second); !errors.Is(err, ErrSSHHostKeyUntrusted) {
		t.Fatalf("untrusted host key error = %v", err)
	}
}

// TestHostKeyPinStoreReportsFingerprintForFirstTrust makes first-time enrollment actionable.
func TestHostKeyPinStoreReportsFingerprintForFirstTrust(t *testing.T) {
	key := testHostPublicKey(t)
	store := &hostKeyPinStore{configDir: t.TempDir()}
	err := store.verify("example.test", key)
	if !errors.Is(err, ErrSSHHostKeyUntrusted) || !strings.Contains(err.Error(), ssh.FingerprintSHA256(key)) {
		t.Fatalf("untrusted host error does not include the presented fingerprint: %v", err)
	}
}

// TestUntrustedHostKeyErrorSupportsSentinelClassification preserves typed trust failures.
func TestUntrustedHostKeyErrorSupportsSentinelClassification(t *testing.T) {
	err := &UntrustedHostKeyError{}
	if !errors.Is(err, ErrSSHHostKeyUntrusted) {
		t.Fatalf("host key error = %v, want sentinel match", err)
	}
}

// TestHostKeyAlgorithmsSelectsThePinnedEd25519Type permits an existing trusted key over other algorithms.
func TestHostKeyAlgorithmsSelectsThePinnedEd25519Type(t *testing.T) {
	algorithms := hostKeyAlgorithms(ssh.KeyAlgoED25519)
	if len(algorithms) != 1 || algorithms[0] != ssh.KeyAlgoED25519 {
		t.Fatalf("unexpected pinned host-key algorithms: %#v", algorithms)
	}
}

// TestFindScannedFingerprintReturnsOnlyTheExplicitlySelectedServerKey checks enrollment matching.
func TestFindScannedFingerprintReturnsOnlyTheExplicitlySelectedServerKey(t *testing.T) {
	key := testHostPublicKey(t)
	line := fmt.Sprintf("server %s", ssh.MarshalAuthorizedKey(key))
	found, err := parseScannedFingerprint([]byte(line), ssh.FingerprintSHA256(key))
	if err != nil || found.Type() != key.Type() {
		t.Fatalf("scanned fingerprint lookup returned key=%v error=%v", found, err)
	}
	if _, err := parseScannedFingerprint([]byte(line), "SHA256:unverified"); !errors.Is(err, ErrSSHHostKeyUntrusted) {
		t.Fatalf("non-matching fingerprint error = %v", err)
	}
}

func testHostPublicKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(privateKey.Public())
	if err != nil {
		t.Fatal(err)
	}
	return key
}
