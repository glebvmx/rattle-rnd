#!/bin/bash
# Puts the installed rattle compiler where the vendored Rattle checkout
# expects the one its bootstrap builds, so Bazel uses the .deb instead of a
# rebuild that takes hours.
#
#   packaging/use-system-rattle.sh [VENDOR-DIR]
set -euo pipefail
cd "$(dirname "$0")/.."

rattle=${RATTLE:-/usr/bin/rattle}
vendor=${1:-vendor/rattle}
if [ ! -x "$rattle" ]; then
    echo "error: no compiler at $rattle; install the rattle .deb first" >&2
    exit 1
fi
mkdir -p "$(dirname "$vendor")"
if [ ! -d "$vendor" ]; then
    echo "error: no Rattle checkout at $vendor" >&2
    exit 1
fi
mkdir -p "$vendor/build"
install -m 755 "$rattle" "$vendor/build/rattle"
echo "$vendor/build/rattle <- $rattle"
