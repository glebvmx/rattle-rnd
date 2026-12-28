#!/usr/bin/env bash
# Build the two test drivers against the liblz4 sources used in v0.1.4.
set -euo pipefail
cd "$(dirname "$0")"
src=$(mktemp -d)
trap 'rm -rf -- "$src"' EXIT
upstream=https://raw.githubusercontent.com/lz4/lz4/dbf3c319f9f8afafc1ce69c56ba5f5040aef04d4/lib
for name in lz4.c lz4.h; do
    curl -qfsS --retry 3 --connect-timeout 15 --max-time 60 "$upstream/$name" -o "$src/$name"
done
(cd "$src" && sha256sum --strict --check - <<'SHA'
bea03ebd2511ffd0d1cbbe7221a9878e5e7291f80ae364645bf3ba6f96203fa9  lz4.c
28f12b98389ae777a12ee01d56826642011d5ac124b9e79da9ae115cb8e61e33  lz4.h
SHA
)

gcc -O3 -march=native -c "$src/lz4.c" -o "$src/lz4.o"
gcc -O3 -march=native -I"$src" -o lz4_ref lz4_ref_main.c "$src/lz4.o"
gcc -O3 -march=native -I"$src" -o lz4_safe_check lz4_safe_check.c "$src/lz4.o"
