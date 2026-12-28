#!/usr/bin/env bash
# Run in an isolated source tree. Generate sibling targets so the installed
# module never needs an extra target or a dependency on the old release.
set -euo pipefail
driver="$(dirname "$0")/driver.rt"
case "${1:-}" in
    baseline) names=(perf) ;;
    candidate) names=(perf perf_strict) ;;
    *) echo 'usage: bash prepare.sh baseline|candidate' >&2; exit 2 ;;
esac
for name in "${names[@]}"; do
    mkdir "$name"
    mkdir "$name/src" "$name/proofs"
    cp reuse/proofs/Lib.antt "$name/proofs/"
    sed "s/name = \"reuse\"/name = \"$name\"/" reuse/BUILD.bazel > "$name/BUILD.bazel"
    sed "s/lz4::decode/lz4::decode${name#perf}/g" "$driver" > "$name/src/main.rt"
done
