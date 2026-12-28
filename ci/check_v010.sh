#!/usr/bin/env bash
# Manual compatibility check for the original Linux x86_64 release.
set -euo pipefail
if [[ $# != 1 || ! -f $1 ]]; then
    echo "Usage: bash $0 /path/to/rattle-rnd-v0.1.0-linux-x86_64.tar.xz" >&2
    exit 2
fi

scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
archive="$scratch/rattle-rnd-v0.1.0-linux-x86_64.tar.xz"
sha=b25bc6fe6a322f5d66d139eaa82ccf8d11223082a8d897230a74c620367dd5a9
cp -- "$1" "$archive"
printf '%s  %s\n' "$sha" "$archive" | sha256sum --strict --check -
tar -xJf "$archive" -C "$scratch"
bin="$scratch/rattle-rnd-v0.1.0"
(cd "$bin" && sha256sum --strict --check SHA256SUMS)

export DECOMPRESS="$bin/decompress" REUSE="$bin/reuse"
cp "$(dirname "$0")"/../benchmark/*.py "$bin/lz4_ref" "$bin/lz4_safe_check" "$scratch/"
python3 -B "$scratch/check_model.py"
python3 -B "$scratch/check_binary.py"
python3 -B "$scratch/check_reuse.py" --legacy
