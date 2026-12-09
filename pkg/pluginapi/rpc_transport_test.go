// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"context"
	"errors"
	"net/rpc"
	"testing"
	"time"
)

type waitingPlugin struct {
	started chan struct{}
}

func (implementation *waitingPlugin) HandleHook(ctx context.Context, _ HookRequest) error {
	close(implementation.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestCancelHookCancelsPluginContext(t *testing.T) {
	implementation := &waitingPlugin{started: make(chan struct{})}
	server := &rpcServer{implementation: implementation, active: make(map[string]context.CancelFunc), pending: make(map[string]struct{})}
	completed := make(chan HookReply, 1)
	go serveHook(server, completed)
	awaitSignal(t, implementation.started)
	assertCancelAccepted(t, server)
	assertCancelledHook(t, completed)
}

func serveHook(server *rpcServer, completed chan<- HookReply) {
	var reply HookReply
	_ = server.HandleHook(HookRequest{RequestID: "call-1", Hook: HookAfterStart}, &reply)
	completed <- reply
}

func assertCancelAccepted(t *testing.T, server *rpcServer) {
	t.Helper()
	var reply CancelHookReply
	if err := server.CancelHook(CancelHookRequest{RequestID: "call-1"}, &reply); err != nil || !reply.Cancelled {
		t.Fatalf("CancelHook() = (%+v, %v), want cancelled", reply, err)
	}
}

func assertCancelledHook(t *testing.T, completed <-chan HookReply) {
	t.Helper()
	select {
	case reply := <-completed:
		if reply.ErrorKind != HookErrorPlugin || reply.Hook != HookAfterStart || reply.Message != context.Canceled.Error() {
			t.Fatalf("cancelled reply = %+v", reply)
		}
	case <-time.After(time.Second):
		t.Fatal("plugin hook did not observe cancellation")
	}
}

func awaitSignal(t *testing.T, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(time.Second):
		t.Fatal("plugin hook did not start")
	}
}

func TestHookReplyPreservesPluginFailureType(t *testing.T) {
	call := &rpc.Call{Reply: &HookReply{Hook: HookAfterStart, ErrorKind: HookErrorPlugin, Message: "listener failed"}}
	_, err := hookReply(call)
	var hookErr *HookError
	if !errors.As(err, &hookErr) || hookErr.Hook != HookAfterStart || hookErr.Message != "listener failed" {
		t.Fatalf("hookReply() error = %#v", err)
	}
}

func TestCancelHookBeforeRegistrationCancelsPluginContext(t *testing.T) {
	implementation := &waitingPlugin{started: make(chan struct{})}
	server := &rpcServer{implementation: implementation, active: make(map[string]context.CancelFunc), pending: make(map[string]struct{})}
	assertCancelAccepted(t, server)
	completed := make(chan HookReply, 1)
	go serveHook(server, completed)
	awaitSignal(t, implementation.started)
	assertCancelledHook(t, completed)
}
