// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package tunnelmanager manages SSH connections and local tunnel listeners.
package tunnelmanager

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// tunnelCopyResultCapacity permits both forwarding goroutines to report completion.
const tunnelCopyResultCapacity = 2

// readPrivateKeyFile reads a user's SSH private key without exposing its contents.
func readPrivateKeyFile(file string) ([]byte, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return []byte{}, fmt.Errorf("couldn't read private key file %s: %v", file, err)
	}
	return data, nil
}

// knownHostsCallback verifies SSH server keys against the user's OpenSSH records.
func knownHostsCallback() (ssh.HostKeyCallback, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory for SSH known_hosts: %w", err)
	}
	return knownhosts.New(filepath.Join(home, ".ssh", "known_hosts"))
}

// runTunnel runs a tunnel between two connections; as soon as one connection
// reaches EOF or reports an error, both connections are closed and this
// function returns.
func runTunnel(local, remote net.Conn) {
	// Clean up
	defer local.Close()
	defer remote.Close()

	done := make(chan struct{}, tunnelCopyResultCapacity)
	go func() {
		io.Copy(local, remote)
		done <- struct{}{}
	}()

	go func() {
		io.Copy(remote, local)
		done <- struct{}{}
	}()

	<-done
	log.Printf("Connection closed: %s", local.RemoteAddr())
}
