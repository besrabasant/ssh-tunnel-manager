# Changelog

All notable changes to this project will be documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Add a searchable Bubble Tea configuration dashboard with guided add/edit forms and confirmed deletion.

### Changed
- Use the shared Bubble Tea form flow for the standalone `add` and `edit` commands.

### Fixed
- 

### Deprecated
-

### Removed
- 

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
