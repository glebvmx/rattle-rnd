#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
sha256sum --strict --check delivery/inputs.sha256
# Also catch newly added files that would change the crate's source set.
diff -u <(awk '{print $2}' delivery/inputs.sha256 | LC_ALL=C sort) \
    <(git ls-files -- .bazelignore .bazelrc .bazelversion .gitignore BUILD.bazel MODULE.bazel MODULE.bazel.lock \
        src specs proofs lemmas decompress reuse ci/BUILD.bazel ci/check.bzl ci/src ci/proofs 'benchmark/lz4*.c' 'benchmark/lz4*.h' | LC_ALL=C sort)

bazelisk build --lockfile_mode=error //decompress:decompress //reuse:reuse
export DECOMPRESS="$PWD/bazel-bin/decompress/decompress" REUSE="$PWD/bazel-bin/reuse/reuse"

# Keep the C reference programs next to the Python checks, outside the checkout.
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
cp benchmark/{build.sh,*.py,lz4*.c,lz4*.h} "$scratch/"
bash "$scratch/build.sh"
python3 -B "$scratch/check_model.py"
python3 -B "$scratch/check_binary.py"
python3 -B "$scratch/check_reuse.py"
