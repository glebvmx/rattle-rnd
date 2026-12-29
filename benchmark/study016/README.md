# Recompute the LZ4 v0.1.6 study

Run these commands in `benchmark/study016` with Go 1.22 or newer on a 64-bit host. The analysis uses only the standard library. Choose a fresh output directory under an existing parent. See [collection instructions](REPRODUCE.md) for the pinned tools, benchmark commands and profiling procedure.

```sh
RESULTS=../../docs/measurements/v016/raw
REPORT="$(mktemp -d)/report"
go test ./...
go vet ./...
go run . -in "$RESULTS" -out "$REPORT" -require-pass
```

[Independent-block measurements](cmd/holdout/README.md) exercise all four APIs on a separate corpus. The main command analyzes existing measurements from the [Blood benchmark](https://github.com/glebvmx/blood-lz4/tree/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7). It reads these directories under `$RESULTS`.

| Directory | Contents |
|---|---|
| `matrix-base`, `matrix-final` | `cmd/bench` raw CSV, raw JSON and summary CSV. The baseline includes Rattle 0.1.5. The final matrix includes the candidate, Blood, Go, liblz4 and Rust. |
| `pair-normal`, `pair-strict` | `cmd/pair` raw and summary CSVs with 30 pairs on each of 48 blocks. A is the pinned baseline and B the candidate. |
| `repeat-normal`, `repeat-strict` | One additional 30-pair series per mode that meets the repeat rule. Use the same 48 cases. |
| `pilot-*`, `vs-*` | Exploratory pairs and controls. The two required `pilot-equal-aa-*` controls run the baseline twice at 16 MiB. In the five required `vs-*` comparisons A is the pinned control (Blood in both modes, Go, C and Rust in Normal) and B the candidate. |
| `offsets-base`, `offsets-final` | `cmd/offsets` raw and summary CSVs for Rattle Normal, 128 distances × 5 lengths × 30 samples. |
| `pmu-base`, `pmu-final` | `cmd/pmu` counts.csv for Rattle Normal on four 1 MiB cases, three repetitions per event group. |

Use `-partial` for a preview starting with a complete `matrix-base` and for replay of exploratory runs using the original adaptive calibration. Exclude incomplete captures from the input. Final pairs and comparisons require fixed 4 + 16 passes at 16 MiB after an [A/A calibration check](REPRODUCE.md#3-time-the-baseline-pilots-and-final-candidate). All other sizes use the 8 ms target. With `-require-pass` the analyzer exits unsuccessfully after writing evidence if either mode fails or needs a repeat. Check `gates.csv` before publishing. The command never starts measurements.

## Identity and validation

The four controls and the baseline match the [historical executables](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/results/v0.1.2/runners.sha256). The candidate SHA-256 comes from the final matrix. The tool verifies matching digests in the paired comparisons and sweep. PMU CSVs contain neither executable nor fixture hashes. Check the collection manifest separately. The timing harness checks actual output bytes, lengths and rotating checksums during collection. Offline verification checks checksum ranges and consistency at each calibrated iteration count.

Recompute the two pinned fixture manifest hashes from the Blood checkout. These identify both compressed and decoded bytes, independent of the CPU and measurements.

```sh
tail -n +2 results/v0.1.2/paired/summary.csv |
  awk -F, '{print $1","$2","$3","$5","$4}' | LC_ALL=C sort | sha256sum
tail -n +2 results/v0.1.2/offsets/summary.csv |
  cut -d, -f1,2,4,5,22,23 | LC_ALL=C sort -u | sha256sum
```

## Statistics and outputs

The estimator uses the median of A/B latency ratios within paired observations. Thirty pairs include 15 in each order. Per-cell 95% intervals take the 10th and 21st ordered ratios. Each mode weights the 48 medians equally in its geometric mean. Its percentile bootstrap uses 10,000 draws, Go `math/rand.NewSource(5900)`, intact pairs resampled within each cell, and linear interpolation at 0.025 and 0.975. Cell order follows the workload list and ascending sizes in `main.go`.

A mode requires every median ≥ 0.95 and geometric mean ≥ 0.98. If any initial interval contains its threshold, collect one full additional series for that mode. Pool 60 pairs per cell and use ranks 22 and 39. The final decision uses unrounded point estimates. Intervals are individual and unadjusted for multiple comparisons or the repeat rule.

The report contains `summary.md`, `matrix.csv`, `pairs.csv`, `gates.csv`, `offsets.csv`, `pmu.csv` and four SVGs. The matrix uses the median of decoded MiB/s. The sweep follows Blood and converts the median latency to MiB/s. PMU counts use warmup plus timed bytes and preserve missing events as `N/A`. Pair and sweep directories get `raw.json` and PMU directories get `counts.json` beneath the output root. These exports retain all CSV fields as strings in `Columns` and `Rows`, preserving large integers. Existing exports beside input CSVs are checked for agreement.
