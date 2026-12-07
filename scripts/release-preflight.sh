#!/usr/bin/env bash
set -Eeuo pipefail

if [[ $# -ne 1 ]]; then
	echo "Usage: $0 <version-or-tag>" >&2
	exit 2
fi

version="${1#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "Expected a semantic patch version, got: $1" >&2
	exit 2
fi

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(dirname -- "$script_dir")"
cd "$repo_root"

grep -Fq "var AppVersion = \"$version\"" config/config.go
grep -Fq "Current version: **v$version**" README.md
grep -Fq "sshtm_$version-1_amd64.deb" README.md
grep -Fq "make VERSION=$version build_all" README.md
grep -Fq "## [$version]" CHANGELOG.md
grep -Fq "pkgver=$version" packaging/arch/PKGBUILD
grep -Fq "pkgver = $version" packaging/arch/.SRCINFO
grep -Fq "pkgver=$version" packaging/arch-desktop/PKGBUILD
grep -Fq "pkgver = $version" packaging/arch-desktop/.SRCINFO
grep -Fq "sshtm ($version-1)" packaging/debian/changelog
echo "Release metadata matches $version."

go vet ./...
go vet -tags desktop ./client/desktop ./cmd/sshtm-desktop
go test ./...
go test -tags desktop ./client/desktop ./cmd/sshtm-desktop
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...

build_dir="$(mktemp -d)"
trap 'rm -rf "$build_dir"' EXIT
for target in linux/amd64 darwin/amd64 darwin/arm64; do
	GOOS="${target%/*}" GOARCH="${target#*/}" go build -trimpath \
		-ldflags "-X github.com/besrabasant/ssh-tunnel-manager/config.AppVersion=$version" \
		-o "$build_dir/sshtmd-${target//\//-}" ./daemon
	GOOS="${target%/*}" GOARCH="${target#*/}" go build -trimpath \
		-ldflags "-X github.com/besrabasant/ssh-tunnel-manager/config.AppVersion=$version" \
		-o "$build_dir/sshtm-${target//\//-}" ./client
done
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -tags desktop -trimpath \
	-ldflags "-X github.com/besrabasant/ssh-tunnel-manager/config.AppVersion=$version" \
	-o "$build_dir/sshtm-desktop-linux-amd64" ./cmd/sshtm-desktop
echo "Tests, static checks, vulnerability scan, six core builds, and Linux desktop build passed for $version."
