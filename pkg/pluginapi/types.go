// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package pluginapi defines the versioned hook contract for external sshtm plugins.
package pluginapi

import "context"

// HookErrorKind classifies failures returned by plugin hook implementations.
type HookErrorKind string

// Supported plugin-reported error categories.
const (
	// HookErrorPlugin indicates the plugin handled the RPC but the hook itself failed.
	HookErrorPlugin HookErrorKind = "plugin"
)

// HookError describes an application-level hook failure returned by a plugin.
type HookError struct {
	// Kind classifies the failure reported by the plugin.
	Kind HookErrorKind
	// Hook identifies the operation that failed.
	Hook Hook
	// Message contains the plugin's error text.
	Message string
}

// Error returns the plugin's hook failure message.
func (err *HookError) Error() string { return err.Message }

// Hook identifies a tunnel lifecycle point delivered to a plugin process.
type Hook string

// Stable hook names exchanged between sshtm and external plugins.
const (
	// HookBeforeStart runs before the SSH runtime starts the tunnel.
	HookBeforeStart Hook = "before_start"
	// HookAfterStart runs after the SSH runtime registers the tunnel.
	HookAfterStart Hook = "after_start"
	// HookBeforeStop runs before the SSH runtime stops the tunnel.
	HookBeforeStop Hook = "before_stop"
	// HookAfterStop runs after the SSH runtime has stopped the tunnel.
	HookAfterStop Hook = "after_stop"
	// HookFailure reports a rolled-back start or stop attempt that left the tunnel active.
	HookFailure Hook = "failure"
	// HookStatus asks a plugin to report its active managed connections.
	HookStatus Hook = "status"
)

// ConnectionState describes whether a plugin-managed connection is starting, running, or stopped.
type ConnectionState string

// Stable states returned by plugin status hooks.
const (
	// ConnectionStarting indicates the plugin has reserved a profile but its listeners are not ready.
	ConnectionStarting ConnectionState = "starting"
	// ConnectionRunning indicates the plugin's local forward workers are active.
	ConnectionRunning ConnectionState = "running"
	// ConnectionStopped indicates the plugin's forward workers have exited.
	ConnectionStopped ConnectionState = "stopped"
)

// ConnectionKind identifies the Kubernetes resource behind one plugin-managed connection.
type ConnectionKind string

// Stable resource kinds returned by plugin status hooks.
const (
	// ConnectionService identifies a Kubernetes Service forward.
	ConnectionService ConnectionKind = "service"
	// ConnectionPod identifies a direct Kubernetes Pod forward.
	ConnectionPod ConnectionKind = "pod"
	// ConnectionSelector identifies a forward selected by a Kubernetes label query.
	ConnectionSelector ConnectionKind = "selector"
)

// ConnectionStatus describes one plugin-managed local-to-remote port forward.
type ConnectionStatus struct {
	ProfileName  string          // ProfileName identifies the associated SSH profile.
	ContextName  string          // ContextName identifies the kubeconfig context.
	Namespace    string          // Namespace identifies the Kubernetes namespace.
	ResourceKind ConnectionKind  // ResourceKind and ResourceName identify the forward target.
	ResourceName string          // ResourceName identifies the configured service, pod, or selector.
	Address      string          // Address is the local bind address.
	LocalPort    string          // LocalPort is the listener port on this host.
	RemotePort   string          // RemotePort is the Kubernetes target port.
	State        ConnectionState // State describes whether the forward workers are active.
}

// TunnelSession contains the tunnel data available to external plugins.
type TunnelSession struct {
	// ProfileName identifies the associated SSH profile.
	ProfileName string
	// RequestedLocalPort is the local port requested before startup.
	RequestedLocalPort int
	// ActiveLocalPort is the local port registered by the SSH runtime.
	ActiveLocalPort int
	// ActiveAddress is the local listen address registered by the runtime.
	ActiveAddress string
}

// HookRequest carries one lifecycle notification to a plugin.
type HookRequest struct {
	// RequestID identifies this call so a timed-out client can cancel it.
	RequestID string
	// Hook is the lifecycle event being delivered.
	Hook Hook
	// Session contains tunnel identity and bound-port information.
	Session TunnelSession
	// Cause contains the related error text for failure and after-stop hooks.
	Cause string
}

// HookReply transports a hook failure over the plugin RPC connection.
type HookReply struct {
	// Hook identifies the operation that produced this reply.
	Hook Hook
	// ErrorKind distinguishes plugin hook errors from RPC/process failures.
	ErrorKind HookErrorKind
	// Message contains a plugin hook error, or an empty string on success.
	Message string
	// Connections contains the result of a HookStatus request.
	Connections []ConnectionStatus
}

// CancelHookRequest identifies one outstanding hook call to cancel.
type CancelHookRequest struct {
	// RequestID matches HookRequest.RequestID.
	RequestID string
}

// CancelHookReply reports whether a matching in-flight hook was cancelled.
type CancelHookReply struct {
	Cancelled bool
}

// TunnelPlugin handles lifecycle hooks for its installed plugin instance.
type TunnelPlugin interface {
	HandleHook(context.Context, HookRequest) error
}

// ConnectionStatusProvider optionally supplies details for a plugin's active connections.
type ConnectionStatusProvider interface {
	ConnectionStatuses(context.Context) ([]ConnectionStatus, error)
}
