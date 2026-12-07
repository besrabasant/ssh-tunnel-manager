// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
	"golang.org/x/crypto/ssh"
)

const (
	// sshConnectionTimeout bounds TCP and SSH handshake attempts.
	sshConnectionTimeout = 10 * time.Second
	// sshMonitorInterval controls health checks for established tunnels.
	sshMonitorInterval = 5 * time.Second
	// sshProbeTimeout bounds an SSH keepalive probe.
	sshProbeTimeout = 5 * time.Second
	// probeResultCapacity prevents a timed-out probe goroutine from blocking on send.
	probeResultCapacity = 1
)

// ensureServerAddress validates SSH addresses and supplies the default port.
func ensureServerAddress(address string) (string, error) {
	host, port, err := net.SplitHostPort(address)
	if err == nil {
		return validatedSSHAddress(host, port)
	}
	if host := strings.Trim(address, "[]"); net.ParseIP(host) != nil {
		return net.JoinHostPort(host, config.DefaultSSHPort), nil
	}
	if address == "" || strings.Contains(address, ":") {
		return "", fmt.Errorf("invalid SSH server address %q", address)
	}
	return net.JoinHostPort(address, config.DefaultSSHPort), nil
}

func validatedSSHAddress(host, port string) (string, error) {
	portNumber, err := strconv.Atoi(port)
	if host == "" || err != nil || portNumber < domain.MinimumRemotePort || portNumber > domain.MaximumPort {
		return "", fmt.Errorf("invalid SSH server port %q", port)
	}
	return net.JoinHostPort(host, port), nil
}

// recreateSSHClient attempts to establish a new ssh.Client when the existing
// connection breaks. It updates the ConnectionInfo in place if successful.
func (m *tunnelManager) recreateSSHClient(ctx context.Context, ci *ConnectionInfo) error {
	ci.reconnectMu.Lock()
	defer ci.reconnectMu.Unlock()
	return m.reconnectSSHClient(ctx, ci)
}

func (m *tunnelManager) reconnectSSHClient(ctx context.Context, ci *ConnectionInfo) error {
	sshServer, err := ensureServerAddress(ci.Config.Server)
	if err != nil {
		return err
	}
	clientConfig, err := newSSHClientConfig(ctx, ci.Config, ci.hostKeyPins, ci.passphrases)
	if err != nil {
		return err
	}
	client, err := dialSSHContext(ctx, sshServer, clientConfig)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		client.Close()
		return err
	}
	if !ci.replaceClient(client) {
		return context.Canceled
	}

	return nil
}

func newSSHClientConfig(ctx context.Context, entry configmanager.Entry, hostKeyPins *hostKeyPinStore, passphrases credentials.PassphraseStore) (*ssh.ClientConfig, error) {
	key, err := parsePrivateKey(ctx, entry, passphrases)
	if err != nil {
		return nil, err
	}
	server, err := ensureServerAddress(entry.Server)
	if err != nil {
		return nil, err
	}
	algorithms, err := hostKeyPins.algorithms(server)
	if err != nil {
		return nil, err
	}
	callback := func(_ string, _ net.Addr, hostKey ssh.PublicKey) error {
		return hostKeyPins.verify(server, hostKey)
	}
	return &ssh.ClientConfig{User: entry.User, Auth: []ssh.AuthMethod{ssh.PublicKeys(key)}, HostKeyCallback: callback, HostKeyAlgorithms: algorithms, Timeout: sshConnectionTimeout}, nil
}

func dialSSHContext(ctx context.Context, address string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
	connection, stopClose, err := dialSSHTransport(ctx, address, cfg.Timeout)
	if err != nil {
		return nil, err
	}
	defer stopClose()
	clientConn, channels, requests, err := ssh.NewClientConn(connection, address, cfg)
	if err != nil {
		connection.Close()
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		clientConn.Close()
		return nil, err
	}
	if err := connection.SetDeadline(time.Time{}); err != nil {
		clientConn.Close()
		return nil, err
	}
	return ssh.NewClient(clientConn, channels, requests), nil
}

func dialSSHTransport(ctx context.Context, address string, timeout time.Duration) (net.Conn, func() bool, error) {
	connection, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, config.TCPNetwork, address)
	if err != nil {
		return nil, nil, err
	}
	stopClose := context.AfterFunc(ctx, func() { _ = connection.Close() })
	deadline := time.Now().Add(timeout)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	if err := connection.SetDeadline(deadline); err != nil {
		stopClose()
		connection.Close()
		return nil, nil, err
	}
	return connection, stopClose, nil
}

// monitorTunnel keeps an established SSH session alive and recreates it when
// the network connection was invalidated while the machine was asleep. A
// local listener remains usable throughout the reconnect attempt.
func (m *tunnelManager) monitorTunnel(ctx context.Context, ci *ConnectionInfo) {
	ticker := time.NewTicker(sshMonitorInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.reconnectIfNeeded(ctx, ci)
		case <-ctx.Done():
			return
		}
	}
}

func (m *tunnelManager) reconnectIfNeeded(ctx context.Context, ci *ConnectionInfo) {
	client := ci.getClient()
	if client == nil || probeSSHClient(client) == nil || ctx.Err() != nil {
		return
	}
	if err := m.recreateSSHClient(ctx, ci); err != nil {
		log.Printf("failed to reconnect SSH tunnel on local port %d: %v", ci.LocalPort, err)
		return
	}
	log.Printf("reconnected SSH tunnel on local port %d", ci.LocalPort)
}

// probeSSHClient uses a bounded request so a half-open TCP connection cannot
// permanently block the monitor after resume. Replacing the client closes the
// old one and releases the request goroutine if the timeout fires.
func probeSSHClient(client *ssh.Client) error {
	result := make(chan error, probeResultCapacity)
	go func() {
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		result <- err
	}()

	select {
	case err := <-result:
		return err
	case <-time.After(sshProbeTimeout):
		return context.DeadlineExceeded
	}
}
func connectSSH(ctx context.Context, entry configmanager.Entry, address string, hostKeyPins *hostKeyPinStore, passphrases credentials.PassphraseStore) (*ssh.Client, error) {
	clientConfig, err := newSSHClientConfig(ctx, entry, hostKeyPins, passphrases)
	if err != nil {
		return nil, err
	}
	return dialSSHContext(ctx, address, clientConfig)
}
