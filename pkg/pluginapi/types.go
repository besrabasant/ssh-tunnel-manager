// SPDX-License-Identifier: MIT
// Version: 1.0.0

// Package pluginapi defines the versioned hook contract for external sshtm plugins.
package pluginapi

import "context"

// Hook identifies a tunnel lifecycle point delivered to a plugin process.
type Hook string

// Stable hook names exchanged between sshtm and external plugins.
const (
	HookBeforeStart Hook = "before_start"
	HookAfterStart  Hook = "after_start"
	HookBeforeStop  Hook = "before_stop"
	HookAfterStop   Hook = "after_stop"
	HookFailure     Hook = "failure"
)

// TunnelSession contains the tunnel data available to external plugins.
type TunnelSession struct {
	ProfileName        string
	RequestedLocalPort int
	ActiveLocalPort    int
	ActiveAddress      string
}

// HookRequest carries one lifecycle notification to a plugin.
type HookRequest struct {
	Hook    Hook
	Session TunnelSession
	Cause   string
}

// HookReply transports a hook failure over the plugin RPC connection.
type HookReply struct {
	Message string
}

// TunnelPlugin handles lifecycle hooks for its installed plugin instance.
type TunnelPlugin interface {
	HandleHook(context.Context, HookRequest) error
}
