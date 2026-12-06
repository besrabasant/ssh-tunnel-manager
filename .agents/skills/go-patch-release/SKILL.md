---
name: go-patch-release
description: Prepare and deploy patch or minor releases for this Go repository using its GitHub Release and AUR workflows.
---

# Go release

Use this skill when asked to prepare or deploy a Go patch or minor release for SSH Tunnel Manager. Follow the Go direction in `AGENTS.md`; do not switch to the Rust migration PR.

## Prepare

- Refresh `origin` and tags, inspect the current branch and worktree, and preserve unrelated or user-authored changes.
- Choose the next patch or minor version from the latest release tag according to the approved scope. Review the fixes and security findings, update `CHANGELOG.md`, then synchronize app, README, Arch, and Debian version metadata with `scripts/update-version.sh <version>`.
- Run `scripts/release-preflight.sh <version>`. Resolve failures before committing. Do not claim a release is ready if a required check or artifact build fails.
- Review the exact diff, confirm `.SRCINFO` matches `PKGBUILD` in an Arch environment, and make a release commit on a branch based on the Go `master` line.

## Deploy

- Release deployment is authorized only when the user explicitly requests it. Push the reviewed commit through the repository's accepted merge path before tagging.
- Create and push the matching `v<version>` tag. This starts the AUR publish workflow. Publish the GitHub release for that tag to start version synchronization and binary builds.
- Verify the GitHub Actions runs, uploaded Linux/macOS assets, synchronized default-branch metadata, and AUR update independently. Report failures and partial deployment accurately; do not treat tag creation as deployment completion.
- Never report release completion until each configured publishing workflow has completed successfully.

## Automation

Run `scripts/release-preflight.sh <version>` for version consistency, tests, vet, `govulncheck`, and Linux/macOS release builds. The script removes only its own temporary build outputs.
