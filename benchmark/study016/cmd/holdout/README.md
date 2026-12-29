# Independent LZ4 blocks

The holdout experiment compares Rattle v0.1.5 (A) with the selected candidate (B). Each API gets 18 cells formed from six [input families](../../../../docs/measurements/control.jsonl) and block sizes 4 KiB, 64 KiB and 1 MiB. Each pass decodes 64 MiB in independent blocks.

## Collect on the benchmark host

Run from `benchmark/study016` on Linux with Go 1.22 or newer and `taskset`. Use the original `perf/perf` and `perf_strict/perf_strict` executables under each `bazel-bin` directory. The [original driver](../../../strict_perf/driver.rt) accepts `owned` and `into`. Its Strict build calls `decode_strict` and `decode_strict_into`. The baseline SHA-256 values are N/R and X/U in [the v0.1.5 evidence](../../../../docs/measurements/independent2.json). Supply a fresh output directory.

```sh
go run ./cmd/holdout -cpu "$CPU" \
  -manifest ../../docs/measurements/control.jsonl -control "$CONTROL" \
  -base "$BASE/bazel-bin" -candidate "$CANDIDATE/bazel-bin" \
  -out "$OUT" -require-pass
```

The command verifies the pinned manifest, raw and packed files, and baseline executable hashes before measuring. It records candidate hashes and checks all executables and host settings again at the end. For each cell it opens two persistent driver processes pinned to the same logical CPU. Requests run serially. Each driver makes a first pass with full verification and reports `ready`. Two further one-pass warmups run in AB and BA order. All three passes are excluded from estimates.

Each measured request runs one pass under the driver's internal timer. The driver checks lengths and accumulates the first and last byte of each block. The harness computes that checksum independently from the raw file. Outside the timer the driver rechecks every output byte and asserts stable output-window identity. File I/O, process start and verification stay outside measured times.

## Decisions and replay

For each API, seed 5900 shuffles the cells and the 15 AB / 15 BA pairs in each cell. Each process reports nanoseconds per 64 MiB pass. Positive times, pair order, fixture identity and counts are verified again on replay. Per-cell estimates use median A/B latency ratios. The same [intervals and regression criteria](../../README.md#statistics-and-outputs) apply with 18 equally weighted medians. If any initial interval includes its threshold, the command automatically repeats that entire API once with schedule seed 5901. Results then include the initial and pooled estimates. The statistical bootstrap always uses seed 5900.

```sh
go run ./cmd/holdout -in "$OUT" -out "$REPLAY" -require-pass
diff -ru "$OUT" "$REPLAY"
```

Replay requires the manifest and the original `raw.json` and `raw.csv`. It checks all four APIs, regenerates the schedule and recomputes the decisions without starting any decoder. The two raw files retain the individual observations. `raw.json` includes the CPU, operating system, executable identities and capture times. `summary.csv` contains paired results and median decompressed MiB/s. `gates.csv` shows the minimum ratio and geometric mean with its interval for each API. With `-require-pass` the command writes evidence before returning an error for a failed performance criterion.
