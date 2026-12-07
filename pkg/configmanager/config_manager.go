// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package configmanager reads and writes saved SSH tunnel profiles.
package configmanager

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// Entry is retained as the configmanager-facing name for domain profiles.
type Entry = domain.Profile

type Entries []Entry

func (e Entries) Filter(predicate func(*Entry) bool) Entries {
	newEntries := make([]Entry, 0)

	for _, entry := range e {
		entry := entry
		if predicate(&entry) {
			newEntries = append(newEntries, entry)
		}
	}

	return newEntries
}

// ConfigManager manages SSH entries
type ConfigManager interface {
	GetConfiguration(entryName string) (Entry, error)
	GetConfigurations() ([]Entry, error)
	AddConfiguration(entry Entry) error
	UpdateConfiguration(entry Entry) error
	RemoveConfiguration(entryName string) error
}

type manager struct {
	// dir is a path to the directory containing the configurations
	dir string
}

// NewManager is retained for compatibility; new callers should use NewManagerWithError.
func NewManager(dir string) ConfigManager {
	manager, err := NewManagerWithError(dir)
	if err != nil {
		panic(err)
	}
	return manager
}

// NewManagerWithError creates a profile manager and reports persistence setup failures.
func NewManagerWithError(dir string) (ConfigManager, error) {
	resolvedDir, err := utils.ResolveDir(dir)
	if err != nil {
		return nil, err
	}

	m := &manager{dir: resolvedDir}
	if err := m.ensurePersistenceDirExists(); err != nil {
		return nil, err
	}
	return m, nil
}

// ensurePersistenceDirExists creates the profile directory with private permissions.
func (m *manager) ensurePersistenceDirExists() error {
	if err := os.MkdirAll(m.dir, config.PrivateDirectoryMode); err != nil {
		return fmt.Errorf("couldn't create directory %s: %w", m.dir, err)
	}
	return os.Chmod(m.dir, config.PrivateDirectoryMode)
}

// AddConfiguration validates a profile name and stores its metadata privately.
func (m *manager) AddConfiguration(entry Entry) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	file, err := json.MarshalIndent(entry, "", " ")
	if err != nil {
		return fmt.Errorf("couldn't marshal entry %v to JSON: %v", entry, err)
	}
	filename, err := configurationPath(m.dir, entry.Name)
	if err != nil {
		return err
	}
	err = utils.WriteFileAtomicNoReplace(filename, file, config.PrivateFileMode)
	if err != nil {
		return fmt.Errorf("couldn't write file %s: %w", filename, err)
	}
	return nil
}

func (m *manager) GetConfigurations() ([]Entry, error) {

	entries := make([]Entry, 0)
	files, err := os.ReadDir(m.dir)
	if err != nil {
		return entries, fmt.Errorf("couldn't read directory %s: %w", m.dir, err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") || file.Name() == config.ActiveTunnelsFile {
			continue
		}

		path := filepath.Join(m.dir, file.Name())
		byteValue, err := readPrivateConfigFile(path)
		if err != nil {
			return entries, fmt.Errorf("couldn't read file %s: %w", file.Name(), err)
		}

		var entry Entry
		if err := json.Unmarshal(byteValue, &entry); err != nil {
			return []Entry{}, fmt.Errorf("couldn't parse JSON file %s: %v", file.Name(), err)
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// RemoveConfiguration removes a saved profile by its validated name.
func (m *manager) RemoveConfiguration(entryName string) error {
	filename, err := configurationPath(m.dir, entryName)
	if err != nil {
		return err
	}
	return os.Remove(filename)
}

// GetConfiguration loads a saved profile by its validated name.
func (m *manager) GetConfiguration(entryName string) (Entry, error) {
	filename, err := configurationPath(m.dir, entryName)
	if err != nil {
		return Entry{}, err
	}
	byteValue, err := readPrivateConfigFile(filename)
	if err != nil {
		return Entry{}, fmt.Errorf("couldn't read file %q: %w", filename, err)
	}

	var entry Entry
	if err := json.Unmarshal(byteValue, &entry); err != nil {
		return Entry{}, fmt.Errorf("couldn't parse JSON file %q: %v", filename, err)
	}
	return entry, nil
}

// readPrivateConfigFile restores owner-only permissions before reading a profile.
func readPrivateConfigFile(path string) ([]byte, error) {
	if err := os.Chmod(path, config.PrivateFileMode); err != nil {
		return nil, fmt.Errorf("restrict configuration permissions: %w", err)
	}
	return os.ReadFile(path)
}

// UpdateConfiguration validates a profile name and replaces its stored metadata.
func (m *manager) UpdateConfiguration(entry Entry) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	file, err := json.MarshalIndent(entry, "", " ")
	if err != nil {
		return fmt.Errorf("couldn't marshal entry %v to JSON: %v", entry, err)
	}
	filename, err := configurationPath(m.dir, entry.Name)
	if err != nil {
		return err
	}
	err = writeConfigFile(filename, file)
	if err != nil {
		return fmt.Errorf("couldn't write file %s: %w", filename, err)
	}
	return nil
}
