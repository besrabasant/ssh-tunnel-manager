# SSH Tunnel Manager (`sshtm`)

SSH Tunnel Manager (**sshtm**) is a CLI and background daemon for saving, starting, listing, and stopping SSH local port-forwarding tunnels. It is useful when you frequently connect to the same private services through SSH and want reusable tunnel profiles instead of typing long `ssh -L` commands.

Current version: **v1.10.1**

## New: desktop application

SSH Tunnel Manager now includes an optional graphical desktop client alongside
the CLI, daemon, and terminal dashboard. Manage tunnel profiles, start and stop
tunnels, and view active connection metrics from the desktop. The desktop client
is distributed separately, so the core CLI and daemon remain lightweight.

### Desktop application

![SSH Tunnel Manager desktop application showing sample tunnel profiles and start, edit, and delete actions](docs/images/desktop-dashboard.png)

### Terminal dashboard

![SSH Tunnel Manager terminal dashboard showing sample profiles and tunnel status](docs/images/tui-dashboard.png)

Screenshots use example profiles and reserved example hostnames.

## What it does

- Manages reusable SSH tunnel configurations with names and descriptions.
- Starts tunnels from saved configurations, equivalent to:
  ```sh
  ssh -L [LOCAL_IP:]LOCAL_PORT:DESTINATION:DESTINATION_PORT [USER@]SSH_SERVER
  ```
- Runs through a background daemon (`sshtmd`) that the CLI (`sshtm`) communicates with over an authenticated loopback TCP endpoint using gRPC.

The daemon endpoint is configured in `~/.ssh-tunnel-manager/settings.toml`:

```toml
[daemon]
host = "127.0.0.1"
port = 50051
```

The host must be a loopback IP address or `localhost`. The daemon creates a private token in `~/.ssh-tunnel-manager/daemon.token`; keep the configuration directory owner-only. Restart the daemon after changing the endpoint.

SSH Tunnel Manager keeps its own private host-key pins and does not read `~/.ssh/known_hosts`. Before connecting to a server, verify its SHA-256 fingerprint with the server administrator, then pin it:

```sh
sshtm trust-host 160.30.146.244 SHA256:BASE64_FINGERPRINT
```

The command only stores a fingerprint that the server currently offers. When you start a tunnel from an interactive terminal, SSH Tunnel Manager asks you to verify an untrusted fingerprint and respond to a `[Y/n]` prompt before it pins that exact key and retries once. `Y` or Enter approves; `n` declines. Non-interactive starts never prompt or trust keys automatically. Existing servers must be explicitly approved before their tunnels can connect.

### Encrypted SSH private keys

Profiles can use encrypted private-key files. In the `sshtm add` or `sshtm edit`
form, enter the key passphrase in the password field; the CLI and desktop client
store it in your operating system keyring. The profile stores only a random
reference, and the passphrase is not sent to the daemon. Leave the field blank
when editing to keep the existing passphrase, or choose the remove option to
delete it. Removing a profile also removes its keyring entry when no other
profile refers to it.

On Linux, the daemon needs access to the logged-in user's Secret Service session
(for example, GNOME Keyring or another compatible provider). If the keyring is
locked or unavailable, encrypted-key connections fail with an error; existing
file-based profiles continue to work.

## Requirements

- **Go 1.26.11 or later** for building from source.
- **Git** for cloning the repository.
- **OpenSSH client** for `ssh-keyscan` during host-key pinning.

- **systemd user services** on Linux or **LaunchAgents** on macOS for the installed daemon service.
- **Air** *(optional)* for live reload during development.

## Installation

### Build from source

```sh
git clone https://github.com/besrabasant/ssh-tunnel-manager.git
cd ssh-tunnel-manager
./install.sh
```

The install script builds the daemon and CLI for your OS/architecture, then installs them under `~/.local/bin`.

Installed paths:

| Purpose | Path |
| --- | --- |
| CLI binary | `~/.local/bin/sshtm` |
| Daemon binary | `~/.local/bin/sshtmd` |
| Data/config directory | `~/.ssh-tunnel-manager` |
| Helper scripts | `~/.local/share/sshtm/scripts` |

Service behavior:

- **Linux**: installs and starts a systemd user unit for `sshtmd`.
- **macOS**: installs and starts a LaunchAgent for `sshtmd`.

### Desktop tunnel indicator

Launch the optional system tray indicator from a desktop session:

```sh
sshtm tray
```

The command returns after launching the indicator in the background. Its icon turns green while one or more tunnels are active. The menu shows active tunnels, open connection counts, and traffic totals, and refreshes automatically. The indicator runs on the supported Linux amd64 and macOS amd64/arm64 builds; on Linux, the desktop session needs a StatusNotifierItem compatible tray and D-Bus session bus. Quit the indicator from its tray menu. The daemon remains independent and continues running.

### Optional desktop application

The graphical Fyne client is available as a separate optional download; it is
not bundled with the `sshtm` CLI or `sshtmd` daemon. From a GitHub release, download
the `sshtm-desktop-<os>-<arch>.tar.gz` asset for your platform, extract it, and
place `sshtm-desktop` on your `PATH`. It connects to the configured local daemon,
so install and start the core SSH Tunnel Manager package first.

For source builds:

```sh
make build_desktop
./sshtm-desktop
```

The desktop client provides profile CRUD, tunnel start/stop, active connection
metrics, and an explicit SSH host fingerprint approval dialog. Building from
source requires a C compiler and the platform's Fyne graphics development
libraries. The macOS release binary is unsigned.

Make sure `~/.local/bin` is on your `PATH` after installation.

### Arch Linux (AUR)

If you use `yay`, install directly from the AUR:

```sh
yay -S sshtm
# Optional graphical client:
yay -S sshtm-desktop
```

You can build the packages manually with `makepkg` inside `packaging/arch` and
`packaging/arch-desktop` respectively. The desktop package depends on `sshtm`
and adds an Applications menu entry and icon.

### Debian/Ubuntu package build

Build a Debian package using the files in `packaging/debian`:

```sh
cd packaging/debian
dpkg-buildpackage -us -uc
sudo dpkg -i ../sshtm_1.10.1-1_amd64.deb
```

## Uninstallation

If installed from source, run:

```sh
~/.local/share/sshtm/scripts/uninstall.sh
```

## Quick start

1. Add a tunnel configuration interactively:
   ```sh
   sshtm add
   ```

2. List saved configurations:
   ```sh
   sshtm list
   ```

3. Start a saved tunnel:
   ```sh
   sshtm tunnel my_configuration
   ```

4. Start a saved tunnel with an explicit local port:
   ```sh
   sshtm tunnel my_configuration 8080
   ```

5. View active tunnels:
   ```sh
   sshtm active
   ```

6. Stop a tunnel by name or local port:
   ```sh
   sshtm kill my_configuration
   sshtm kill 8080
   ```

## Interactive dashboard

Run `sshtm` without a subcommand to browse and manage configurations. The dashboard
shows each SSH destination and whether its tunnel is active. Use `/` to search,
`a` to add, `e` to edit, `d` to delete with confirmation, and Enter to start or stop
the selected tunnel. Add and edit forms use one scrolling page: Up/Down moves
between fields, Tab/Enter advances, and Shift+Tab goes back. On the private-key
field, Ctrl+O opens a file browser with fuzzy filtering; selecting a file fills its
absolute path. Escape cancels the form. The standalone `sshtm add` and
`sshtm edit <name>` commands use the same form.

## Configuration fields

When adding or editing a tunnel, `sshtm` stores these fields:

| Field | Description |
| --- | --- |
| `name` | Unique name for the tunnel configuration. |
| `description` | Human-readable notes about the tunnel. |
| `server` | SSH server or jump host. |
| `user` | SSH username. |
| `key_file` | Private key file used for authentication. |
| `remote_host` | Destination host reached from the SSH server. |
| `remote_port` | Destination port on the remote host. |
| `local_port` | Local port to bind when starting the tunnel. |

## Commands

```sh
sshtm [command]
```

| Command | Aliases | Description |
| --- | --- | --- |
| `list [search pattern]` | `ls`, `l` | List saved SSH tunnel configurations, optionally filtered with fuzzy search. |
| `add` | `a` | Add a new SSH tunnel configuration using the guided terminal form. |
| `edit` | `e` | Edit an existing SSH tunnel configuration using the guided terminal form. |
| `delete` | `del`, `d` | Delete an existing SSH tunnel configuration. |
| `tunnel <configuration name> [local port]` | `t` | Start a tunnel; interactively approve an untrusted SSH fingerprint before retrying. |
| `active` | | List active SSH tunnels. |
| `kill <configuration name or local port>` | `k`, `terminate` | Terminate an active SSH tunnel. |
| `trust-host <server[:port]> <SHA256-fingerprint>` | | Pin a verified SSH server fingerprint in the app's private trust store. |
| `trusted-hosts` | | List SSH host fingerprints approved in the app's trust store. |
| `untrust-host <server[:port]>` | | Remove an SSH host fingerprint from the app's trust store. |
| `completion` | | Generate shell completion scripts. |
| `version` | | Print the version number. |
| `help [command]` | | Show command help. |

Use `sshtm help <command>` for command-specific details.

## Development

### Generate protobuf code

```sh
make gen_proto
```

### Start the daemon with live reload

```sh
make gen_proto
air
```

This assumes [Air](https://github.com/air-verse/air) is installed and the command is run from the project root.

### Run the CLI from source

```sh
cd client
go run main.go [command] [arguments]
```

For example:

```sh
cd client
go run main.go list
```

### Build locally

```sh
make build
```

This creates:

- `./sshtmd` for the daemon.
- `./sshtm` for the CLI.

### Cross-platform builds

The Makefile includes targets for Linux and macOS:

```sh
make build_linux   # linux/amd64
make build_macos   # darwin/amd64 + darwin/arm64
make build_all     # linux + macos
```

You can pass an explicit version into builds:

```sh
make VERSION=1.10.1 build_all
```

### Run tests

```sh
go test ./...
```

## Project layout

```text
client/      CLI commands, terminal forms, and daemon client helpers
daemon/      Background daemon and gRPC server task handlers
pkg/         Reusable configuration and tunnel-management packages
rpc/         Protobuf definitions and generated gRPC code
config/      Application constants and version metadata
packaging/   Arch Linux and Debian packaging files
scripts/     Install/uninstall helper scripts
utils/       Shared utility helpers
```

## Versioning policy

This project uses [Semantic Versioning](https://semver.org/) for version numbers.

## License

This project is licensed under the [MIT License](LICENSE).
