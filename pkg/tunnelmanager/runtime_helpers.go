// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tunnelmanager

import (
	"fmt"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

const (
	missingConnectionByName = "Did not find any connection for configuration %s"
	missingConnectionByPort = "Did not find any connection on port %d"
	missingConnectionPort   = domain.UnavailablePort
)

func findConnection(connections SSHConnections, name string, localPort int32) (int, *ConnectionInfo) {
	if name == "" {
		port := int(localPort)
		return port, connections[port]
	}
	for port, connection := range connections {
		if connection.Config.Name == name {
			return port, connection
		}
	}
	return missingConnectionPort, nil
}

func missingConnection(name string, port int32) string {
	if name != "" {
		return fmt.Sprintf(missingConnectionByName, name)
	}
	return fmt.Sprintf(missingConnectionByPort, port)
}

func activeTunnelValues(connections SSHConnections) []domain.ActiveTunnel {
	active := make([]domain.ActiveTunnel, 0, len(connections))
	for port, connection := range connections {
		active = append(active, domain.ActiveTunnel{
			ConfigName: connection.Config.Name,
			LocalPort:  port,
			LocalAddr:  connection.LocalAddr,
			RemoteAddr: connection.RemoteAddr,
			Server:     connection.Config.Server,
			User:       connection.Config.User,
			Metrics:    connection.metrics,
		})
	}
	return active
}
