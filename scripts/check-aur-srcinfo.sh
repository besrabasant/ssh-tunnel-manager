#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(dirname -- "$script_dir")"
package_dirs=("$repo_root/packaging/arch" "$repo_root/packaging/arch-desktop")
generated_srcinfo=""

cleanup() {
	if [[ -n "$generated_srcinfo" ]]; then
		rm -f "$generated_srcinfo"
	fi
}
trap cleanup EXIT

for package_dir in "${package_dirs[@]}"; do
	generated_srcinfo="$(mktemp "$package_dir/.SRCINFO.generated.XXXXXX")"
	if [[ "$(id -u)" -eq 0 ]]; then
		if ! id build >/dev/null 2>&1; then
			useradd -m build
		fi
		chown -R build:build "$package_dir"
		generated_srcinfo="$(runuser -u build -- mktemp "$package_dir/.SRCINFO.generated.XXXXXX")"
		runuser -u build -- bash -c "cd '$package_dir' && makepkg --printsrcinfo > '$generated_srcinfo'"
	else
		(
			cd "$package_dir"
			makepkg --printsrcinfo > "$generated_srcinfo"
		)
	fi

if ! diff -u "$package_dir/.SRCINFO" "$generated_srcinfo"; then
	echo "Error: $package_dir/.SRCINFO is out of date. Regenerate it with makepkg --printsrcinfo." >&2
	exit 1
fi
rm -f "$generated_srcinfo"
generated_srcinfo=""
done

if ! cmp -s "$repo_root/packaging/desktop/sshtm.desktop" "$repo_root/packaging/arch-desktop/sshtm.desktop" ||
	! cmp -s "$repo_root/packaging/desktop/com.besrabasant.sshtm.svg" "$repo_root/packaging/arch-desktop/com.besrabasant.sshtm.svg"; then
	echo "Error: desktop launcher or icon differs between desktop and Arch packages." >&2
	exit 1
fi

echo "AUR .SRCINFO files are up to date."
