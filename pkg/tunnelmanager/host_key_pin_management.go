// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// TrustedSSHHost describes one explicitly approved SSH server identity.
type TrustedSSHHost struct {
	Address     string
	KeyType     string
	Fingerprint string
}

// ListTrustedSSHHosts returns validated host pins in address order.
func ListTrustedSSHHosts(configDir string) ([]TrustedSSHHost, error) {
	store := &hostKeyPinStore{configDir: configDir}
	directory, err := store.pinDirectory()
	if err != nil {
		return nil, err
	}
	if err := restrictHostKeyPinDirectory(directory); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return []TrustedSSHHost{}, nil
	}
	if err != nil {
		return nil, err
	}
	return readTrustedSSHHosts(store, directory, entries)
}

func readTrustedSSHHosts(store *hostKeyPinStore, directory string, entries []os.DirEntry) ([]TrustedSSHHost, error) {
	trusted := make([]TrustedSSHHost, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != hostKeyPinFileExtension {
			continue
		}
		pin, err := readHostKeyPinRecord(store, filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, err
		}
		trusted = append(trusted, TrustedSSHHost{Address: pin.Address, KeyType: pin.KeyType, Fingerprint: pin.Fingerprint})
	}
	sort.Slice(trusted, func(left, right int) bool { return trusted[left].Address < trusted[right].Address })
	return trusted, nil
}

func readHostKeyPinRecord(store *hostKeyPinStore, path string) (hostKeyPin, error) {
	data, found, err := readHostKeyPinFile(path)
	if err != nil {
		return hostKeyPin{}, err
	}
	if !found {
		return hostKeyPin{}, fmt.Errorf("host key pin %q disappeared while listing", path)
	}
	return decodeHostKeyPinRecord(store, path, data)
}

func decodeHostKeyPinRecord(store *hostKeyPinStore, path string, data []byte) (hostKeyPin, error) {
	var pin hostKeyPin
	if err := json.Unmarshal(data, &pin); err != nil {
		return hostKeyPin{}, fmt.Errorf("parse host key pin %q: %w", path, err)
	}
	if err := validateHostKeyPinRecord(pin); err != nil {
		return hostKeyPin{}, fmt.Errorf("host key pin %q is invalid: %w", path, err)
	}
	expectedPath, err := store.pinPath(pin.Address)
	if err != nil {
		return hostKeyPin{}, err
	}
	if filepath.Clean(expectedPath) != filepath.Clean(path) {
		return hostKeyPin{}, fmt.Errorf("host key pin %q does not match its address", path)
	}
	return pin, nil
}

func validateHostKeyPinRecord(pin hostKeyPin) error {
	address, err := ensureServerAddress(pin.Address)
	if err != nil || address != pin.Address {
		return fmt.Errorf("invalid SSH server address %q", pin.Address)
	}
	if err := validateHostFingerprint(pin.Fingerprint); err != nil {
		return err
	}
	if len(hostKeyAlgorithms(pin.KeyType)) == 0 {
		return fmt.Errorf("unsupported SSH key type %q", pin.KeyType)
	}
	return nil
}

// RevokeTrustedSSHHost removes the approved identity for one canonical server address.
func RevokeTrustedSSHHost(configDir, address string) error {
	canonical, err := ensureServerAddress(address)
	if err != nil {
		return err
	}
	store := &hostKeyPinStore{configDir: configDir}
	path, err := store.pinPath(canonical)
	if err != nil {
		return err
	}
	return removeHostKeyPin(path, canonical)
}

func removeHostKeyPin(path, address string) error {
	if err := restrictHostKeyPinDirectory(filepath.Dir(path)); err != nil {
		return err
	}
	if err := validateHostKeyPinPath(path); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w for %q", ErrSSHHostPinNotFound, address)
	} else if err != nil {
		return err
	}
	return os.Remove(path)
}
