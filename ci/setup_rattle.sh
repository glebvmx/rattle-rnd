#!/usr/bin/env bash
# Check an already provisioned external toolchain. Never install or bootstrap it here.
set -euo pipefail
cd "$(dirname "$0")/.."
test -f vendor/rattle/MODULE.bazel
test -x vendor/rattle/build/rattle
test "$(git -C vendor/rattle rev-parse HEAD)" = 3237c1496bb7566637d2bacf51c67d8c984d4e56
git -C vendor/rattle diff --exit-code HEAD --
sha256sum --strict --check ci/stand/toolchain.sha256
