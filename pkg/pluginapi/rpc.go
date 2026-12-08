// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"context"
	"errors"
	"net/rpc"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/hashicorp/go-plugin"
)

const (
	// protocolVersion increments when the external hook wire contract changes incompatibly.
	protocolVersion = 1
	// pluginConfigDirEnv identifies the installed plugin's private settings directory.
	pluginConfigDirEnv = "SSHTM_PLUGIN_CONFIG_DIR"
	pluginStartTimeout = 10 * time.Second
)

var handshake = plugin.HandshakeConfig{
	ProtocolVersion:  protocolVersion,
	MagicCookieKey:   "SSHTM_PLUGIN",
	MagicCookieValue: "TUNNEL_HOOKS_V1",
}

// ConfigDir returns the private settings directory supplied by sshtm to this plugin.
func ConfigDir() string { return os.Getenv(pluginConfigDirEnv) }

// Serve publishes an implementation as an external sshtm hook plugin.
func Serve(implementation TunnelPlugin) {
	plugin.Serve(&plugin.ServeConfig{HandshakeConfig: handshake, Plugins: pluginSet(implementation)})
}

// Client manages one external plugin process and its hook RPC connection.
type Client struct {
	process *plugin.Client
	remote  *rpcClient
}

// NewClient starts an installed plugin and connects using the hook protocol.
func NewClient(executable, configDir string) (*Client, error) {
	process := plugin.NewClient(clientConfig(executable, configDir))
	return connectClient(process)
}

func connectClient(process *plugin.Client) (*Client, error) {
	remote, err := dispensePlugin(process)
	if err != nil {
		process.Kill()
		return nil, err
	}
	return &Client{process: process, remote: remote}, nil
}

func clientConfig(executable, configDir string) *plugin.ClientConfig {
	return &plugin.ClientConfig{
		HandshakeConfig:  handshake,
		Plugins:          pluginSet(nil),
		Cmd:              pluginCommand(executable, pluginEnvironment(configDir)),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolNetRPC},
		StartTimeout:     pluginStartTimeout,
	}
}

func pluginEnvironment(configDir string) []string {
	prefix := pluginConfigDirEnv + "="
	environment := os.Environ()
	for index := 0; index < len(environment); index++ {
		if strings.HasPrefix(environment[index], prefix) {
			environment = append(environment[:index], environment[index+1:]...)
			index--
		}
	}
	return append(environment, prefix+configDir)
}

func pluginCommand(executable string, environment []string) *exec.Cmd {
	command := exec.Command(executable)
	command.Env = environment
	return command
}

// HandleHook sends one lifecycle event to the external plugin process.
func (client *Client) HandleHook(ctx context.Context, request HookRequest) error {
	call := client.remoteCall(request)
	return waitHookReply(ctx, client.process, call)
}

// ConnectionStatuses requests the plugin's active connection details through HookStatus.
func (client *Client) ConnectionStatuses(ctx context.Context) ([]ConnectionStatus, error) {
	call := client.remoteCall(HookRequest{Hook: HookStatus})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case completed := <-call.Done:
		return connectionStatusReply(completed)
	}
}

func (client *Client) remoteCall(request HookRequest) *rpc.Call {
	return client.remote.send(request)
}

// Close terminates the plugin process and releases its resources.
func (client *Client) Close() error {
	client.process.Kill()
	return nil
}

// Running reports whether the external plugin process has exited.
func (client *Client) Running() bool { return !client.process.Exited() }

func waitHookReply(ctx context.Context, process *plugin.Client, call *rpc.Call) error {
	select {
	case <-ctx.Done():
		process.Kill()
		return ctx.Err()
	case completed := <-call.Done:
		return hookReplyError(completed)
	}
}

func hookReplyError(call *rpc.Call) error {
	if call.Error != nil {
		return call.Error
	}
	reply := call.Reply.(*HookReply)
	if reply.Message != "" {
		return errors.New(reply.Message)
	}
	return nil
}

// connectionStatusReply converts one RPC response into the plugin status contract.
func connectionStatusReply(call *rpc.Call) ([]ConnectionStatus, error) {
	if call.Error != nil {
		return nil, call.Error
	}
	reply := call.Reply.(*HookReply)
	if reply.Message != "" {
		return nil, errors.New(reply.Message)
	}
	return reply.Connections, nil
}
