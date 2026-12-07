// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
	"golang.org/x/crypto/ssh"
)

const hostKeyPinFileExtension = ".json"

// hostKeyPin records one operator-approved server key and its key type.
type hostKeyPin struct {
	Address     string `json:"address"`
	KeyType     string `json:"key_type"`
	Fingerprint string `json:"fingerprint"`
}

// hostKeyPinStore keeps trusted host identities in the application's private data directory.
type hostKeyPinStore struct{ configDir string }

// UntrustedHostKeyError carries the server identity needed for safe first trust or key rotation.
type UntrustedHostKeyError struct {
	Address              string
	PresentedFingerprint string
	TrustedFingerprint   string
}

// Error describes the presented host key without weakening the trust policy.
func (e *UntrustedHostKeyError) Error() string {
	if e.TrustedFingerprint != "" {
		return fmt.Sprintf("%s for %q: presented %s, trusted %s", ErrSSHHostKeyUntrusted, e.Address, e.PresentedFingerprint, e.TrustedFingerprint)
	}
	return fmt.Sprintf("%s for %q: presented %s; verify it independently, then run `sshtm trust-host %s %s`", ErrSSHHostKeyUntrusted, e.Address, e.PresentedFingerprint, e.Address, e.PresentedFingerprint)
}

// Is makes host-key failures classifiable through wrapped application and RPC errors.
func (e *UntrustedHostKeyError) Is(target error) bool { return target == ErrSSHHostKeyUntrusted }

func (s *hostKeyPinStore) verify(address string, key ssh.PublicKey) error {
	canonical, err := ensureServerAddress(address)
	if err != nil {
		return err
	}
	pin, found, err := s.load(canonical)
	if err != nil {
		return err
	}
	return verifyPinnedHostKey(canonical, key, pin, found)
}

func verifyPinnedHostKey(address string, key ssh.PublicKey, pin hostKeyPin, found bool) error {
	presented := ssh.FingerprintSHA256(key)
	if !found {
		return &UntrustedHostKeyError{Address: address, PresentedFingerprint: presented}
	}
	if pin.Fingerprint != presented {
		return &UntrustedHostKeyError{Address: address, PresentedFingerprint: presented, TrustedFingerprint: pin.Fingerprint}
	}
	return nil
}

func (s *hostKeyPinStore) algorithms(address string) ([]string, error) {
	canonical, err := ensureServerAddress(address)
	if err != nil {
		return nil, err
	}
	pin, found, err := s.load(canonical)
	if err != nil || !found {
		return nil, err
	}
	return hostKeyAlgorithms(pin.KeyType), nil
}

func (s *hostKeyPinStore) load(address string) (hostKeyPin, bool, error) {
	path, err := s.pinPath(address)
	if err != nil {
		return hostKeyPin{}, false, err
	}
	data, found, err := readHostKeyPinFile(path)
	if err != nil || !found {
		return hostKeyPin{}, found, err
	}
	pin, err := decodeHostKeyPin(path, address, data)
	return pin, true, err
}

func readHostKeyPinFile(path string) ([]byte, bool, error) {
	if err := restrictHostKeyPinDirectory(filepath.Dir(path)); err != nil {
		return nil, false, err
	}
	if err := validateHostKeyPinPath(path); errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	return readPrivateHostKeyPinFile(path)
}

func validateHostKeyPinPath(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return os.ErrNotExist
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("host key pin file %q is not a regular file", path)
	}
	return nil
}

func readPrivateHostKeyPinFile(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if err := os.Chmod(path, config.PrivateFileMode); err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func decodeHostKeyPin(path, address string, data []byte) (hostKeyPin, error) {
	var pin hostKeyPin
	if err := json.Unmarshal(data, &pin); err != nil {
		return hostKeyPin{}, fmt.Errorf("parse host key pin %q: %w", path, err)
	}
	if pin.Address != address || validateHostFingerprint(pin.Fingerprint) != nil || len(hostKeyAlgorithms(pin.KeyType)) == 0 {
		return hostKeyPin{}, fmt.Errorf("host key pin %q is invalid", path)
	}
	return pin, nil
}

func (s *hostKeyPinStore) save(pin hostKeyPin) error {
	path, err := s.pinPath(pin.Address)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := ensurePrivateHostKeyPinDirectory(dir); err != nil {
		return err
	}
	data, err := json.MarshalIndent(pin, "", "  ")
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(path, data, config.PrivateFileMode)
}

func restrictHostKeyPinDirectory(dir string) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("host key pin path %q is not a directory", dir)
	}
	return os.Chmod(dir, config.PrivateDirectoryMode)
}

func ensurePrivateHostKeyPinDirectory(dir string) error {
	if err := os.MkdirAll(dir, config.PrivateDirectoryMode); err != nil {
		return err
	}
	return restrictHostKeyPinDirectory(dir)
}

func (s *hostKeyPinStore) pinPath(address string) (string, error) {
	directory, err := s.pinDirectory()
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(address))
	return filepath.Join(directory, hex.EncodeToString(digest[:])+hostKeyPinFileExtension), nil
}

func (s *hostKeyPinStore) pinDirectory() (string, error) {
	configDir, err := utils.ResolveDir(s.configDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, config.TrustedHostKeysDirectory), nil
}

func hostKeyAlgorithms(keyType string) []string {
	if keyType == ssh.KeyAlgoRSA {
		return []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}
	}
	if keyType == "" {
		return nil
	}
	return []string{keyType}
}
