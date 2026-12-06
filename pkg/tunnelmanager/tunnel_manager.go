// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/configmanager"
	"golang.org/x/crypto/ssh"
)

// ensureServerAddress appends the default SSH port if none is specified
func ensureServerAddress(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		if !strings.Contains(addr, ":") {
			return addr + ":" + config.DefaultSSHPort
		}
	}
	return addr
}

// recreateSSHClient attempts to establish a new ssh.Client when the existing
// connection breaks. It updates the ConnectionInfo in place if successful.
func (m *tunnelManager) recreateSSHClient(ci *ConnectionInfo, port int) error {
	ci.reconnectMu.Lock()
	defer ci.reconnectMu.Unlock()

	sshServer := ensureServerAddress(ci.Config.Server)

	privateKey, err := readPrivateKeyFile(ci.Config.KeyFile)
	if err != nil {
		return err
	}
	key, err := ssh.ParsePrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("couldn't parse private key %q: %v", ci.Config.KeyFile, err)
	}
	hostKeyCallback, err := knownHostsCallback()
	if err != nil {
		return err
	}
	cfg := &ssh.ClientConfig{
		User:            ci.Config.User,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(key)},
		HostKeyCallback: hostKeyCallback,
		Timeout:         10 * time.Second,
	}
	client, err := ssh.Dial("tcp", sshServer, cfg)
	if err != nil {
		return err
	}

	ci.replaceClient(client)

	return nil
}

// monitorTunnel keeps an established SSH session alive and recreates it when
// the network connection was invalidated while the machine was asleep. A
// local listener remains usable throughout the reconnect attempt.
func (m *tunnelManager) monitorTunnel(ctx context.Context, tunnelCtx context.Context, ci *ConnectionInfo, port int) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			client := ci.getClient()
			if client == nil {
				return
			}

			if err := probeSSHClient(client); err == nil {
				continue
			}

			select {
			case <-tunnelCtx.Done():
				return
			case <-ctx.Done():
				return
			default:
			}

			if err := m.recreateSSHClient(ci, port); err != nil {
				log.Printf("failed to reconnect SSH tunnel on local port %d: %v", port, err)
			} else {
				log.Printf("reconnected SSH tunnel on local port %d", port)
			}
		case <-tunnelCtx.Done():
			return
		case <-ctx.Done():
			return
		}
	}
}

// probeSSHClient uses a bounded request so a half-open TCP connection cannot
// permanently block the monitor after resume. Replacing the client closes the
// old one and releases the request goroutine if the timeout fires.
func probeSSHClient(client *ssh.Client) error {
	result := make(chan error, 1)
	go func() {
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		result <- err
	}()

	select {
	case err := <-result:
		return err
	case <-time.After(5 * time.Second):
		return context.DeadlineExceeded
	}
}

// tunnelManager manages multiple SSH tunnels
type tunnelManager struct {
	Mutex       sync.Mutex
	Connections SSHConnections
	shutdown    chan struct{}
	ResultChan  chan string
	ErrChan     chan error
}

func NewTunnelManager() TunnelManager {
	return &tunnelManager{
		Connections: make(SSHConnections),
		Mutex:       sync.Mutex{},
		shutdown:    make(chan struct{}),
	}
}

func (m *tunnelManager) CreateResultChannels() (chan string, chan error) {
	m.ResultChan = make(chan string, 1)
	m.ErrChan = make(chan error, 1)
	return m.ResultChan, m.ErrChan
}

func (m *tunnelManager) GetResultChan() <-chan string {
	return m.ResultChan
}

func (m *tunnelManager) GetErrChan() <-chan error {
	return m.ErrChan
}

func (m *tunnelManager) GetConnections() SSHConnections {
	return m.Connections
}

func (m *tunnelManager) Shutdown() {
	close(m.shutdown)
}

func (m *tunnelManager) StartTunneling(ctx context.Context, entry configmanager.Entry, localPort int, resultChan chan<- string, errChan chan<- error) {
	// Defer closing of this start request's communication channels
	defer close(resultChan)
	defer close(errChan)

	// Enable lock and ensure it's released on every exit path
	m.Mutex.Lock()
	defer m.Mutex.Unlock()

	// Close Existing connections
	if connInfo, exists := m.Connections[localPort]; exists {
		resultChan <- fmt.Sprint("Closing existing connection on port ", localPort, "\n")

		// If there's an existing connection on the same port, close it
		connInfo.Cancel() // Cancel the context of the existing connection
		if connInfo.Listener != nil {
			connInfo.StopListeners()
			connInfo.ClearConnection()
		}
	}

	// Initial status message
	resultChan <- "Starting tunnel setup...\n"

	// The SSH server to connect to. The address can contain a port.
	sshServer := entry.Server
	// The username to use when connecting
	sshUser := entry.User
	// The private key file to use for authentication
	keyFile := entry.KeyFile
	// The remote host and port to forward traffic to
	remoteAddress := fmt.Sprintf("%s:%d", entry.RemoteHost, entry.RemotePort)
	localAddress := fmt.Sprintf("%s:%d", "127.0.0.1", localPort)

	// Create new cancellation context for this connection
	tunnelCtx, cancel := context.WithCancel(ctx)
	m.Connections[localPort] = &ConnectionInfo{
		Listener:   nil, // This will be updated once the listener is set up
		Cancel:     cancel,
		RemoteAddr: remoteAddress,
		LocalAddr:  localAddress,
		Config:     entry,
	}

	setupSuccess := false
	defer func() {
		if !setupSuccess {
			cancel()
			delete(m.Connections, localPort)
		}
	}()

	// Check if the ssh server address specifies a port. And use 22 if not.
	_, _, serverReadErr := net.SplitHostPort(sshServer)
	if serverReadErr != nil {
		var addrErr *net.AddrError
		if errors.As(serverReadErr, &addrErr) {
			hasPort := strings.LastIndex(sshServer, ":") != -1
			if hasPort {
				errChan <- fmt.Errorf("bad ssh server address: %v", serverReadErr)
				return
			} else {
				resultChan <- fmt.Sprintf("SSH server %q specifies no port. Will use %s\n", sshServer, config.DefaultSSHPort)
				// Use 22 as a default ssh port.
				sshServer = sshServer + ":" + config.DefaultSSHPort
			}
		} else {
			errChan <- serverReadErr
		}
	}

	// Load the private key file
	privateKey, keyReadErr := readPrivateKeyFile(keyFile)
	if keyReadErr != nil {
		errChan <- keyReadErr
		return
	}

	key, keyParseErr := ssh.ParsePrivateKey(privateKey)
	if keyParseErr != nil {
		errChan <- fmt.Errorf("couldn't parse private key %q: %v", keyFile, keyParseErr)
		return
	}
	hostKeyCallback, hostKeyErr := knownHostsCallback()
	if hostKeyErr != nil {
		errChan <- hostKeyErr
		return
	}

	// Define timeout for SSH connection
	timeout := 10 * time.Second

	// Set up the SSH client config
	config := &ssh.ClientConfig{
		User: sshUser,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(key),
		},
		HostKeyCallback: hostKeyCallback,
		Timeout:         timeout,
	}

	// Connect to the SSH server
	resultChan <- fmt.Sprintf("Connecting to %q with a timeout of %s", sshServer, timeout)

	client, clientErr := ssh.Dial("tcp", sshServer, config)
	if clientErr != nil {
		errChan <- fmt.Errorf("couldn't connect to SSH server %q: %v", sshServer, clientErr)
		return
	}

	resultChan <- "\nConnected\n"

	// Set up the local listener
	var listener net.Listener
	var listenerErr error

	for attempts := 0; attempts < 5; attempts++ {
		// Forward the local port to the remote address
		listener, listenerErr = net.Listen("tcp", localAddress)
		if listenerErr == nil {
			break // Successfully bound to the port
		}
		time.Sleep(time.Second) // Wait before retrying
	}

	if listenerErr != nil {
		errChan <- fmt.Errorf("couldn't set up local listener after retries: %v", listenerErr)
		return
	}

	// Update the connections map with the actual listener
	currentConnInfo := m.Connections[localPort]
	currentConnInfo.Client = client
	currentConnInfo.Listener = listener
	m.Connections[localPort] = currentConnInfo

	setupSuccess = true

	resultChan <- "Local listener set up, ready to accept connections.\n"

	// Start accepting connections on the local listener
	resultChan <- fmt.Sprintf("Tunneling %q <==> %q through %q\n", localAddress, remoteAddress, sshServer)
	// Handle incoming connections on local port
	go m.forwardTunnel(ctx, tunnelCtx, remoteAddress, localPort)
	go m.monitorTunnel(ctx, tunnelCtx, currentConnInfo, localPort)
}

func (m *tunnelManager) forwardTunnel(ctx context.Context, tunnelCtx context.Context, remoteAddress string, localPort int) {
	m.Mutex.Lock()
	currentConnInfo, exists := m.Connections[localPort]
	m.Mutex.Unlock()

	if !exists || currentConnInfo.Listener == nil {
		log.Println("No listener found, returning")
		return
	}

	for {
		select {
		case <-m.shutdown:
			m.Mutex.Lock()
			for _, connInfo := range m.Connections {
				if connInfo.Client != nil {
					connInfo.ClearConnection()
				}
			}
			m.Connections = make(SSHConnections) // Clear all connections
			m.Mutex.Unlock()
			return

		case <-tunnelCtx.Done():
			m.Mutex.Lock()
			currentConnInfo.Cancel()
			delete(m.Connections, localPort)
			m.Mutex.Unlock()
			return // Exit the loop and goroutine
		case <-ctx.Done():
			// Additional cleanup if needed
			return // Usually signifies the parent context was cancelled
		default:
			m.Mutex.Lock()
			if currentConnInfo.Listener == nil {
				m.Mutex.Unlock()
				log.Printf("Listener is not available or connection info does not exist for port %d", localPort)
				return
			}
			m.Mutex.Unlock()

			localConn, err := currentConnInfo.Listener.Accept()
			if err != nil {
				// If we receive an error due to the listener being closed, gracefully exit the loop
				if errors.Is(err, net.ErrClosed) {
					currentConnInfo.Cancel()
					m.Mutex.Lock()
					delete(m.Connections, localPort)
					m.Mutex.Unlock()
					return
				}
				log.Printf("Failed to accept local connection: %v", err)
				continue
			}

			m.Mutex.Lock()
			currentConnInfo.AddConnection(localConn)
			m.Mutex.Unlock()

			// Start the SSH tunnel for each incoming connection
			go func(localConn net.Conn) {
				client := currentConnInfo.getClient()
				if client == nil {
					localConn.Close()
					return
				}
				remoteConn, err := client.Dial("tcp", remoteAddress)
				if err != nil {
					log.Printf("error dialing remote address %s: %v", remoteAddress, err)
					if recErr := m.recreateSSHClient(currentConnInfo, localPort); recErr != nil {
						log.Printf("failed to recreate ssh client: %v", recErr)
						localConn.Close()
						return
					}
					client = currentConnInfo.getClient()
					if client == nil {
						localConn.Close()
						return
					}
					remoteConn, err = client.Dial("tcp", remoteAddress)
					if err != nil {
						log.Printf("error dialing remote address %s after reconnect: %v", remoteAddress, err)
						localConn.Close()
						return
					}
				}

				runTunnel(localConn, remoteConn)
			}(localConn)
		}
	}
}
