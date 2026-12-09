// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginhost

import (
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

// mapConnectionStatuses adapts plugin SDK connection records to application values.
func mapConnectionStatuses(connections []pluginapi.ConnectionStatus) []application.TunnelConnectionStatus {
	statuses := make([]application.TunnelConnectionStatus, 0, len(connections))
	for _, connection := range connections {
		statuses = append(statuses, mapConnectionStatus(connection))
	}
	return statuses
}

// mapConnectionStatus converts one plugin SDK record to the application status model.
func mapConnectionStatus(connection pluginapi.ConnectionStatus) application.TunnelConnectionStatus {
	return application.TunnelConnectionStatus{ProfileName: connection.ProfileName, ContextName: connection.ContextName,
		Namespace: connection.Namespace, ResourceKind: string(connection.ResourceKind), ResourceName: connection.ResourceName,
		Address: connection.Address, LocalPort: connection.LocalPort, RemotePort: connection.RemotePort,
		State: application.TunnelConnectionState(connection.State)}
}
