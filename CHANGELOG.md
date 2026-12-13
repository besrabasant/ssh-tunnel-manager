# Changelog

All notable changes to this project will be documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.10.4] - 2026-12-13

### Security
- Require Go 1.26.12 or later for builds to include the latest standard-library security fixes.
- Update `golang.org/x/net` to v0.64.0 to address HTTP/2 and IDNA vulnerabilities.

## [1.10.3] - 2026-12-09

### Security
- Cancel timed-out plugin hooks cooperatively and terminate unresponsive plugin processes after a bounded grace period.
- Restrict installed plugin ownership and permissions, validate manifests, and limit inherited environment variables.

### Fixed
- Keep plugin processes running after application-level hook errors instead of treating them as process failures.
- Retry only incomplete active-session reconciliation after a plugin restart.

## [1.10.2] - 2026-12-09

### Added
- Keep plugin validation and startup failures isolated so one unavailable plugin does not prevent the daemon from starting.
- Restart crashed plugins with backoff and replay active tunnel sessions so plugin-managed forwards can recover.
- Add optional plugin manifests to declare plugin version, hook API version, and required environment variables.

### Security
- Pass plugins a restricted environment by default, with manifest-based opt-in for additional variables.
- Terminate plugin processes when status-hook calls exceed their deadline.

### Fixed
- Log plugin failure-hook errors and refresh plugin running state after requesting connection details.
- Document the k10ls JSON settings schema and optional plugin manifests.

## [1.10.0] - 2026-12-08

### Added
- Add a hook-based tunnel plugin lifecycle and runtime loading for separately installed plugin processes.
- Show loaded plugin identities and process status in the TUI and desktop dashboards.
- Start Kubernetes forwards with their matching SSH profile, wait for listeners to bind, and close them with tunnel cleanup.

## [1.10.1] - 2026-12-08

### Added
- Show running plugin-managed port forwards in the selected tunnel's details, with distinct colors for the plugin, endpoints, and running state.

## [1.9.0] - 2026-12-07

### Added
- Store encrypted SSH private-key passphrases in the operating system keyring from CLI, TUI, and desktop profile forms.
- Resolve saved keyring passphrases when opening or reconnecting SSH tunnels while keeping passphrases out of profile files and daemon RPC payloads.

### Security
- Keep passphrases in the client-side keyring and clear transient private-key and passphrase buffers after use.

### Fixed
- Remove a newly written keyring secret if profile persistence fails, including when the existing profile reference pointed to a missing secret.


### Added
-

### Changed
-

### Fixed
-

### Deprecated
-

### Removed
-

## [1.8.1] - 2026-12-07

### Changed
- Show a spinner and current task label while desktop refresh, tunnel, profile, and host-trust actions are running.
- Keep periodic background refreshes quiet to avoid loader flicker.

## [1.8.0] - 2026-12-07

### Added
- Add a comic-inspired desktop theme with a clearer profile workflow, file picker controls, and connection metrics.
- Add tray controls to show or hide the optional desktop UI, including launching it when needed.

### Changed
- Improve desktop profile action buttons with distinct start, stop, edit, and delete treatments.
- Show desktop byte metrics with two decimal places and readable units.

### Fixed
- Keep the tray's single desktop UI action label synchronized with the window visibility.
- Upgrade `golang.org/x/image` to address the reported TIFF resource-exhaustion vulnerabilities.

## [1.7.0] - 2026-12-07

### Added
- Add a Fyne desktop client for managing profiles, starting and stopping tunnels, and viewing active connection metrics.
- Publish the desktop client as separate optional Linux amd64 and macOS amd64/arm64 release bundles.

### Changed
- Keep the desktop client behind an explicit build tag so normal CLI and daemon builds do not require graphics development libraries.

### Fixed
- Prevent overlapping desktop refresh requests and preserve the existing SSH fingerprint in host-key approval prompts.
- Keep profile names fixed while editing and report profile and tunnel operation results accurately.

## [1.6.0] - 2026-12-07

### Added
- Show active tunnel counts, open streams, uptime, and traffic totals in the TUI dashboard.
- Add a cross-platform system tray indicator for Linux and macOS with active tunnel status and traffic metrics.

### Changed
- Launch `sshtm tray` as a detached background process so the command returns to the shell; quit the indicator from its menu.

## [1.5.1] - 2026-12-07

### Changed
- Render running tunnel names and markers in green in the Bubble Tea dashboard.

## [1.5.0] - 2026-12-07

### Added
- Ask for explicit host-key approval in the Bubble Tea dashboard and add commands to list or revoke trusted SSH host pins.
- Return structured SSH trust challenges from the daemon and honor cancellation during CLI enrollment.

### Fixed
- Limit concurrent tunnel restoration attempts and use exponential retry delays to reduce load when many saved tunnels are unavailable.

## [1.4.8] - 2026-12-07

### Changed
- Shorten the interactive host trust prompt to `[Y/n]`; Y or Enter approves and n declines.

## [1.4.7] - 2026-12-07

### Changed
- Prompt for explicit approval of an untrusted SSH host key when starting a tunnel from an interactive terminal.

### Fixed
- Pin only the displayed SHA-256 fingerprint and retry the tunnel once after approval; non-interactive starts never prompt or trust keys automatically.

## [1.4.6] - 2026-12-07

### Changed
- Verify SSH server identity with explicit app-managed SHA-256 pins instead of the user's OpenSSH `known_hosts` file.
- Add `sshtm trust-host` to pin only a fingerprint independently verified by the operator and offered by the server.

### Fixed
- Select the host-key algorithm matching the approved fingerprint, avoiding false mismatches when servers offer several key types.

## [1.4.5] - 2026-12-07

### Fixed
- Resume saved SSH tunnels after daemon restarts and retry tunnels that are temporarily unavailable.
- Preserve tunnels still being restored when another tunnel updates the persisted state.
- Return configuration storage initialization failures from daemon startup instead of panicking.

### Changed
- Restart the systemd daemon after an unexpected failure.

## [1.4.4] - 2026-12-06

### Changed
- Name the daemon's accepted `localhost` alias.
- Expose tunnel shutdown as a sentinel error so callers can classify registration failures.

## [1.4.3] - 2026-12-06

### Fixed
- Avoid a nil-pointer panic when a tunnel closes while a forwarding connection retries after SSH reconnection.

### Changed
- Name the remaining terminal palette, layout, picker, local-host, and port-default values.

## [1.4.2] - 2026-12-06

### Changed
- Replace repeated security, networking, port, timeout, and channel-capacity literals with shared named values.
- Consolidate daemon token protocol values and port bounds for consistent client, daemon, and configuration behavior.

## [1.4.1] - 2026-12-06

### Fixed
- Preserve existing RPC mutation error messages and start failure details through the new application layer.

## [1.4.0] - 2026-12-06

### Changed
- Refactor daemon operations into domain, application use cases, and filesystem, SSH, and RPC adapters.
- Serialize profile CRUD and tunnel lifecycle operations through application-owned per-profile locks.

### Fixed
- Preserve profile storage errors for reliable duplicate and missing profile classification.

## [1.3.3] - 2026-12-06

### Security
- Restore owner-only permissions when reading legacy profile files.

## [1.3.2] - 2026-12-06

### Fixed
- Prevent concurrent profile additions from overwriting an existing configuration.

## [1.3.1] - 2026-12-06

### Fixed
- Prevent starting the same tunnel profile more than once when its local port is assigned automatically.

## [1.3.0] - 2026-12-06

### Added
- Add a Bubble Tea v2 configuration dashboard with searchable profiles and CRUD controls.
- Browse private-key files with case-insensitive fuzzy filtering and absolute-path selection.

### Changed
- Use one scrolling configuration form with Up/Down field navigation for dashboard and standalone add/edit commands.
- Allow Escape to cancel forms while retaining Ctrl+C cancellation.

## [1.2.0] - 2026-12-06

### Added
- Configure the authenticated loopback daemon host and port with `settings.toml`.
- Generate and require a private token for all local gRPC requests.
- Add continuous Go formatting, test, vet, and vulnerability checks.

### Fixed
- Make tunnel startup cancellable and synchronize tunnel lifecycle state.
- Validate profile requests and port ranges, persist files atomically, and support IPv6 SSH addresses.
- Limit release workflow permissions and pin GitHub Actions to immutable commits.

## [1.1.6] - 2026-12-06

### Security
- Bind the daemon API to an owner-only Unix socket instead of an unauthenticated TCP port.
- Verify SSH server host keys with the user's OpenSSH `known_hosts` file.
- Validate profile names and restrict stored profile and active-tunnel file permissions.
- Pin the AUR SSH host key in the publishing workflow.
- Update Go dependencies with reachable vulnerabilities to fixed releases.

## [1.0.1] - 2024-04-22
### Fixed
- stop further executions if private key is not read or parsed properly.

## [1.0.0] - 2024-04-20
