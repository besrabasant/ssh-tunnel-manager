#!/usr/bin/env sh
set -eu

if [ "$#" -ne 1 ]; then
  echo "Usage: $0 <version-or-tag>" >&2
  exit 1
fi

version="$1"
version="${version#refs/tags/}"
version="${version#v}"

if ! printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
  echo "Invalid semantic version: $1" >&2
  exit 1
fi

perl -0pi -e 's/var AppVersion = "[^"]+"/var AppVersion = "'"$version"'"/' config/config.go
perl -0pi -e 's/Current version: \*\*v[^*]+\*\*/Current version: **v'"$version"'**/' README.md
perl -0pi -e 's/sshtm_[0-9]+\.[0-9]+\.[0-9]+-1_amd64\.deb/sshtm_'"$version"'-1_amd64.deb/g' README.md
perl -0pi -e 's/make VERSION=[0-9]+\.[0-9]+\.[0-9]+ build_all/make VERSION='"$version"' build_all/g' README.md
perl -0pi -e 's/^pkgver=.*/pkgver='"$version"'/m' packaging/arch/PKGBUILD
if [ -f packaging/arch/.SRCINFO ]; then
  perl -0pi -e 's/(pkgver = )[0-9]+\.[0-9]+\.[0-9]+/${1}'"$version"'/g; s/(sshtm-)[0-9]+\.[0-9]+\.[0-9]+(\.tar\.gz)/${1}'"$version"'${2}/g; s/(tags\/v)[0-9]+\.[0-9]+\.[0-9]+/${1}'"$version"'/g' packaging/arch/.SRCINFO
fi
if [ -f packaging/arch-desktop/PKGBUILD ]; then
  perl -0pi -e 's/^pkgver=.*/pkgver='"$version"'/m' packaging/arch-desktop/PKGBUILD
fi
if [ -f packaging/arch-desktop/.SRCINFO ]; then
  perl -0pi -e 's/(pkgver = )[0-9]+\.[0-9]+\.[0-9]+/${1}'"$version"'/g; s/(sshtm-desktop-)[0-9]+\.[0-9]+\.[0-9]+(\.tar\.gz)/${1}'"$version"'${2}/g; s/(tags\/v)[0-9]+\.[0-9]+\.[0-9]+/${1}'"$version"'/g' packaging/arch-desktop/.SRCINFO
fi
perl -0pi -e 's/^sshtm \([0-9]+\.[0-9]+\.[0-9]+-1\)/sshtm ('"$version"'-1)/m' packaging/debian/changelog
