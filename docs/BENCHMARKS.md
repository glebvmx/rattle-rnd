# Where the time went

These experiments cover buffer policies, an early comparison with liblz4 and a direct comparison of the paired decoder with v0.1.2 on independent data.

## Strict decoding in the 0.1.4 candidate

The [performance section](STRICT_LZ4.md#13-measuring-the-cost) compares the 0.1.3 and 0.1.4 permissive entry points, both 0.1.4 strict allocation policies, a separate pass over the compressed block and liblz4 1.12.0. The matrix uses 18 balanced rounds of four passes over 18 inputs on CPU 4 of a Ryzen 9 5900X.

Strict reuse took 1.09% less time than permissive reuse in this run. Even the two identical permissive executables showed a small systematic difference, so the experiment cannot establish a speedup. A separate pass took 57.90% more time than strict reuse. Strict reuse achieved 87.54% of liblz4 throughput across the matrix.

[Protocol](../benchmark/strict_perf/README.md) · [Timings](measurements/strict.csv) · [Environment and peak memory](measurements/strict.json)

```sh
python3 benchmark/strict_perf/analyze.py docs/measurements/strict.csv
```

## Reusing a window in r1

One Ryzen 9 5900X core (CPU 4), Linux x86-64, THP always and the powersave governor. Each input is one independent raw block produced with LZ4_compress_default 1.10.0. Four driver invocations ran five rounds each. Each invocation dropped its first round. The four modes rotate within each round. The timer excludes file access and byte comparison. The reuse modes touch the output before timing. Each rate divides output bytes by the median of 16 durations. MB is decimal.

| Output | decode | Capacity hint | Clear and reuse | Reuse |
| --- | ---: | ---: | ---: | ---: |
| Source archive, 262,359,040 bytes | 2,665 | 2,911 | 3,120 | 4,170 |
| Random bytes, 50 MB | 5,365 | 5,321 | 5,464 | 9,422 |
| Zeros, 50 MB | 6,876 | 7,925 | 6,502 | 12,181 |
| Repeated 1 KiB pattern, 50 MB | 7,444 | 8,490 | 6,843 | 13,359 |

On the archive the size hint took 90.13 ms and reuse took 62.92 ms. This gives **43.24% more throughput** or about 30.2% less time. Clearing the reusable window inside the timer took 84.08 ms including decoding. That control isolates the explicit fill more closely. The allocating comparison also includes page and allocator effects.

[Per-call times and stream hashes](measurements/r1.json) allow recalculation without access to the original files. To measure the current decoder on another block, [build the drivers](DEVELOPMENT.md#building) and run the following four times. The table above records the original r1 decoder.

```sh
./bazel-bin/reuse/reuse block.lz4 original 5
```

The columns are mode and nanoseconds. Drop the first four lines of each run. Modes 0, 1, 2 and 3 select decode, capacity, reuse and clear plus reuse. For each mode, divide 1,000 times the number of original bytes by median nanoseconds.

## A separate native comparison

A later r2 experiment combined a short literal and non-overlapping match path. It used O3 whole-program Rattle and GCC 14.2 with O3 and LTO for liblz4 1.12.0, both targeting x86-64-v3 without PGO. The r2 change is absent from v0.1.0. On the familiar whole archive the native drivers reached 4,388.74 MB/s for r2 and 5,321.07 MB/s for C. The target was 5,500 MB/s.

Six other sources contributed 64 MiB each. They cover Noto fonts, a libLLVM ELF file, Wikimedia pageviews, CP2K parameters, Boost headers and cppreference HTML. Each was partitioned into independent 4 KiB, 64 KiB and 1 MiB blocks. Both decoders received identical compressed bytes. C received a capacity of n and Rattle used an initialized length of n + 64. Each timed packet ran 32 passes, 2 GiB per side. Both native loops checked lengths and consumed the first and last bytes of each block. Untimed passes checked every byte. The order of the two drivers was balanced over 30 pairs after two warm-ups per cell.

For each pair the rate ratio is C time divided by Rattle time. Take a median within each cell and a geometric mean across all 18 cells. For 10,000 bootstrap samples with seed 5900, resample six families with replacement, retain all sizes, and resample 30 whole pairs per size. The resulting ratio was **84.18%** with a 95% interval of **81.52–87.12%**. All 18 cell medians were below parity. The lower bound needed to reach 105%. This experiment missed that goal.

[Paired timings](measurements/pairs.csv) · [Input digests](measurements/control.jsonl) · [Sources](measurements/sources.json) · [Recalculate](measurements/analyze.py)

The six families have equal weights. This interval describes the selected families and the observed variation on this processor. It cannot predict other hardware, compilers or application workloads. The raw corpora and experimental binaries are outside this distribution.

The [earlier CLI measurements](DEVELOPMENT.md#how-fast-it-is) use a different machine and best-of-nine process timings. Keep these experiments separate.

## Paired decoding vs v0.1.2

On one core of a Ryzen 9 5900X, the paired decoder (r10) was **18.15% faster** than [v0.1.2](https://github.com/glebvmx/rattle-rnd/tree/v0.1.2) across the three inputs below. It won all 36 paired rounds. These results apply to the selected 64 KiB blocks. They do not measure the CLI or predict a speedup for other block sizes.

| Input | v0.1.2 MB/s | r10 MB/s | liblz4 MB/s | r10 vs v0.1.2 |
| --- | ---: | ---: | ---: | ---: |
| Boost headers | 4,645 | 5,147 | 6,068 | +10.81% |
| CP2K parameters | 2,406 | 3,083 | 3,191 | +28.14% |
| LLVM ELF | 3,168 | 3,680 | 4,259 | +16.16% |

Both Rattle decoders used the same whole-program O3 timing driver, compiler (3237c1496) and reusable output window. The baseline used the tag's sources and matched all three proof digests. The C reference was liblz4 1.12.0. Each input comprised 1,024 independent blocks from the [control set](measurements/control.jsonl). The drivers checked every byte before timing, then checked lengths and summed the first and last byte of each output during timing.

After two warmups, each round timed 32 passes per decoder (2 GiB of output). All six execution orders occurred twice per input. In the [raw timings](measurements/v012-r10.csv), B denotes v0.1.2, T denotes r10 and C denotes liblz4. Compute MB/s as 1,000 times bytes divided by median nanoseconds. For relative speed, take the median of the paired time ratios within each input, then the geometric mean across the three inputs. The [analysis script](measurements/analyze.py) also recalculates the earlier experiments.
