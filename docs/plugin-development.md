# Developing sshtm plugins

sshtm loads plugins as separate executables when the daemon starts. Plugins receive tunnel lifecycle hooks through the versioned `pkg/pluginapi` contract. They run in their own process and can be built, installed, or upgraded independently of the daemon.

For the k10ls plugin's profile configuration, see [Tunnel plugins](plugins.md).

## Hook lifecycle

| Hook | When sshtm calls it | Hook errors |
| --- | --- | --- |
| `HookBeforeStart` | Before the SSH runtime starts the profile. Plugins run in registration order. | The start is aborted and failure hooks run in reverse order. |
| `HookAfterStart` | After the SSH runtime registers the active tunnel. Plugins run in registration order. | sshtm stops the newly started SSH tunnel, rolls back session resources, and notifies failure hooks. |
| `HookBeforeStop` | Before sshtm asks the runtime to stop the tunnel. Plugins run in registration order. | The stop still proceeds; sshtm returns the hook error with the stop result. |
| `HookAfterStop` | After the runtime has stopped the tunnel. Plugins run in reverse order. | The tunnel remains stopped; sshtm returns the hook error with the stop result. |
| `HookFailure` | When a start is rolled back or a stop attempt leaves the tunnel active. Plugins run in reverse order. | Failure-hook errors are ignored so they do not replace the original operation error. |
| `HookStatus` | When a dashboard refreshes plugin connection details. | A status error is shown in the dashboard and does not change tunnel state. |

If a runtime stop fails and the tunnel remains active, sshtm retains the hook session so a later stop can retry. It sends `HookFailure` and does not send `HookAfterStop` for that attempt. During daemon shutdown, hook cleanup gets a shared 10-second timeout before sshtm terminates plugin processes.

Each hook request contains a `pluginapi.TunnelSession` with the SSH profile name, requested local port, active local port, and active listen address. `HookRequest.Cause` contains related error text for failure and after-stop events. Hooks receive a context. When a caller's deadline expires, sshtm sends a cancellation RPC and cancels the handler context. Plugins should stop request-scoped work when that context is cancelled; sshtm terminates the process if the plugin does not stop within the grace period or does not support cancellation.

A hook implementation error is returned to the caller as a `pluginapi.HookError`. It marks that hook as failed but does not by itself restart the plugin process. Transport failures and process crashes are handled separately.

Plugins may optionally implement `pluginapi.ConnectionStatusProvider`. sshtm sends `HookStatus` and displays the returned profile, Kubernetes context, resource, namespace, local bind address and port, target port, and connection state. Status responses should report active connections and must not include kubeconfig paths, credentials, or other secrets. Plugins that do not implement the provider continue to work and appear without connection rows. A status call that times out requests cancellation first; sshtm terminates the plugin process if it does not stop within the grace period, then restarts it with backoff on a later hook or status request.

## Implement a plugin

Create a Go executable that implements `pluginapi.TunnelPlugin` and serves it with `pluginapi.Serve`:

```go
package main

import (
	"context"
	"log"

	"github.com/besrabasant/ssh-tunnel-manager/pkg/pluginapi"
)

type examplePlugin struct{}

func (*examplePlugin) HandleHook(ctx context.Context, request pluginapi.HookRequest) error {
	switch request.Hook {
	case pluginapi.HookAfterStart:
		log.Printf("tunnel %q started on local port %d", request.Session.ProfileName, request.Session.ActiveLocalPort)
	case pluginapi.HookAfterStop:
		log.Printf("tunnel %q stopped", request.Session.ProfileName)
	}
	return nil
}

func main() {
	pluginapi.Serve(&examplePlugin{})
}
```

Use `HookBeforeStart`, `HookAfterStart`, `HookBeforeStop`, `HookAfterStop`, and `HookFailure` to select the lifecycle event. Return an error from a hook when the corresponding operation should fail or report a plugin problem. Keep long-running work in the plugin process and stop it from the appropriate stop hook; sshtm terminates the process during daemon shutdown. If a plugin process crashes while tunnels are active, sshtm restarts it and replays `HookAfterStart` for those sessions. Make that hook idempotent so replay does not create duplicate forwards or other resources.

## Build and install

Each plugin has a directory named by its plugin ID. Put an executable named `sshtm-plugin` in that directory:

```text
~/.ssh-tunnel-manager/plugins/<plugin-id>/sshtm-plugin
```

For example, build the k10ls plugin from a k10ls checkout:

```sh
mkdir -p "$HOME/.ssh-tunnel-manager/plugins/k10ls"
chmod 700 "$HOME/.ssh-tunnel-manager/plugins/k10ls"
go build -C cmd/sshtm-plugin-k10ls \
  -o "$HOME/.ssh-tunnel-manager/plugins/k10ls/sshtm-plugin" .
```

The sshtm loader restricts plugin directories to mode `0700` and requires executable and manifest files to be regular files that are not group or world writable. On Unix, the plugin directory, executable, and manifest must also be owned by the daemon user. Restart the daemon after adding, removing, or upgrading a plugin; discovery currently happens at daemon startup.

The daemon passes each plugin's directory in the `SSHTM_PLUGIN_CONFIG_DIR` environment variable. In plugin code, call `pluginapi.ConfigDir()` to locate its private settings. The k10ls plugin reads `k10ls.json` from that directory. A plugin can include a `plugin.toml` manifest with `plugin_id`, `version`, `api_version`, and extra environment variable names; install that file beside the executable. The API version must match `pluginapi.ProtocolVersion`. Without a manifest, the plugin uses API version 1 and receives the standard environment allowlist. Plugin processes run with the daemon user's OS permissions; environment filtering is not an OS sandbox. The plugin SDK uses hook protocol version 1 and currently requires Go 1.26.11 or later to build.

The TUI lists each discovered plugin, its process state, and connection details below the live tunnel metrics. The desktop dashboard shows the same details below its toolbar. Both views refresh with daemon state. Plugin discovery happens when the daemon starts, so restart it after adding, removing, or upgrading a plugin. Install, remove, and configuration actions remain command-line operations.
