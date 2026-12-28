#!/usr/bin/env bash
# Add the experimental S2 control to a tree prepared with 'prepare.sh candidate'.
set -euo pipefail
here="$(dirname "$0")"
mkdir perf_scan
mkdir perf_scan/src
cp -R perf/proofs perf_scan/
sed 's/name = "perf"/name = "perf_scan"/' perf/BUILD.bazel > perf_scan/BUILD.bazel
sed 's/lz4::decode/prepass_decode/g' perf/src/main.rt > perf_scan/src/main.rt
cat "$here/prepass.rt" >> perf_scan/src/main.rt
