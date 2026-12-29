#!/usr/bin/env bash
# The archived compiler is a CI input for the existing proof hashes.
# Keep all toolchain files in the disposable runner workspace.
set -euo pipefail
: "${RUNNER_TEMP:?expected the Actions temp directory}"
curl -fsSL -o "$RUNNER_TEMP/rattle.deb" \
  'https://github.com/glebvmx/rattle-rnd/releases/download/compiler-0.1.0-git3237c1496/rattle_0.1.0%2Bgit3237c1496-1_amd64.deb'
echo "172a04715f6b81da1eb25130a6d928dc976da7d3830767499f71b110fd500505  $RUNNER_TEMP/rattle.deb" | sha256sum -c -
dpkg-deb -x "$RUNNER_TEMP/rattle.deb" "$RUNNER_TEMP/compiler"
RATTLE="$RUNNER_TEMP/compiler/usr/bin/rattle"
echo "f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  $RATTLE" | sha256sum -c -
src=3237c1496bb7566637d2bacf51c67d8c984d4e56
root="$RUNNER_TEMP/rattle-src"
git init -q "$root"
git -C "$root" fetch --depth=1 https://github.com/glebvmx/rattle.git "$src"
git -C "$root" checkout --detach FETCH_HEAD
test "$(git -C "$root" rev-parse HEAD)" = "$src"
install -Dm755 "$RATTLE" "$root/rattle/build/rattle"
cmp "$RATTLE" "$root/rattle/build/rattle"
mkdir -p vendor
ln -sT "$root/rattle" vendor/rattle
