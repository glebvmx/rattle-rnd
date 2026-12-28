#!/usr/bin/env bash
# Time the C reference. Check the Rattle CLI on the same block.
set -euo pipefail

corpus=${1:?usage: run.sh <corpus-file>}
# A command substitution would drop newlines at the end of a file name.
IFS= read -r -d '' corpus < <(realpath -ze -- "$corpus")
rounds=${ROUNDS:-5}
if [[ ! -f $corpus || ! -r $corpus ]]; then
    echo "Expected a readable regular file" >&2
    exit 2
fi
size=$(stat -c %s -- "$corpus")
# The reference driver passes the block length and round count as C ints.
if ((size > 0x7e000000)) || [[ ! $rounds =~ ^[1-9][0-9]{0,9}$ ]] || ((rounds > 2147483647)); then
    echo "Use an LZ4 block up to 2113929216 bytes and a positive 32-bit round count" >&2
    exit 2
fi

cd "$(dirname "$0")"
if [[ ! -x lz4_ref ]]; then
    ./build.sh
fi

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
./lz4_ref "$corpus" "$work/block.lz4" "$rounds"
test -s "$work/block.lz4"

if [[ -x ../bazel-bin/decompress/decompress ]]; then
    ../bazel-bin/decompress/decompress "$work/block.lz4" "$work/output" "$size"
    cmp -- "$corpus" "$work/output"
    echo "Rattle decoded all $size bytes correctly"
else
    echo 'Rattle comparison skipped. Build //decompress:decompress first.' >&2
fi
