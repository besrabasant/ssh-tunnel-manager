// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"context"
	"fmt"
	"net/rpc"
	"sync"

	"github.com/hashicorp/go-plugin"
)

const pluginServiceName = "Plugin"

type rpcPlugin struct {
	plugin.NetRPCUnsupportedPlugin
	implementation TunnelPlugin
}

type rpcServer struct {
	implementation TunnelPlugin
	activeMu       sync.Mutex                    // activeMu protects the in-flight cancellation table.
	active         map[string]context.CancelFunc // active maps request IDs to hook cancellation functions.
	pending        map[string]struct{}           // pending retains cancellation that races hook registration.
}

type rpcClient struct {
	client *rpc.Client
}

func pluginSet(implementation TunnelPlugin) map[string]plugin.Plugin {
	return map[string]plugin.Plugin{"tunnel": &rpcPlugin{implementation: implementation}}
}

func (adapter *rpcPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &rpcServer{implementation: adapter.implementation, active: make(map[string]context.CancelFunc), pending: make(map[string]struct{})}, nil
}

func (adapter *rpcPlugin) Client(_ *plugin.MuxBroker, client *rpc.Client) (interface{}, error) {
	return &rpcClient{client: client}, nil
}

func dispensePlugin(client *plugin.Client) (*rpcClient, error) {
	connection, err := client.Client()
	if err != nil {
		return nil, err
	}
	dispensed, err := connection.Dispense("tunnel")
	if err != nil {
		return nil, err
	}
	remote, ok := dispensed.(*rpcClient)
	if !ok {
		return nil, fmt.Errorf("unexpected plugin client implementation %T", dispensed)
	}
	return remote, nil
}

func (server *rpcServer) HandleHook(request HookRequest, reply *HookReply) error {
	reply.Hook = request.Hook
	ctx, finish, err := server.begin(request.RequestID)
	if err != nil {
		setHookError(reply, request.Hook, err)
		return nil
	}
	defer finish()
	return server.handle(ctx, request, reply)
}

func (server *rpcServer) handle(ctx context.Context, request HookRequest, reply *HookReply) error {
	if request.Hook == HookStatus {
		return server.status(ctx, request.Hook, reply)
	}
	if err := server.implementation.HandleHook(ctx, request); err != nil {
		setHookError(reply, request.Hook, err)
	}
	return nil
}

// status dispatches HookStatus to plugins that implement ConnectionStatusProvider.
func (server *rpcServer) status(ctx context.Context, hook Hook, reply *HookReply) error {
	provider, ok := server.implementation.(ConnectionStatusProvider)
	if !ok {
		return nil
	}
	connections, err := provider.ConnectionStatuses(ctx)
	if err != nil {
		setHookError(reply, hook, err)
		return nil
	}
	reply.Connections = connections
	return nil
}

// begin creates a cancellable context and registers the request when it has an ID.
func (server *rpcServer) begin(id string) (context.Context, func(), error) {
	ctx, cancel := context.WithCancel(context.Background())
	if id == "" {
		return ctx, cancel, nil
	}
	cancelled, err := server.register(id, cancel)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	if cancelled {
		cancel()
	}
	return ctx, func() { server.unregister(id, cancel) }, nil
}

// register rejects request ID reuse while an earlier hook is still active.
func (server *rpcServer) register(id string, cancel context.CancelFunc) (bool, error) {
	server.activeMu.Lock()
	defer server.activeMu.Unlock()
	if _, exists := server.active[id]; exists {
		return false, fmt.Errorf("duplicate plugin request ID %q", id)
	}
	_, cancelled := server.pending[id]
	delete(server.pending, id)
	server.active[id] = cancel
	return cancelled, nil
}

// unregister removes a completed request and releases its context resources.
func (server *rpcServer) unregister(id string, cancel context.CancelFunc) {
	server.activeMu.Lock()
	delete(server.active, id)
	server.activeMu.Unlock()
	cancel()
}

// CancelHook cancels the plugin operation associated with a request ID.
func (server *rpcServer) CancelHook(request CancelHookRequest, reply *CancelHookReply) error {
	server.activeMu.Lock()
	cancel := server.active[request.RequestID]
	if cancel == nil {
		server.pending[request.RequestID] = struct{}{}
	}
	server.activeMu.Unlock()
	if cancel != nil {
		cancel()
	}
	reply.Cancelled = true
	return nil
}

// setHookError encodes plugin-reported failures separately from transport errors.
func setHookError(reply *HookReply, hook Hook, err error) {
	reply.Hook = hook
	reply.ErrorKind = HookErrorPlugin
	reply.Message = err.Error()
}

func (client *rpcClient) send(request HookRequest) *rpc.Call {
	reply := &HookReply{}
	return client.client.Go(pluginServiceName+".HandleHook", request, reply, make(chan *rpc.Call, 1))
}

func (client *rpcClient) cancel(request CancelHookRequest) *rpc.Call {
	reply := &CancelHookReply{}
	return client.client.Go(pluginServiceName+".CancelHook", request, reply, make(chan *rpc.Call, 1))
}
