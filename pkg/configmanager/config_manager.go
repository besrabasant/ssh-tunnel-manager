// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package configmanager reads and writes saved SSH tunnel profiles.
package configmanager

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
)

// Entry is an SSH configuration entry
type Entry struct {
	Name        string
	Description string
	Server      string
	User        string
	KeyFile     string
	RemoteHost  string
	RemotePort  int
	LocalPort   int
}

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

func (e *Entry) Validate() error {
	errors := make([]string, 0)
	var errorIfNotValid = func(value interface{}, key string) {
		if valStr, ok := value.(string); ok && valStr == "" {
			errors = append(errors, key+" is required.")
		}

		if valInt, ok := value.(int); ok && valInt == 0 {
			errors = append(errors, key+" is required.")
		}
	}

	errorIfNotValid(e.Name, "Name")
	errorIfNotValid(e.Server, "Server")
	errorIfNotValid(e.User, "User")
	errorIfNotValid(e.KeyFile, "KeyFile")
	errorIfNotValid(e.RemoteHost, "RemoteHost")
	errorIfNotValid(e.RemotePort, "RemotePort")

	if len(errors) == 0 {
		return nil
	}

	return fmt.Errorf("Entry is not valid. %s", strings.Join(errors, " "))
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

func NewManager(dir string) ConfigManager {
	resolvedDir, err := utils.ResolveDir(dir)
	if err != nil {
		panic(err)
	}

	m := &manager{dir: resolvedDir}
	if err := m.ensurePersistenceDirExists(); err != nil {
		panic(err)
	}
	return m
}

// ensurePersistenceDirExists creates the profile directory with private permissions.
func (m *manager) ensurePersistenceDirExists() error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return fmt.Errorf("couldn't create directory %s: %w", m.dir, err)
	}
	return os.Chmod(m.dir, 0700)
}

// AddConfiguration validates a profile name and stores its metadata privately.
func (m *manager) AddConfiguration(entry Entry) error {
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
		return fmt.Errorf("couldn't write file %s: %v", filename, err)
	}
	return nil
}

func (m *manager) GetConfigurations() ([]Entry, error) {

	entries := make([]Entry, 0)
	files, err := ioutil.ReadDir(m.dir)
	if err != nil {
		return entries, fmt.Errorf("couldn't read directory %s: %v", m.dir, err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") || file.Name() == config.ActiveTunnelsFile {
			continue
		}

		byteValue, err := ioutil.ReadFile(filepath.Join(m.dir, file.Name()))
		if err != nil {
			return entries, fmt.Errorf("couldn't read file %s: %v", file.Name(), err)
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
	byteValue, err := os.ReadFile(filename)
	if err != nil {
		return Entry{}, fmt.Errorf("couldn't read file %q: %v", filename, err)
	}

	var entry Entry
	if err := json.Unmarshal(byteValue, &entry); err != nil {
		return Entry{}, fmt.Errorf("couldn't parse JSON file %q: %v", filename, err)
	}
	return entry, nil
}

// UpdateConfiguration validates a profile name and replaces its stored metadata.
func (m *manager) UpdateConfiguration(entry Entry) error {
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
		return fmt.Errorf("couldn't write file %s: %v", filename, err)
	}
	return nil
}
