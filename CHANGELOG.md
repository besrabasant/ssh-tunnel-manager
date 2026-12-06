# Changelog

All notable changes to this project will be documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
