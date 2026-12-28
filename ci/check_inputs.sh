#!/usr/bin/env bash
# Check the same source set in a checkout and an unpacked release.
set -euo pipefail
cd "$(dirname "$0")/.."
sha256sum --strict --check delivery/inputs.sha256

# Hashes alone cannot detect a new file picked up by a Rattle source glob.
inputs=(.bazelignore .bazelrc .bazelversion .gitignore BUILD.bazel MODULE.bazel MODULE.bazel.lock
        src specs proofs migration decompress reuse ci/BUILD.bazel ci/check.bzl ci/src ci/proofs benchmark/build.sh benchmark/lz4*.[ch])
for dir in lemmas ci/specs ci/lemmas; do
    if [[ -d "$dir" ]]; then inputs+=("$dir"); fi
done
find "${inputs[@]}" ! -type d -print | LC_ALL=C sort |
    diff -u <(awk '{print $2}' delivery/inputs.sha256 | LC_ALL=C sort) -
