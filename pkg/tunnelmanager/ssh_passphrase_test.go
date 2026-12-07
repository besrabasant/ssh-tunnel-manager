// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
	"golang.org/x/crypto/ssh"
)

type testPassphraseStore map[string]string

func (s testPassphraseStore) Get(_ context.Context, ref string) (string, error) { return s[ref], nil }
func (testPassphraseStore) Set(context.Context, string, string) error           { return nil }
func (testPassphraseStore) Delete(context.Context, string) error                { return nil }

func TestParsePrivateKeyUnlocksKeyWithStoredPassphrase(t *testing.T) {
	entry, store := encryptedTestProfile(t, "correct horse battery staple")
	key, err := parsePrivateKey(context.Background(), entry, store)
	if err != nil || key == nil {
		t.Fatalf("parse private key = %v, %v", key, err)
	}
}

func TestParsePrivateKeyRejectsWrongStoredPassphrase(t *testing.T) {
	entry, store := encryptedTestProfile(t, "wrong")
	if key, err := parsePrivateKey(context.Background(), entry, store); err == nil || key != nil {
		t.Fatalf("parse private key = %v, %v; expected rejection", key, err)
	}
}

func TestParsePrivateKeyExplainsMissingPassphrase(t *testing.T) {
	entry, _ := encryptedTestProfile(t, "correct horse battery staple")
	entry.KeyPassphraseRef = ""
	if _, err := parsePrivateKey(context.Background(), entry, nil); err == nil {
		t.Fatal("expected an actionable encrypted-key error")
	}
}

func encryptedTestProfile(t *testing.T, storedPassphrase string) (configmanager.Entry, credentials.PassphraseStore) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(privateKey, "test", []byte("correct horse battery staple"))
	if err != nil {
		t.Fatal(err)
	}
	return writeEncryptedTestKey(t, pem.EncodeToMemory(block), storedPassphrase)
}

func writeEncryptedTestKey(t *testing.T, key []byte, passphrase string) (configmanager.Entry, credentials.PassphraseStore) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(path, key, 0o600); err != nil {
		t.Fatal(err)
	}
	entry := configmanager.Entry{KeyFile: path, KeyPassphraseRef: "credential-reference"}
	return entry, testPassphraseStore{"credential-reference": passphrase}
}
