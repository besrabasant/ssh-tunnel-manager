// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"context"
	"fmt"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
)

const pluginServiceName = "Plugin"

type rpcPlugin struct {
	plugin.NetRPCUnsupportedPlugin
	implementation TunnelPlugin
}

type rpcServer struct {
	implementation TunnelPlugin
}

type rpcClient struct {
	client *rpc.Client
}

func pluginSet(implementation TunnelPlugin) map[string]plugin.Plugin {
	return map[string]plugin.Plugin{"tunnel": &rpcPlugin{implementation: implementation}}
}

func (adapter *rpcPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &rpcServer{implementation: adapter.implementation}, nil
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
	if request.Hook == HookStatus {
		return server.status(reply)
	}
	if err := server.implementation.HandleHook(context.Background(), request); err != nil {
		reply.Message = err.Error()
	}
	return nil
}

// status dispatches HookStatus to plugins that implement ConnectionStatusProvider.
func (server *rpcServer) status(reply *HookReply) error {
	provider, ok := server.implementation.(ConnectionStatusProvider)
	if !ok {
		return nil
	}
	connections, err := provider.ConnectionStatuses(context.Background())
	if err != nil {
		reply.Message = err.Error()
		return nil
	}
	reply.Connections = connections
	return nil
}

func (client *rpcClient) send(request HookRequest) *rpc.Call {
	reply := &HookReply{}
	return client.client.Go(pluginServiceName+".HandleHook", request, reply, make(chan *rpc.Call, 1))
}
