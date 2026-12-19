#!/bin/bash
# Packs a built Rattle compiler into a .deb package.
#
#   packaging/debian/build-deb.sh [COMPILER] [OUTPUT-DIR]
#
# COMPILER defaults to vendor/rattle/build/rattle, and OUTPUT-DIR to dist/.
# The version is 0.1.0+git<commit>-1 of the Rattle checkout that holds the
# compiler; set RATTLE_VERSION to choose another one.
set -euo pipefail
cd "$(dirname "$0")/../.."
root=$PWD

compiler=${1:-$root/vendor/rattle/build/rattle}
out=${2:-$root/dist}
if [ ! -x "$compiler" ]; then
    echo "error: no executable compiler at $compiler" >&2
    echo "build it with the Rattle checkout's bootstrap.sh, or pass its path" >&2
    exit 1
fi
compiler=$(realpath "$compiler")
build=$(dirname "$compiler")
src=$(dirname "$build")

version=${RATTLE_VERSION:-}
if [ -z "$version" ]; then
    commit=$(git -C "$src" rev-parse --short HEAD 2>/dev/null || true)
    if [ -n "$commit" ]; then
        version="0.1.0+git${commit}-1"
    else
        version="0.1.0-1"
    fi
fi
pkg=rattle
maintainer=${MAINTAINER:-Gleb Orlioglo <glebvmx@users.noreply.github.com>}

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
pkgroot="$stage/${pkg}_${version}_amd64"
doc="$pkgroot/usr/share/doc/$pkg"
mkdir -p "$pkgroot/DEBIAN" "$pkgroot/usr/bin" "$doc"

install -m 755 "$compiler" "$pkgroot/usr/bin/$pkg"
[ -f "$src/LICENSE" ] && install -m 644 "$src/LICENSE" "$doc/copyright"
[ -f "$src/NOTICE" ] && install -m 644 "$src/NOTICE" "$doc/NOTICE"
if [ -d "$build/notices" ]; then
    cp -r "$build/notices" "$doc/notices"
else
    echo "warning: $build/notices is missing; run bootstrap/notices.sh in the Rattle checkout" >&2
fi

size=$(du -sk "$pkgroot/usr" | cut -f1)
cat > "$pkgroot/DEBIAN/control" <<CONTROL
Package: $pkg
Version: $version
Architecture: amd64
Maintainer: $maintainer
Installed-Size: $size
Section: devel
Priority: optional
Homepage: https://github.com/anthropics/rattle
Description: Rattle compiler with a verified backend
 Rattle is a language whose functions declare contracts written in AnTT. The
 compiler checks those contracts, proves the rest with handwritten proofs or
 tactics, and its verified backend carries the theorem down to x86-64 Linux
 executables.
 .
 This package installs the self-hosted compiler, a static executable built
 from https://github.com/anthropics/rattle by rattle-rnd. It needs x86-64
 Linux and a CPU with AVX2.
CONTROL

mkdir -p "$out"
deb="$out/${pkg}_${version}_amd64.deb"
dpkg-deb --root-owner-group --build "$pkgroot" "$deb"
sha256sum "$deb"
