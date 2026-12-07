// SPDX-License-Identifier: MIT
// Version: 1.0.0

package lib

import (
	"context"
	"errors"
	"testing"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/zalando/go-keyring"
)

type memoryPassphraseStore map[string]string

func (s memoryPassphraseStore) Get(_ context.Context, ref string) (string, error) {
	value, ok := s[ref]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}

func (s memoryPassphraseStore) Set(_ context.Context, ref, value string) error {
	s[ref] = value
	return nil
}
func (s memoryPassphraseStore) Delete(_ context.Context, ref string) error {
	delete(s, ref)
	return nil
}

func TestSaveProfileWithPassphraseStoresReferenceOnly(t *testing.T) {
	store := memoryPassphraseStore{}
	profile := domain.Profile{Name: "dev"}
	saved := saveForTest(t, profile, "secret", store)
	assertPassphraseReference(t, saved.KeyPassphraseRef, "secret", store)
}

func TestSaveProfileWithPassphraseRollsBackNewSecret(t *testing.T) {
	store := memoryPassphraseStore{}
	wantErr := errors.New("profile write failed")
	err := saveProfileWithStore(domain.Profile{}, "secret", false, store, func(domain.Profile) error { return wantErr })
	if !errors.Is(err, wantErr) || len(store) != 0 {
		t.Fatalf("save error = %v, remaining secrets = %d", err, len(store))
	}
}

func TestSaveProfileWithPassphraseRollsBackWhenExistingReferenceIsMissing(t *testing.T) {
	store := memoryPassphraseStore{}
	wantErr := errors.New("profile write failed")
	err := saveProfileWithStore(domain.Profile{KeyPassphraseRef: "missing"}, "secret", false, store,
		func(domain.Profile) error { return wantErr })
	if !errors.Is(err, wantErr) || len(store) != 0 {
		t.Fatalf("save error = %v, remaining secrets = %d", err, len(store))
	}
}

func TestSaveProfileWithPassphraseRestoresReplacedSecret(t *testing.T) {
	store := memoryPassphraseStore{"existing": "old"}
	profile := domain.Profile{KeyPassphraseRef: "existing"}
	err := saveProfileWithStore(profile, "new", false, store, func(domain.Profile) error { return errors.New("failed") })
	if err == nil || store["existing"] != "old" {
		t.Fatalf("save error = %v, stored passphrase = %q", err, store["existing"])
	}
}

func TestRemoveProfilePassphraseClearsReferenceWithoutDeletingSharedCredential(t *testing.T) {
	store := memoryPassphraseStore{"existing": "secret"}
	profile := domain.Profile{KeyPassphraseRef: "existing"}
	var saved domain.Profile
	err := saveProfileWithStore(profile, "", true, store, func(value domain.Profile) error { saved = value; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if saved.KeyPassphraseRef != "" || store["existing"] != "secret" {
		t.Fatalf("profile ref = %q, stored passphrase = %q", saved.KeyPassphraseRef, store["existing"])
	}
}

func TestRemoveProfilePassphraseKeepsSecretWhenProfileSaveFails(t *testing.T) {
	store := memoryPassphraseStore{"existing": "secret"}
	err := saveProfileWithStore(domain.Profile{KeyPassphraseRef: "existing"}, "", true, store,
		func(domain.Profile) error { return errors.New("profile write failed") })
	if err == nil || store["existing"] != "secret" {
		t.Fatalf("save error = %v, retained secret = %q", err, store["existing"])
	}
}

func TestDeleteUnusedPassphrasePreservesSharedReference(t *testing.T) {
	store := memoryPassphraseStore{"shared": "secret"}
	profiles := []domain.Profile{{KeyPassphraseRef: "shared"}}
	if err := deleteUnusedPassphraseWithStore("shared", profiles, store); err != nil || store["shared"] != "secret" {
		t.Fatalf("cleanup error = %v, stored passphrase = %q", err, store["shared"])
	}
}

func TestDeleteUnusedPassphraseRemovesUnreferencedSecret(t *testing.T) {
	store := memoryPassphraseStore{"unused": "secret"}
	if err := deleteUnusedPassphraseWithStore("unused", nil, store); err != nil || len(store) != 0 {
		t.Fatalf("cleanup error = %v, remaining secrets = %d", err, len(store))
	}
}

func saveForTest(t *testing.T, profile domain.Profile, passphrase string, store memoryPassphraseStore) domain.Profile {
	t.Helper()
	var saved domain.Profile
	err := saveProfileWithStore(profile, passphrase, false, store, func(value domain.Profile) error { saved = value; return nil })
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func assertPassphraseReference(t *testing.T, ref, expected string, store memoryPassphraseStore) {
	t.Helper()
	if ref == "" || store[ref] != expected {
		t.Fatalf("reference %q stores %q, want %q", ref, store[ref], expected)
	}
}
