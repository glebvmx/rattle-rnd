# LZ4 Block performance

AMD Ryzen 9 5900X 12-Core Processor · CPU 21 · siblings 9,21 · powersave · 6.12.122+deb13-amd64

## Paired regression checks

Ratios divide baseline latency by candidate latency inside each pair. Each mode requires all 48 medians ≥ 0.95 and their geometric mean ≥ 0.98. An initial interval touching its threshold triggers one full repeat. Final decisions use unrounded estimates.

| Series | Pairs per cell | Worst median | Geometric mean [95% CI] | Cells crossing 0.95 | Decision |
|---|---:|---:|---:|---:|---|
| pair-normal | 30 | 0.91694 | 1.19575 [1.18916, 1.20287] | 7 | repeat |
| combined-normal | 60 | 0.95069 | 1.20256 [1.19814, 1.20699] | 4 | pass |
| pair-strict | 30 | 0.92807 | 1.20476 [1.19504, 1.21009] | 6 | repeat |
| combined-strict | 60 | 0.96305 | 1.20941 [1.20442, 1.21348] | 3 | pass |

## Normal · 1 MiB

Median decompressed MiB/s from the 12 ms matrix. Paired intervals come from separate 8 ms batches.

| Workload | Rattle 0.1.5 | Rattle candidate | Blood | Go | liblz4 | Rust lz4_flex | Normal speedup [95% CI] | Strict speedup [95% CI] |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| zeroes | 46042 | 61139 | 78172 | 53098 | 20000 | 81462 | 0.993 [0.991, 1.002] | 0.992 [0.986, 0.999] |
| repetitive | 6404 | 64937 | 59706 | 96476 | 7596 | 55297 | 9.695 [9.177, 9.781] | 9.511 [9.336, 9.584] |
| random | 43680 | 46608 | 48241 | 15511 | 44853 | 46955 | 1.001 [0.998, 1.003] | 0.997 [0.994, 0.999] |
| json | 11139 | 11819 | 10334 | 10911 | 7434 | 9132 | 1.000 [0.996, 1.004] | 1.000 [0.998, 1.002] |
| logs | 3941 | 6343 | 5947 | 7009 | 6537 | 6599 | 1.000 [0.996, 1.002] | 0.995 [0.951, 1.000] |
| silesia | 4859 | 5004 | 4597 | 5592 | 5608 | 4936 | 0.992 [0.984, 0.997] | 0.994 [0.988, 1.000] |
| literal-heavy | 40759 | 47226 | 48851 | 15535 | 45465 | 47529 | 0.999 [0.997, 1.002] | 0.998 [0.995, 1.003] |
| match-heavy | 47543 | 64389 | 80626 | 57228 | 60379 | 85647 | 0.996 [0.988, 1.002] | 0.997 [0.986, 1.004] |

Individual median intervals use ranks 10–21 of 30 or 22–39 of 60. Geometric mean intervals use 10,000 within-cell paired bootstrap draws with seed 5900. Intervals have no multiple-comparison or adaptive stopping adjustment.
