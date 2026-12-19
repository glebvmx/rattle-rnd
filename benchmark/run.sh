#!/bin/bash
# Measures the decompressor against upstream liblz4.
set -euo pipefail
cd "$(dirname "$0")"

corpus=${1:?usage: run.sh <corpus-file>}
rounds=${ROUNDS:-5}

if [ ! -x lz4_ref ]; then
    ./build.sh
fi

echo "== liblz4 =="
./lz4_ref "$corpus" "$corpus.lz4" "$rounds"

if [ -x ../bazel-bin/rattle_rnd/decompress ]; then
    echo "== rattle-rnd =="
    ../bazel-bin/rattle_rnd/decompress "$corpus.lz4" "$corpus.out" "$rounds"
else
    echo '(the Rattle decompressor is not built yet)'
fi
