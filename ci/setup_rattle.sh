#!/usr/bin/env bash
# Check an already provisioned external toolchain. Never install or bootstrap it here.
set -euo pipefail
cd "$(dirname "$0")/.."
test -f vendor/rattle/MODULE.bazel
test -x vendor/rattle/build/rattle
test "$(git -C vendor/rattle rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
# Check the entire checkout, including ignored files. Only control A is extra.
root=$(git -C vendor/rattle rev-parse --show-toplevel)
test "$(realpath vendor/rattle)" = "$root/rattle"
git -C "$root" diff --exit-code HEAD --
git -C "$root" ls-files --others -z | cmp - <(printf 'rattle/build/rattle\0')
test ! -L vendor/rattle/build/rattle
test ! -L vendor/rattle/build
sha256sum --strict --check ci/stand/toolchain.sha256
