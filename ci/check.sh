#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
sha256sum --strict --check delivery/inputs.sha256
# Also catch newly added files that would change the crate's source set.
diff -u <(awk '{print $2}' delivery/inputs.sha256 | LC_ALL=C sort) \
    <(git ls-files -- .bazelignore .bazelrc .bazelversion .gitignore BUILD.bazel MODULE.bazel MODULE.bazel.lock \
        src specs proofs lemmas decompress reuse ci/BUILD.bazel ci/check.bzl ci/src ci/proofs 'benchmark/lz4*.c' 'benchmark/lz4*.h' | LC_ALL=C sort)
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
# The v0.1.0 programs are a release asset. They aren't part of the source tree.
archive=rattle-rnd-v0.1.0-linux-x86_64.tar.xz
curl -fsSL --retry 3 -o "$scratch/$archive" \
    "https://github.com/glebvmx/rattle-rnd/releases/download/v0.1.0/$archive"
(cd "$scratch" && sha256sum --strict --check -) < delivery/SHA256SUMS
tar -xJf "$scratch/$archive" -C "$scratch"
bin="$scratch/rattle-rnd-v0.1.0"
(cd "$bin" && sha256sum --strict --check SHA256SUMS)
export DECOMPRESS="$bin/decompress" REUSE="$bin/reuse"
cp -r benchmark "$scratch/benchmark"
cp "$bin/lz4_ref" "$bin/lz4_safe_check" "$scratch/benchmark/"
python3 -B "$scratch/benchmark/check_model.py"
python3 -B "$scratch/benchmark/check_binary.py"
python3 -B "$scratch/benchmark/check_reuse.py"
