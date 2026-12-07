// SPDX-License-Identifier: MIT
// Version: 1.0.0

package lib

import (
	"context"
	"errors"
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
	"github.com/zalando/go-keyring"
)

var (
	// ErrConflictingPassphraseAction rejects saving and removing a secret together.
	ErrConflictingPassphraseAction = errors.New("cannot save and remove a key passphrase together")
	// ErrMissingProfileSaver reports a missing profile persistence callback.
	ErrMissingProfileSaver = errors.New("missing profile persistence callback")
)

// SaveProfileWithPassphrase updates keyring state and profile metadata transactionally.
func SaveProfileWithPassphrase(profile domain.Profile, passphrase string, remove bool, persist func(domain.Profile) error) error {
	return saveProfileWithStore(profile, passphrase, remove, credentials.NewSystemPassphraseStore(), persist)
}

// saveProfileWithStore applies one credential change with an injected keyring.
func saveProfileWithStore(profile domain.Profile, passphrase string, remove bool, store credentials.PassphraseStore, persist func(domain.Profile) error) error {
	if persist == nil {
		return ErrMissingProfileSaver
	}
	if passphrase != "" && remove {
		return ErrConflictingPassphraseAction
	}
	if remove {
		return removeProfilePassphrase(profile, persist)
	}
	return replaceProfilePassphrase(profile, passphrase, store, persist)
}

// replaceProfilePassphrase saves a new secret or leaves the existing reference unchanged.
func replaceProfilePassphrase(profile domain.Profile, passphrase string, store credentials.PassphraseStore, persist func(domain.Profile) error) error {
	if passphrase == "" {
		return persist(profile)
	}
	oldRef := profile.KeyPassphraseRef
	ref, err := passphraseReference(oldRef)
	if err != nil {
		return err
	}
	return storeAndPersistPassphrase(profile, ref, passphrase, store, persist)
}

// passphraseReference reuses a profile's reference or generates a fresh one.
func passphraseReference(current string) (string, error) {
	if current != "" {
		return current, nil
	}
	return credentials.NewPassphraseReference()
}

// storeAndPersistPassphrase writes the secret before committing its profile reference.
func storeAndPersistPassphrase(profile domain.Profile, ref, passphrase string, store credentials.PassphraseStore, persist func(domain.Profile) error) error {
	previous, existed, err := previousPassphrase(store, ref)
	if err != nil {
		return err
	}
	profile.KeyPassphraseRef = ref
	return writePassphraseAndProfile(profile, ref, passphrase, previous, existed, store, persist)
}

// previousPassphrase reads a value for restoring the keyring after a failed profile save.
func previousPassphrase(store credentials.PassphraseStore, ref string) (string, bool, error) {
	previous, err := store.Get(context.Background(), ref)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", false, nil
	}
	return previous, err == nil, err
}

// writePassphraseAndProfile updates the keyring and rolls it back if persistence fails.
func writePassphraseAndProfile(profile domain.Profile, ref, passphrase, previous string, existed bool, store credentials.PassphraseStore, persist func(domain.Profile) error) error {
	if err := store.Set(context.Background(), ref, passphrase); err != nil {
		return fmt.Errorf("save passphrase to system keyring: %w", err)
	}
	if err := persist(profile); err != nil {
		return rollbackPassphrase(ref, previous, existed, store, err)
	}
	return nil
}

// rollbackPassphrase restores the prior secret after profile persistence fails.
func rollbackPassphrase(ref, previous string, existed bool, store credentials.PassphraseStore, cause error) error {
	if existed {
		if err := store.Set(context.Background(), ref, previous); err != nil {
			return fmt.Errorf("save profile: %w; restore previous keyring value: %v", cause, err)
		}
		return cause
	}
	if err := store.Delete(context.Background(), ref); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("save profile: %w; remove new keyring value: %v", cause, err)
	}
	return cause
}

// removeProfilePassphrase clears the persisted reference before keyring cleanup.
func removeProfilePassphrase(profile domain.Profile, persist func(domain.Profile) error) error {
	profile.KeyPassphraseRef = ""
	return persist(profile)
}

// DeleteUnusedPassphrase removes a reference only when no saved profile uses it.
func DeleteUnusedPassphrase(ref string, profiles []domain.Profile) error {
	return deleteUnusedPassphraseWithStore(ref, profiles, credentials.NewSystemPassphraseStore())
}

// deleteUnusedPassphraseWithStore checks sharing before deleting a credential.
func deleteUnusedPassphraseWithStore(ref string, profiles []domain.Profile, store credentials.PassphraseStore) error {
	if ref == "" || passphraseReferenceInUse(ref, profiles) {
		return nil
	}
	err := store.Delete(context.Background(), ref)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// passphraseReferenceInUse reports whether any profile still uses a reference.
func passphraseReferenceInUse(ref string, profiles []domain.Profile) bool {
	for _, profile := range profiles {
		if profile.KeyPassphraseRef == ref {
			return true
		}
	}
	return false
}
