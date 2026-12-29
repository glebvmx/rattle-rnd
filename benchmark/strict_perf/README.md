# Timing strict LZ4 blocks

[analyze.py](analyze.py) needs Python 3.11+ and the saved timings. It validates the
sample counts, block sizes, positions and ordered adjacencies before computing
the estimates. Run from the repository root.

```sh
python3 benchmark/strict_perf/analyze.py docs/measurements/strict.csv
```

| Calls | Allocate and drop | Reuse |
| --- | --- | --- |
| v0.1.3 permissive | A | I |
| v0.1.4 permissive | B | J |
| v0.1.4 strict (S1) | S | T |
| Experimental structural prepass (S2) | P | Q |
| liblz4 1.12.0 `LZ4_decompress_safe` | | C |

S1 tracks the last match during the decode. [S2](prepass.rt) reads the token
boundaries and tests the tail before calling the permissive decoder, which
still checks offsets and performs the copies. S2 is an **unproved timing
control** in the benchmark executable. It is outside the library and its API.

Each [cell](../../docs/measurements/control.jsonl) contains 64 MiB of raw
data and the same data compressed in independent blocks. The sampler pins
all child processes to one logical CPU and runs one at a time. Each child
loads the files, indexes the blocks and does an initial pass. Two additional
one-pass warmups run in opposite orders. The sampler then uses 18 orders
from a randomized Williams design. Each mode runs twice at each position
and immediately precedes each other mode twice. A timed batch decodes four
passes, checks every output length and sums the two end bytes of each
block. Between batches the child decodes the corpus again, checking every
byte. Only the timed batch enters the CSV. The Rattle reuse drivers start
with an initialized `n + 64` byte window and check that its address, length
and capacity stay fixed. C receives capacity `n`. The allocating modes
include allocating and freeing each result.

In [strict.csv](../../docs/measurements/strict.csv), `blocks` and `bytes` are
per pass and each mode column is elapsed nanoseconds for the entire batch.
Latency is the batch average time per block. The script reports cell medians
and divides the block size by median latency for decimal MB/s. For a ratio
like SB it takes the median of S time divided by B time within each cell,
then the geometric mean across all 18 cells. Each bootstrap draw samples
six families with replacement, keeps all three sizes and resamples 18
complete matched rounds in each selected cell. The 95% interval uses
the 250th and 9,750th sorted values of 10,000 draws with seed 5900.
[strict.json](../../docs/measurements/strict.json) records the process peak
resident set size (`VmHWM`, KiB), which includes input, reference, block
index, allocator and executable pages. It cannot isolate decoder heap use.

For a summary by block size, take the geometric mean of the six family
medians for each mode. This gives equal weight to each input family. The
following command prints decimal MB/s and ns/block for each size and the
geometric mean rate across all cells.

```sh
cd benchmark/strict_perf
python3 - <<'PY'
from analyze import MODES, SIZES, load
from pathlib import Path
from statistics import geometric_mean, median
cells = load(Path("../../docs/measurements/strict.csv"))
for k in MODES:
    times = [(n, median(r[k] for r in rows)) for (_, n), rows in cells.items()]
    for n in SIZES:
        ns = geometric_mean(t for size, t in times if size == n)
        print(n, k, round(1000 * n / ns, 1), round(ns, 1))
    print("all", k, round(geometric_mean(1000 * n / t for n, t in times), 1))
PY
```

## Which code ran

The baseline used the sources from
[v0.1.3](https://github.com/glebvmx/rattle-rnd/tree/450fb2a27efc87268895c3a9b51ef98912d0ad8b).
The candidate used the S1 snapshot with `src/lib.rt` SHA-256
`733196fcc3bdbdbbfd05ed32dea79165fdb3504686c8d5793f6be3426cfe87fa`.
The diff to [the implementation commit](https://github.com/glebvmx/rattle-rnd/tree/e453cdc8f572f17fa199f67031d1892aef81597f)
in that file consists of comments and one blank line. The commit also imports
`Trace.antt` for proof checking only. The two whole-program permissive timing
executables compared byte for byte equal (SHA-256
`c73b27d7994367371403f2cb8398aee07f7aec3eaad1f837dc2a007fa4b60cbc`).
This observation applies to these two builds of this driver. Despite their
identical bytes the measured paired throughput changes were −0.99% for
allocation and −0.17% for reuse. The intervals exclude zero even for this
control. They capture variation within the sampled families and rounds.
They miss systematic effects such as a fixed process assignment for each
mode across the rounds of a cell. Interpret differences near 1% cautiously.

The Rattle targets used Bazel 9.3.1, O3, whole-program optimization and
the default x86-64-v3 target of Rattle
`3237c1496bb7566637d2bacf51c67d8c984d4e56` (compiler SHA-256
`f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0`).
The pre-existing C control was built with GCC 14.2.0 (Debian 14.2.0-19),
`-O3 -march=x86-64-v3 -mtune=generic -flto` and the project's
[liblz4 source](https://github.com/lz4/lz4/blob/dbf3c319f9f8afafc1ce69c56ba5f5040aef04d4/lib/lz4.c). Its source driver SHA-256 is
`30c07b0a0caae80955537f9452efb3c6d26bd2a298146c4d3a78be9b5fe9b3f6`.

## Running another experiment

Use two disposable trees, `baseline` at v0.1.3 and `candidate` at the
revision under test, with [the pinned Rattle compiler](../../docs/DEVELOPMENT.md#connect-an-existing-rattle-checkout)
available through `vendor/rattle` in both. The scripts create new Bazel
targets from [one template](driver.rt) without editing the library.

```sh
tools=$PWD/candidate/benchmark/strict_perf
(cd baseline && bash "$tools/prepare.sh" baseline &&
 bazelisk build --lockfile_mode=error //perf:perf)
(cd candidate && bash "$tools/prepare.sh" candidate && bash "$tools/prepass.sh" &&
 bazelisk build --lockfile_mode=error //perf:perf //perf_strict:perf_strict //perf_scan:perf_scan)
```

The full rerun additionally requires the source supplement
`rattle-v014-bench-supplement` with the historical C timing driver
`batch.c` and corpus preparation scripts. Neither the corpus nor executable
programs are distributed here. Use the [source list](../../docs/measurements/sources.json)
with the supplement's instructions. A pack is a sequence of little-endian
u32 raw and compressed lengths followed by that many compressed bytes,
produced with `LZ4_compress_default` 1.10.0. The sampler checks the SHA-256
of every pack and raw input against the control manifest.

```sh
python3 "$tools/measure.py" baseline/bazel-bin/perf/perf \
  candidate/bazel-bin/perf/perf candidate/bazel-bin/perf_strict/perf_strict \
  candidate/bazel-bin/perf_scan/perf_scan liblz4-batch-r1 \
  control candidate/docs/measurements/control.jsonl run --cpu 4 --passes 4
python3 "$tools/analyze.py" run/strict.csv
```

Choose an available CPU with Linux frequency governor information in sysfs.
Timing results are specific to the hardware, compiler and selected families.

## Comparing a replacement with v0.1.4

Use `--paired` for an independent implementation. Keep the v0.1.4 S1
drivers, the C control and the original corpus. The sampler verifies their
SHA-256 values against [the original run](../../docs/measurements/strict.json)
and checks each input against its [manifest](../../docs/measurements/control.jsonl).
Only the candidate needs new driver targets. Neither the historical library
nor any benchmark executable is part of the distributed package.

| Calls | Allocate and drop | Reuse |
| --- | --- | --- |
| v0.1.4 permissive | B | J |
| v0.1.4 strict | S | T |
| Candidate permissive | N | R |
| Candidate strict | X | U |
| liblz4 | | C |

Run from a disposable candidate tree. Set `OLD` to the directory containing
the saved v0.1.4 `perf` and `perf_strict` target directories. Set `C` to
the C control's executable path and `CONTROL` to the corpus directory.

```sh
tools=benchmark/strict_perf
bash "$tools/prepare.sh" candidate
bazelisk build --lockfile_mode=error //perf:perf //perf_strict:perf_strict
drivers=("$OLD/perf/perf" "$OLD/perf_strict/perf_strict"
         bazel-bin/perf/perf bazel-bin/perf_strict/perf_strict "$C")
inputs=("$CONTROL" docs/measurements/control.jsonl)
python3 "$tools/measure.py" --paired "${drivers[@]}" "${inputs[@]}" ../trial1 --cpu 4
python3 "$tools/analyze.py" --paired ../trial1/paired.csv
```

The paired time ratio BN is B time divided by N time, which equals N
throughput divided by B throughput. The same direction applies to SX, JR
and TU. Each mode must reach 98% of v0.1.4 by geometric mean of the 18
cell medians, and 95% in every cell. Check the unrounded ratios. Each
CSV must travel with its JSON metadata under the same basename.

A borderline first series prints a second-run request and exits with
status 2. This happens when a target lies in the 95% bootstrap interval
for a mode or between the fifth and fourteenth paired ratios in a cell
after sorting its 18 rounds. In that case run one additional balanced
series with seed 5901 and combine all 36 rounds per cell.

```sh
python3 "$tools/measure.py" --paired --second "${drivers[@]}" "${inputs[@]}" ../trial2 --cpu 4
python3 "$tools/analyze.py" --paired ../trial1/paired.csv ../trial2/paired.csv
```

The pooled analysis checks the two seeds, executable hashes and machine
settings before reporting the final point estimates. A failed threshold
exits with status 1. The original strict and prepass report remains available
through the default commands above.
