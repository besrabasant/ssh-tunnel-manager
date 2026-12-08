# Tunnel plugins

For the hook contract and instructions to build an external plugin, see [Developing sshtm plugins](plugin-development.md).

sshtm discovers external plugin processes at daemon startup. Each plugin implements the versioned hook contract in `pkg/pluginapi` and receives before-start, after-start, before-stop, after-stop, and failure events over local RPC. The daemon owns plugin process lifetime and stops plugins during shutdown.

## k10ls Kubernetes forwarding

Install the k10ls plugin executable at `$CONFIG_DIR/plugins/k10ls/sshtm-plugin` (normally `~/.ssh-tunnel-manager/plugins/k10ls/sshtm-plugin`). Put its settings in `$CONFIG_DIR/plugins/k10ls/k10ls.json`. Build it from the k10ls plugin module with `go build -o "$CONFIG_DIR/plugins/k10ls/sshtm-plugin" .`, then restart the daemon after installing or upgrading it. Plugin directories are restricted to mode `0700`; plugin executables must be regular executable files and cannot be group or world writable.

Configure Kubernetes forwards by matching an SSH profile name:

```json
{
  "profiles": {
    "production-bastion": {
      "global_kubeconfig": "/home/user/.kube/config",
      "contexts": [
        {
          "name": "production",
          "namespace": "payments",
          "services": [
            {
              "name": "ledger",
              "ports": [{ "source": "8080", "target": "18080" }]
            }
          ]
        }
      ]
    }
  }
}
```

After the matching SSH tunnel starts, k10ls starts the configured Kubernetes forwards and waits up to 30 seconds for their local listeners to bind. If startup fails, sshtm stops the SSH tunnel and rolls back plugin resources. Stopping the SSH tunnel closes its Kubernetes forwards. Kubernetes traffic is carried through the local k10ls listeners; the SSH profile remains independently configured.

The forwarding fields mirror the k10ls configuration model: contexts can define `services`, `pods`, and `label_selectors`, with per-resource `namespace`, `address`, and `ports`. The `target` port is the local listening port. See the [k10ls configuration documentation](https://github.com/besrabasant/k10ls#configuration) for the full schema.

k10ls defaults listeners to `0.0.0.0`. Set `default_address` to `127.0.0.1`, or set an `address` on a context or resource, when a forward should only be reachable from the local machine.
