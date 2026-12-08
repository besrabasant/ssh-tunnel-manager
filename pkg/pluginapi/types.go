// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package pluginapi defines the versioned hook contract for external sshtm plugins.
package pluginapi

import "context"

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
)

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
	// Hook is the lifecycle event being delivered.
	Hook Hook
	// Session contains tunnel identity and bound-port information.
	Session TunnelSession
	// Cause contains the related error text for failure and after-stop hooks.
	Cause string
}

// HookReply transports a hook failure over the plugin RPC connection.
type HookReply struct {
	// Message contains a plugin hook error, or an empty string on success.
	Message string
}

// TunnelPlugin handles lifecycle hooks for its installed plugin instance.
type TunnelPlugin interface {
	HandleHook(context.Context, HookRequest) error
}
