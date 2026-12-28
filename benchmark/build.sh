#!/bin/bash
# Builds the C programs that the benchmark and the model check run: upstream
# liblz4, the C library that the kernel port follows.
set -euo pipefail
cd "$(dirname "$0")"

gcc -O3 -march=native -o lz4_ref lz4_ref_main.c lz4_reference.c -I.
gcc -O3 -march=native -o lz4_safe_check lz4_safe_check.c lz4_reference.c -I.
echo 'built lz4_ref and lz4_safe_check'
