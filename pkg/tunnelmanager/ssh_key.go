// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"
)

// parsePrivateKey reads and unlocks a profile key without retaining file bytes.
func parsePrivateKey(ctx context.Context, entry configmanager.Entry, passphrases credentials.PassphraseStore) (ssh.Signer, error) {
	privateKey, err := readPrivateKeyFile(entry.KeyFile)
	if err != nil {
		return nil, err
	}
	defer clear(privateKey)
	if entry.KeyPassphraseRef == "" {
		return parseUnencryptedPrivateKey(entry, privateKey)
	}
	return parseEncryptedPrivateKey(ctx, entry, privateKey, passphrases)
}

// parseUnencryptedPrivateKey parses a regular key and explains when a passphrase is needed.
func parseUnencryptedPrivateKey(entry configmanager.Entry, privateKey []byte) (ssh.Signer, error) {
	key, err := ssh.ParsePrivateKey(privateKey)
	if err == nil {
		return key, nil
	}
	var missing *ssh.PassphraseMissingError
	if errors.As(err, &missing) {
		return nil, fmt.Errorf("private key %q is encrypted; save its passphrase in the keyring by editing this profile", entry.KeyFile)
	}
	return nil, fmt.Errorf("couldn't parse private key %q: %w", entry.KeyFile, err)
}

// parseEncryptedPrivateKey resolves a stored passphrase and unlocks the key.
func parseEncryptedPrivateKey(ctx context.Context, entry configmanager.Entry, privateKey []byte, passphrases credentials.PassphraseStore) (ssh.Signer, error) {
	passphrase, err := getKeyPassphrase(ctx, entry.KeyPassphraseRef, passphrases)
	if err != nil {
		return nil, err
	}
	passphraseBytes := []byte(passphrase)
	passphrase = ""
	defer clear(passphraseBytes)
	return parsePassphraseProtectedKey(entry, privateKey, passphraseBytes)
}

// getKeyPassphrase reads a secret by its opaque profile reference.
func getKeyPassphrase(ctx context.Context, ref string, passphrases credentials.PassphraseStore) (string, error) {
	if passphrases == nil {
		return "", errors.New("system keyring is unavailable for the saved key passphrase")
	}
	passphrase, err := passphrases.Get(ctx, ref)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", errors.New("saved key passphrase is missing from the system keyring; edit the profile to store it again")
	}
	if err != nil {
		return "", fmt.Errorf("read key passphrase from system keyring: %w", err)
	}
	return passphrase, nil
}

// parsePassphraseProtectedKey converts decrypted key bytes to an SSH signer.
func parsePassphraseProtectedKey(entry configmanager.Entry, privateKey, passphrase []byte) (ssh.Signer, error) {
	key, err := ssh.ParsePrivateKeyWithPassphrase(privateKey, passphrase)
	if err != nil {
		return nil, fmt.Errorf("couldn't unlock private key %q: %w", entry.KeyFile, err)
	}
	return key, nil
}
