// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
)

const (
	// startResultCapacity buffers the startup status and success messages.
	startResultCapacity = 2
	// startErrorCapacity buffers one startup failure.
	startErrorCapacity = 1
)

// tunnelManager owns tunnel state and provides immutable connection snapshots.
type tunnelManager struct {
	mu          sync.RWMutex
	Connections SSHConnections
	closed      bool
	persistMu   sync.Mutex
	hostKeyPins *hostKeyPinStore
	passphrases credentials.PassphraseStore
}

// NewTunnelManager creates an empty tunnel manager.
func NewTunnelManager() TunnelManager {
	return NewTunnelManagerWithConfigDir(config.DefaultConfigDir)
}

// NewTunnelManagerWithConfigDir creates a manager using the application's host-key pin store.
func NewTunnelManagerWithConfigDir(configDir string) TunnelManager {
	return NewTunnelManagerWithConfigDirAndPassphraseStore(configDir, credentials.NewSystemPassphraseStore())
}

// NewTunnelManagerWithConfigDirAndPassphraseStore creates a manager with injected credential storage.
func NewTunnelManagerWithConfigDirAndPassphraseStore(configDir string, store credentials.PassphraseStore) TunnelManager {
	return &tunnelManager{Connections: make(SSHConnections), hostKeyPins: &hostKeyPinStore{configDir: configDir}, passphrases: store}
}

// CreateResultChannels returns request-local channels for one startup attempt.
func (m *tunnelManager) CreateResultChannels() (chan string, chan error) {
	return make(chan string, startResultCapacity), make(chan error, startErrorCapacity)
}

// GetConnections returns stable profile snapshots without exposing manager state.
func (m *tunnelManager) GetConnections() SSHConnections {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return connectionSnapshots(m.Connections)
}

// StopConnection removes and closes a tunnel only if its name still matches.
func (m *tunnelManager) StopConnection(port int, name string) bool {
	connection, ok := m.removeConnection(port, name)
	if ok {
		connection.ClearConnection()
	}
	return ok
}

// Shutdown stops all tunnels and rejects future starts.
func (m *tunnelManager) Shutdown() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	connections := m.Connections
	m.Connections = make(SSHConnections)
	m.closed = true
	m.mu.Unlock()
	clearConnections(connections)
}

// StartTunneling creates a local listener and establishes its verified SSH session.
func (m *tunnelManager) StartTunneling(ctx context.Context, entry configmanager.Entry, localPort int, resultChan chan<- string, errChan chan<- error) {
	defer close(resultChan)
	defer close(errChan)
	resultChan <- "Starting tunnel setup...\n"
	if err := m.startTunnel(ctx, entry, localPort, resultChan); err != nil {
		errChan <- err
	}
}

func (m *tunnelManager) startTunnel(ctx context.Context, entry configmanager.Entry, requestedPort int, results chan<- string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("invalid tunnel configuration: %w", err)
	}
	sshServer, err := ensureServerAddress(entry.Server)
	if err != nil {
		return err
	}
	remoteAddress := net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))
	listener, err := net.Listen(config.TCPNetwork, net.JoinHostPort(config.DefaultLocalHost, strconv.Itoa(requestedPort)))
	if err != nil {
		return fmt.Errorf("listen for local tunnel: %w", err)
	}
	return m.establishTunnel(ctx, entry, sshServer, remoteAddress, listener, results)
}

func (m *tunnelManager) establishTunnel(ctx context.Context, entry configmanager.Entry, sshServer, remoteAddress string, listener net.Listener, results chan<- string) error {
	port := listener.Addr().(*net.TCPAddr).Port
	localAddress := listener.Addr().String()
	connection, setupCtx, cancelSetup, tunnelCtx := newTunnelConnection(ctx, entry, port, localAddress, remoteAddress, listener, m.hostKeyPins, m.passphrases)
	if err := m.registerConnection(port, connection); err != nil {
		connection.ClearConnection()
		return err
	}
	setupComplete := false
	defer m.cleanupFailedStart(port, connection, &setupComplete)
	if err := connectTunnel(setupCtx, entry, sshServer, connection); err != nil {
		return err
	}
	cancelSetup()
	setupComplete = true
	results <- fmt.Sprintf("Tunneling %q <==> %q through %q\n", localAddress, remoteAddress, sshServer)
	m.startTunnelWorkers(tunnelCtx, connection)
	return nil
}

func newTunnelConnection(ctx context.Context, entry configmanager.Entry, port int, localAddress, remoteAddress string, listener net.Listener, hostKeyPins *hostKeyPinStore, passphrases credentials.PassphraseStore) (*ConnectionInfo, context.Context, context.CancelFunc, context.Context) {
	setupCtx, cancelSetup := context.WithCancel(ctx)
	tunnelCtx, cancelTunnel := context.WithCancel(context.Background())
	connection := &ConnectionInfo{LocalPort: port, LocalAddr: localAddress, RemoteAddr: remoteAddress, Config: entry, Cancel: func() { cancelSetup(); cancelTunnel() }, hostKeyPins: hostKeyPins, passphrases: passphrases}
	connection.SetListener(listener)
	return connection, setupCtx, cancelSetup, tunnelCtx
}

func connectTunnel(ctx context.Context, entry configmanager.Entry, server string, connection *ConnectionInfo) error {
	client, err := connectSSH(ctx, entry, server, connection.hostKeyPins, connection.passphrases)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		client.Close()
		return err
	}
	if !connection.SetClientAndListener(client, connection.GetListener()) {
		return context.Canceled
	}
	return nil
}

// registerConnection atomically enforces unique ports and active profile names.
func (m *tunnelManager) registerConnection(port int, connection *ConnectionInfo) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrTunnelManagerShuttingDown
	}
	if _, exists := m.Connections[port]; exists {
		return fmt.Errorf("tunnel already exists on local port %d", port)
	}
	if name := connection.Config.Name; name != "" && m.hasConnectionForConfig(name) {
		return fmt.Errorf("tunnel for configuration %q is already active", name)
	}
	m.Connections[port] = connection
	return nil
}

// hasConnectionForConfig checks registered tunnels while the manager lock is held.
func (m *tunnelManager) hasConnectionForConfig(name string) bool {
	for _, connection := range m.Connections {
		if connection.Config.Name == name {
			return true
		}
	}
	return false
}

func (m *tunnelManager) removeConnection(port int, name string) (*ConnectionInfo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	connection, exists := m.Connections[port]
	if !exists || (name != "" && connection.Config.Name != name) {
		return nil, false
	}
	delete(m.Connections, port)
	return connection, true
}

func (m *tunnelManager) removeConnectionIfCurrent(port int, expected *ConnectionInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Connections[port] == expected {
		delete(m.Connections, port)
	}
}

func (m *tunnelManager) cleanupFailedStart(port int, connection *ConnectionInfo, complete *bool) {
	if !*complete {
		connection.ClearConnection()
		m.removeConnectionIfCurrent(port, connection)
	}
}
