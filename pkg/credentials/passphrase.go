// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package credentials stores SSH key passphrases in the operating system keyring.
package credentials

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/zalando/go-keyring"
)

const (
	// serviceName namespaces credentials owned by SSH Tunnel Manager.
	serviceName = "ssh-tunnel-manager"
	// referenceByteLength gives each profile credential an unpredictable identifier.
	referenceByteLength = 16
)

// PassphraseStore reads, writes, and deletes passphrases without exposing the backend.
type PassphraseStore interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string) error
	Delete(context.Context, string) error
}

// SystemPassphraseStore stores secrets in the current user's native keyring.
type SystemPassphraseStore struct{}

// NewSystemPassphraseStore creates a system-keyring backed passphrase store.
func NewSystemPassphraseStore() SystemPassphraseStore { return SystemPassphraseStore{} }

// NewPassphraseReference generates an opaque keyring account identifier.
func NewPassphraseReference() (string, error) {
	value := make([]byte, referenceByteLength)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate keyring reference: %w", err)
	}
	return hex.EncodeToString(value), nil
}

// Get reads a passphrase using its opaque profile reference.
func (SystemPassphraseStore) Get(ctx context.Context, reference string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	passphrase, err := keyring.Get(serviceName, reference)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return passphrase, nil
}

// Set stores a passphrase using its opaque profile reference.
func (SystemPassphraseStore) Set(ctx context.Context, reference, passphrase string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return keyring.Set(serviceName, reference, passphrase)
}

// Delete removes a passphrase using its opaque profile reference.
func (SystemPassphraseStore) Delete(ctx context.Context, reference string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return keyring.Delete(serviceName, reference)
}
