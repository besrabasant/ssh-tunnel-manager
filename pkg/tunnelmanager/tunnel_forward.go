// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"

	"github.com/besrabasant/ssh-tunnel-manager/config"
)

func (m *tunnelManager) startTunnelWorkers(ctx context.Context, connection *ConnectionInfo) {
	go m.forwardTunnel(ctx, connection)
	go m.monitorTunnel(ctx, connection)
}

func (m *tunnelManager) forwardTunnel(ctx context.Context, connection *ConnectionInfo) {
	defer connection.ClearConnection()
	defer m.removeConnectionIfCurrent(connection.LocalPort, connection)
	listener := connection.GetListener()
	for ctx.Err() == nil && listener != nil {
		localConnection, err := listener.Accept()
		if err != nil {
			if !errors.Is(err, net.ErrClosed) && ctx.Err() == nil {
				log.Printf("failed to accept local tunnel connection: %v", err)
				continue
			}
			return
		}
		connection.AddConnection(localConnection)
		go m.forwardConnection(ctx, connection, localConnection)
	}
}

func (m *tunnelManager) forwardConnection(ctx context.Context, connection *ConnectionInfo, local net.Conn) {
	defer connection.RemoveConnection(local)
	remote, err := m.dialRemote(ctx, connection)
	if err != nil {
		log.Printf("forward tunnel connection: %v", err)
		local.Close()
		return
	}
	runTunnel(local, remote, connection)
}

func (m *tunnelManager) dialRemote(ctx context.Context, connection *ConnectionInfo) (net.Conn, error) {
	client := connection.getClient()
	if client == nil {
		return nil, ErrSSHClientUnavailable
	}
	remote, err := client.Dial(config.TCPNetwork, connection.RemoteAddr)
	if err == nil {
		return remote, nil
	}
	if err := m.recreateSSHClient(ctx, connection); err != nil {
		return nil, fmt.Errorf("reconnect SSH client: %w", err)
	}
	return dialSSHClient(connection)
}

func dialSSHClient(connection *ConnectionInfo) (net.Conn, error) {
	client := connection.getClient()
	if client == nil {
		return nil, ErrSSHClientUnavailable
	}
	return client.Dial(config.TCPNetwork, connection.RemoteAddr)
}
func connectionSnapshots(connections SSHConnections) SSHConnections {
	snapshots := make(SSHConnections, len(connections))
	for port, connection := range connections {
		snapshots[port] = &ConnectionInfo{
			LocalPort: connection.LocalPort, LocalAddr: connection.LocalAddr, RemoteAddr: connection.RemoteAddr,
			Config: connection.Config, metrics: connection.metricsSnapshot(),
		}
	}
	return snapshots
}

func clearConnections(connections SSHConnections) {
	for _, connection := range connections {
		connection.ClearConnection()
	}
}
