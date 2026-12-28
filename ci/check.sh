#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ci/check_inputs.sh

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
