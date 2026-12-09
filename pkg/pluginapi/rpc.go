// SPDX-License-Identifier: MIT
// Version: 1.0.0

package pluginapi

import (
	"context"
	"net/rpc"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hashicorp/go-plugin"
)

const (
	// ProtocolVersion increments when the external hook wire contract changes incompatibly.
	ProtocolVersion = 1
	// pluginConfigDirEnv identifies the installed plugin's private settings directory.
	pluginConfigDirEnv = "SSHTM_PLUGIN_CONFIG_DIR"
	// pluginStartTimeout bounds plugin process startup.
	pluginStartTimeout = 10 * time.Second
	// pluginCancelGrace bounds cooperative cancellation before process termination.
	pluginCancelGrace = 2 * time.Second
)

var standardPluginEnvironment = []string{
	"HOME", "PATH", "TMPDIR", "TMP", "TEMP", "XDG_CONFIG_HOME", "XDG_CACHE_HOME",
	"XDG_RUNTIME_DIR", "KUBECONFIG", "SSL_CERT_FILE", "SSL_CERT_DIR", "HTTP_PROXY",
	"HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy", "LANG", "LC_ALL",
}

var handshake = plugin.HandshakeConfig{
	ProtocolVersion:  ProtocolVersion,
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
	process  *plugin.Client
	remote   *rpcClient
	sequence atomic.Uint64 // sequence gives every request a unique cancellation ID.
}

// NewClient starts an installed plugin and connects using the hook protocol.
func NewClient(executable, configDir string) (*Client, error) {
	return NewClientContext(context.Background(), executable, configDir, nil)
}

// NewClientContext starts a plugin with only standard and explicitly allowed environment values.
func NewClientContext(ctx context.Context, executable, configDir string, allowedEnvironment []string) (*Client, error) {
	startCtx, cancel := context.WithTimeout(ctx, pluginStartTimeout)
	defer cancel()
	process := plugin.NewClient(clientConfig(executable, configDir, allowedEnvironment))
	stopKill := context.AfterFunc(startCtx, process.Kill)
	client, err := connectClient(startCtx, process)
	stopKill()
	return client, err
}

func connectClient(ctx context.Context, process *plugin.Client) (*Client, error) {
	remote, err := dispensePlugin(process)
	if err != nil {
		process.Kill()
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		process.Kill()
		return nil, err
	}
	return &Client{process: process, remote: remote}, nil
}

func clientConfig(executable, configDir string, allowedEnvironment []string) *plugin.ClientConfig {
	return &plugin.ClientConfig{
		HandshakeConfig:  handshake,
		Plugins:          pluginSet(nil),
		Cmd:              pluginCommand(executable, pluginEnvironment(configDir, allowedEnvironment)),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolNetRPC},
		StartTimeout:     pluginStartTimeout,
	}
}

func pluginEnvironment(configDir string, allowed []string) []string {
	allowedNames := allowedEnvironmentNames(allowed)
	var environment []string
	for _, entry := range os.Environ() {
		name, _, ok := strings.Cut(entry, "=")
		if ok && allowedNames[strings.ToUpper(name)] {
			environment = append(environment, entry)
		}
	}
	return append(environment, pluginConfigDirEnv+"="+configDir)
}

func allowedEnvironmentNames(extra []string) map[string]bool {
	allowed := make(map[string]bool, len(standardPluginEnvironment)+len(extra))
	for _, name := range standardPluginEnvironment {
		allowed[strings.ToUpper(name)] = true
	}
	for _, name := range extra {
		allowed[strings.ToUpper(name)] = true
	}
	return allowed
}

func pluginCommand(executable string, environment []string) *exec.Cmd {
	command := exec.Command(executable)
	command.Env = environment
	return command
}

// HandleHook sends one lifecycle event to the external plugin process.
func (client *Client) HandleHook(ctx context.Context, request HookRequest) error {
	_, err := client.callHook(ctx, request)
	return err
}

// ConnectionStatuses requests the plugin's active connection details through HookStatus.
func (client *Client) ConnectionStatuses(ctx context.Context) ([]ConnectionStatus, error) {
	reply, err := client.callHook(ctx, HookRequest{Hook: HookStatus})
	if err != nil {
		return nil, err
	}
	return reply.Connections, nil
}

func (client *Client) callHook(ctx context.Context, request HookRequest) (*HookReply, error) {
	request.RequestID = strconv.FormatUint(client.sequence.Add(1), 10)
	call := client.remote.send(request)
	return waitHookReply(ctx, client, request.RequestID, call)
}

// Close terminates the plugin process and releases its resources.
func (client *Client) Close() error {
	client.process.Kill()
	return nil
}

// Running reports whether the external plugin process has exited.
func (client *Client) Running() bool { return !client.process.Exited() }

func waitHookReply(ctx context.Context, client *Client, requestID string, call *rpc.Call) (*HookReply, error) {
	select {
	case <-ctx.Done():
		if err := client.cancelHook(requestID); err != nil || !waitForHook(call.Done, pluginCancelGrace) {
			client.process.Kill()
		}
		return nil, ctx.Err()
	case completed := <-call.Done:
		return hookReply(completed)
	}
}

// cancelHook asks the plugin server to cancel a timed-out request.
func (client *Client) cancelHook(requestID string) error {
	call := client.remote.cancel(CancelHookRequest{RequestID: requestID})
	if !waitForHook(call.Done, pluginCancelGrace) {
		return context.DeadlineExceeded
	}
	return call.Error
}

// waitForHook bounds cancellation acknowledgements and handler completion.
func waitForHook(done <-chan *rpc.Call, timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// hookReply converts a completed RPC call into its typed plugin reply.
func hookReply(call *rpc.Call) (*HookReply, error) {
	if call.Error != nil {
		return nil, call.Error
	}
	reply, ok := call.Reply.(*HookReply)
	if !ok {
		return nil, &HookError{Message: "plugin returned an invalid hook response"}
	}
	if reply.Message != "" {
		return nil, &HookError{Kind: reply.ErrorKind, Hook: Hook(reply.Hook), Message: reply.Message}
	}
	return reply, nil
}
