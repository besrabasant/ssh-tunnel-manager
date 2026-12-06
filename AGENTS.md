# Go Coding Rules

These rules are adapted from `/run/media/rogue-one/DEVS/projects/agent-relay-go/AGENTS.md`. Apply them to first-party Go source and tests in this repository. Generated files and vendored or third-party code are excluded.

## Style and structure

- Write expressive, direct, idiomatic Go. Use clear domain names, short cohesive functions, and shallow structure. Avoid speculative repositories and abstract wrappers.
- Check sibling files and follow established project patterns before adding code. Organize by domain and responsibility; avoid unnecessary folders and trivial one-purpose wrapper files.
- Keep authored Go source files to at most 200 nonblank, non-comment lines. Split larger files by cohesive responsibility when practical; do not scatter a component arbitrarily.
- Keep each function, method, closure, and other routine you create or materially refactor to at most 15 executable lines. Do not count blank lines, comments, or the signature; do count control flow and expressions. Extract cohesive helpers when needed, and avoid opaque helpers created only to meet the limit. If a language construct makes the limit impractical, document the specific exception nearby and keep the routine as small as possible.
- Give constructors descriptive, type-specific names such as `NewTunnelManager` or `NewDaemonClient`; do not add generic `New` constructors. Update internal call sites when renaming and preserve compatibility intentionally for external APIs.
- Accept and propagate `context.Context` through operations. Preserve cancellation and deadlines. Use private typed keys only for request-scoped values and expose typed accessors; never use string keys or discard cancellation. Do not reimplement the standard context interface.
- Represent finite states and categories with named enum types instead of bare strings or integers. Use `iota` for numeric enums and bit flags. For persisted or wire values, use typed string constants with explicit stable values and validate unknown values at boundaries.
- Do not add magic values. Name reusable limits, defaults, timeouts, and protocol values as constants or variables; define sentinel errors for errors callers need to classify.

## Architecture

- Keep domain types and rules independent of RPC, terminal UI, filesystem, and SSH implementations.
- Put use cases in the application layer and express external capabilities as narrow ports owned by that layer.
- Keep gRPC, terminal UI, filesystem, and SSH code in adapters that translate to and from application types.
- Wire adapters and application services only in composition roots such as `daemon/main.go` and `client/main.go`.
- Keep inbound adapters focused on request validation, translation, use-case calls, and response mapping; do not perform filesystem access or business decisions there.

## Documentation and tests

- Read `.agents/skills/source-documentation/SKILL.md` before creating or materially editing Go source when that skill is present. Add `SPDX-License-Identifier: MIT` and `Version: 1.0.0` headers to first-party source files created or materially edited, using Go comment syntax; keep the version unless the project owner changes it. Do not add headers to generated, vendored, third-party, or binary files.
- Document packages, types, functions, methods, and meaningful constants or fields that you create or materially edit. Use idiomatic Go doc comments to explain contracts, intent, invariants, security or protocol assumptions, and non-obvious edge cases. Avoid comments that only restate code. Include accurate examples when they clarify public APIs, commands, protocols, or configuration.
- Keep tests focused on observable behavior and use the repository's existing test patterns. Verify changes with relevant tests when requested; do not test framework behavior itself.

## Go patch and minor releases

- Use `.agents/skills/go-patch-release/SKILL.md` for patch or minor release preparation and deployment. Its preflight script is `scripts/release-preflight.sh`.
- Release Go builds from `master`; do not follow the open Rust migration PR unless the user changes the Go direction.
- Prepare changelog, version references, Go module minimum, README, Arch metadata, and Debian changelog together. Validate `.SRCINFO` from `packaging/arch/PKGBUILD` with the repository's AUR workflow or `scripts/check-aur-srcinfo.sh` in an Arch build environment.
- Run the reusable release preflight before committing or tagging. It includes tests, vet, vulnerability scanning, and Linux/macOS builds.
- The GitHub Release workflow runs on a published GitHub release and attaches release binaries. The AUR workflow runs on a `v*` tag push. Push the tag before publishing the GitHub release so both workflows can resolve its source.
- Do not publish or push a release tag unless the user asks to execute the release. Report the tag and workflow outcomes separately; a successful tag push alone does not confirm publication.
