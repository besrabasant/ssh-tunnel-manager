// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/credentials"
	"golang.org/x/crypto/ssh"
)

// SSH Connection info
type ConnectionInfo struct {
	Client        *ssh.Client         // Pointer to an ssh.Client which manages the SSH connection
	Listener      net.Listener        // Network listener for the local side of the SSH tunnel
	LocalAddr     string              // Local address where the tunnel's listener is bound
	RemoteAddr    string              // Remote address to which the tunnel connects
	LocalPort     int                 // Bound local TCP port used as the manager key
	Connections   []net.Conn          // Slice of net.Conn representing active connections over this tunnel
	Config        configmanager.Entry // Configuration entry, assuming this is a struct from the 'configmanager' package
	Cancel        func()              // Function to call to cleanly shutdown or cancel the tunnel/connection
	stateMu       sync.RWMutex
	reconnectMu   sync.Mutex
	closed        bool
	hostKeyPins   *hostKeyPinStore
	passphrases   credentials.PassphraseStore
	startedAt     time.Time
	bytesSent     atomic.Uint64
	bytesReceived atomic.Uint64
	metrics       domain.TunnelMetrics
}

func (c *ConnectionInfo) getClient() *ssh.Client {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.Client
}

// replaceClient swaps the SSH client without racing with tunnel goroutines
// that are using the current client. The old client is closed after the swap
// so connections that survived the network transition cannot linger.
func (c *ConnectionInfo) replaceClient(client *ssh.Client) bool {
	c.stateMu.Lock()
	if c.closed {
		c.stateMu.Unlock()
		_ = client.Close()
		return false
	}
	old := c.Client
	c.Client = client
	c.stateMu.Unlock()

	if old != nil && old != client {
		_ = old.Close()
	}
	return true
}

// Add new connection
func (c *ConnectionInfo) AddConnection(conn net.Conn) {
	c.stateMu.Lock()
	if c.closed {
		c.stateMu.Unlock()
		_ = conn.Close()
		return
	}
	defer c.stateMu.Unlock()
	c.Connections = append(c.Connections, conn)
}

// GetListener returns the current local listener under the connection lock.
func (c *ConnectionInfo) GetListener() net.Listener {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.Listener
}

// SetListener publishes the bound local listener before SSH setup begins.
func (c *ConnectionInfo) SetListener(listener net.Listener) {
	c.stateMu.Lock()
	if c.closed {
		c.stateMu.Unlock()
		_ = listener.Close()
		return
	}
	c.Listener = listener
	c.stateMu.Unlock()
}

// SetClientAndListener publishes a fully established tunnel to its workers.
func (c *ConnectionInfo) SetClientAndListener(client *ssh.Client, listener net.Listener) bool {
	c.stateMu.Lock()
	if c.closed {
		c.stateMu.Unlock()
		_ = client.Close()
		if listener != nil {
			_ = listener.Close()
		}
		return false
	}
	c.Client = client
	c.Listener = listener
	c.startedAt = time.Now()
	c.stateMu.Unlock()
	return true
}

// metricsSnapshot returns live counts and byte totals without exposing mutable state.
func (c *ConnectionInfo) metricsSnapshot() domain.TunnelMetrics {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return domain.TunnelMetrics{
		OpenConnections: len(c.Connections), BytesSent: c.bytesSent.Load(),
		BytesReceived: c.bytesReceived.Load(), StartedAt: c.startedAt,
	}
}

func (c *ConnectionInfo) StopClient() {
	c.stateMu.Lock()
	client := c.Client
	c.Client = nil
	c.stateMu.Unlock()

	if client != nil {
		if err := client.Close(); err != nil {
			fmt.Printf("Error closing SSH client: %v\n", err)
		}
	}
}

func (c *ConnectionInfo) StopListeners() {
	c.stateMu.Lock()
	listener := c.Listener
	c.Listener = nil
	c.stateMu.Unlock()
	if listener != nil {
		if err := listener.Close(); err != nil {
			fmt.Println("Error closing listener:", err)
		}
	}
}

func (c *ConnectionInfo) KillAllConnections() {
	c.stateMu.Lock()
	connections := append([]net.Conn(nil), c.Connections...)
	c.Connections = nil
	c.stateMu.Unlock()
	for _, conn := range connections {
		if err := conn.Close(); err != nil {
			fmt.Println("Failed to close connection:", err)
		}
	}
}

// RemoveConnection forgets and closes one forwarded local connection.
func (c *ConnectionInfo) RemoveConnection(connection net.Conn) {
	c.stateMu.Lock()
	for index, current := range c.Connections {
		if current == connection {
			c.Connections = append(c.Connections[:index], c.Connections[index+1:]...)
			break
		}
	}
	c.stateMu.Unlock()
	_ = connection.Close()
}

// Method to clear all connections safely and effectively
func (c *ConnectionInfo) ClearConnection() {
	c.stateMu.Lock()
	if c.closed {
		c.stateMu.Unlock()
		return
	}
	c.closed = true
	c.stateMu.Unlock()
	if c.Cancel != nil {
		c.Cancel()
	}
	c.StopClient()         // Ensures all connections are closed first
	c.StopListeners()      // Ensures all connections are closed first
	c.KillAllConnections() // Ensures all connections are closed first
}
