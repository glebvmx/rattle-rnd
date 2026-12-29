#!/usr/bin/env bash
# Check the full development tree, including a copy without a Git index.
set -euo pipefail
cd "$(dirname "$0")/.."
sha256sum --strict --check delivery/inputs.sha256

# Hashes alone cannot detect a new file picked up by a Rattle source glob.
inputs=(.bazelignore .bazelrc .bazelversion .gitattributes .gitignore BUILD.bazel MODULE.bazel MODULE.bazel.lock LICENSE NOTICE
        src specs proofs migration decompress reuse ci/BUILD.bazel ci/check.bzl ci/src ci/proofs benchmark/build.sh benchmark/study016/equal-large.patch benchmark/lz4*.[ch])
for dir in lemmas ci/specs ci/lemmas; do
    if [[ -d "$dir" ]]; then inputs+=("$dir"); fi
done
# Include the Go tools and tests, keeping generated study data separate.
{
    find "${inputs[@]}" ! -type d -print &&
    find benchmark/study016 benchmark/verify016 ! -type d \( -name '*.go' -o -name go.mod -o -name go.sum \) -print
} | LC_ALL=C sort |
    diff -u <(awk '{print $2}' delivery/inputs.sha256 | LC_ALL=C sort) -
