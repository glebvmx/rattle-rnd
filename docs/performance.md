# Long overlapping matches in Rattle LZ4

[Русский](performance.ru.md) · [All medians and intervals](measurements/v016/report/summary.md) · [Reproduce](../benchmark/study016/REPRODUCE.md)

**The 1 MiB repetitive block reached 64,937 MiB/s in Normal, with a paired speedup of 9.695× [9.177, 9.781] over v0.1.5.** Silesia also met its throughput goal. JSON and logs missed theirs by 1.5% and 2.4%. The main change removes a dependency on recently written bytes in long matches. It leaves the common short-sequence parser alone.

## 1 MiB results

| Normal · MiB/s | 0.1.5 | 0.1.6 [95% CI] | Goal | Blood | Go | liblz4 | Rust | Paired speedup [95% CI] |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Repetitive | 6,404 | 64,937 [64,722, 65,047] | 50,000 | 59,706 | 96,476 | 7,596 | 55,297 | 9.695 [9.177, 9.781] |
| JSON | 11,139 | 11,819 [10,749, 12,263] | 12,000 | 10,334 | 10,911 | 7,434 | 9,132 | 1.000 [0.996, 1.004] |
| Silesia | 4,859 | 5,004 [4,998, 5,020] | 4,800 | 4,597 | 5,592 | 5,608 | 4,936 | 0.992 [0.984, 0.997] |
| Logs | 3,941 | 6,343 [6,072, 6,357] | 6,500 | 5,947 | 7,009 | 6,537 | 6,599 | 1.000 [0.996, 1.002] |

The paired Silesia estimate is a small loss despite meeting the absolute goal. Neither JSON nor logs shows a clear change in Normal. Strict repetitive gained 9.511× [9.336, 9.584]. [All sizes and modes](measurements/v016/report/matrix.csv) include zeroes, random, literal-heavy and match-heavy.

![Throughput of six decoders on the same input blocks](measurements/v016/report/performance.svg)

Use the [paired latency ratios](measurements/v016/report/pairs.csv) to estimate changes. Baseline and final throughput matrices were collected at different times on a shared host. A ratio of those two medians can give a misleading impression of a gain. These are warmed single-core measurements of independent raw blocks with reusable buffers. They exclude process startup, file I/O, output verification and the initial allocation. They give no estimate of frame parsing, cold-cache performance or total application latency.

## Why distance 56 matters

The [Blood investigation](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/performance.md) found an 8.31× gain in its own decoder and 45.3% of Rattle cycle samples on one store. We restored the [v0.1.5 sources](https://github.com/glebvmx/rattle-rnd/commit/5fdfae7de9def70c0ff9131015d52b8feb4e4057) and used the original executable, SHA-256 starting with `4d5d83b9`. The 4,194-byte compressed repetitive input has a single 1,048,500-byte match. Its first 56 bytes form the dictionary. At output cursor P, the 32-byte load reads [P−56, P−24). It needs 24 bytes from one recent store and eight from the next.

The [baseline listing](measurements/v016/raw/asm/base-decode_into.txt) shows two ordered 32-byte transfers per loop. The [new listing](measurements/v016/raw/asm/final-expand.txt) retains that width. The important change is how far back the load reaches.

```asm
; v0.1.5 decode_into
161d7  vmovups ymm0,[rcx+rdx]
161dc  vmovups [r9+rdx],ymm0
161e2  vmovups ymm0,[rcx+rdx+0x20]
161e8  vmovups [r9+rdx+0x20],ymm0

; candidate expand, after the initial lanes
157a9  cmp     rsi,r9
157ac  cmovae  r8,r9
157b0  cmp     r8,0x200
157b7  jb      15770
...
157c9  vmovups ymm0,[rsi+rdx]
157ce  vmovups [rdi+rdx],ymm0
157d3  vmovups ymm0,[rsi+rdx+0x20]
157d9  vmovups [rdi+rdx+0x20],ymm0
```

[Before](measurements/v016/raw/pmu-base/stacks/leaf-offsets.csv), 385 of 919 samples landed at 0x161dc (41.89%) and 412 at 0x161e8 (44.83%). [After](measurements/v016/raw/pmu-final/stacks/leaf-offsets.csv), 219 of 603 samples landed on the increment at 0x157df and 161 on the store at 0x157d9. Sampling can skid. The share of samples is not the fraction of time an individual instruction stalled.

| Repetitive, Normal | 0.1.5 | Candidate |
|---|---:|---:|
| Cycles per output byte | 0.67127 | 0.08018 |
| Instructions per byte | 0.14553 | 0.14539 |
| Instructions per cycle | 0.217 | 1.813 |
| Zen 3 STLI Other per byte | 0.10823 | 0.00363 |
| Cache misses per byte | 0.00052 | 0.00092 |

![PMU measurements on four inputs](measurements/v016/report/pmu.svg)

The [PMU data](measurements/v016/report/pmu.csv) show nearly the same instruction count and an approximately 30-fold drop in the store/load interaction event. Cache misses increased slightly. The event is a proxy. Together with the code and the change at unaligned distances this supports a store-to-load forwarding bottleneck. It cannot establish which forwarding rule applied or assign an exact cycle cost. The unavailable back-end stall count stays N/A.

## Change to the copier

[Blood](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/src/block.blood) grows an initialized prefix with disjoint copies. [Rattle](../src/lib.rt) uses bounded 32-byte snapshots of the initialized window. For lengths ≥256 and distances 2–127 it commits at most one period per step. Once two periods fit it doubles the displacement. At distance 56 the sequence is 56 → 112 → 224 → 448 → 896. After 864 committed bytes the remaining copies read 896 bytes back. A multiple of the distance preserves the phase even when the lane width does not divide the period. Distance one keeps the native fill. The paired parser, public API and ending policies stay unchanged.

![Offset sweep for single matches](measurements/v016/report/offsets.svg)

In the [single-match sweep](measurements/v016/report/offsets.csv), a 65,536-byte match at distances 56, 64 and 65 gave 6,302, 24,373 and 11,747 MiB/s in the baseline. With the new loop these points gave 80,600, 83,412 and 47,971. We measured all 128 offsets at five lengths, including small matches and distance one. The denominator includes 128 history bytes and five final literals. The sweeps ran separately, so compare the shape of the curves as well as the heights.

The [fixture breakdown](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/results/v0.1.1/shape/shape.csv) explains why this cannot make every block faster. The longest JSON match is 46 bytes and the longest logs match is 36. Logs has no overlap at all. Silesia has 2,112 overlapping match bytes and 401,109 literal bytes. The Silesia block samples a fixed corpus and does not represent every file.

## Experimental decisions

[Source patches and executable identities](measurements/v016/variants/) · [Raw observations](measurements/v016/raw/) · [All paired estimates](measurements/v016/report/pairs.csv)

Each number below is a within-pair speed ratio. Early pilots screen designs on a subset of blocks. They are sensitive to code layout, CPU load and sampling. A change on a literal-only block cannot be directly attributed to a new match algorithm.

| Candidate | Observation and decision |
|---|---|
| A versus baseline | 6.25× repetitive but 0.895× JSON Normal at 1 MiB. Move dispatch outside the paired parser. |
| B3 versus A | Four lanes gained 1.14× on repetitive but gave 0.912× on 64-byte match-heavy. B and B2 failed proof checking and produced no timings. |
| C versus A | Moving the fill into the inline dispatch gave 0.925× on JSON Strict. Keep the existing fill in the helper. |
| D and E versus A | A 64-byte bounded match probe improved logs (1.076×) but cost JSON (0.841×). A 32-byte literal fallback gave 0.884× on 64-byte repetitive. |
| Fgit versus baseline | Exact bounded copies plus a scalar tail gave 9.34× on repetitive and 0.915× on 4 KiB random Normal. Retain slack. |
| G, H, I versus baseline | Dispatch below 512 gave 0.885× on 1 KiB logs Strict. A cutoff of 128 alone gave 0.825× on 4 KiB random. Outlining the literal copy gave 0.770× on 64-byte repetitive Strict. |
| J, L, M versus baseline | Four lanes under shared dispatch gave 0.930× on 1 KiB logs Strict. Inlining the four-lane variant or reducing the seeding target left 4 KiB random Normal at 0.752× or 0.921×. |
| K and N | K only handles distances below 64. N retains its inline seed inside the expansion helper and also covers the slow 65–95 and 97–127 regions. The original large-block experiment exposed a calibration problem described below. |

## Experimental controls and decision

We ran the [Blood protocol](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/perf-method.md) on one Ryzen 9 5900X, Linux 6.12.122, CPU 21, sibling 9, powersave. Other builds shared the machine. The 48 pairs of compressed and decoded hashes match the [seven-configuration study](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/rust-method.md). We restored its Blood 0.1.1, Go pierrec/lz4 v4.2.0 with assembly, liblz4 1.12.0 and Rust lz4_flex 1.0.1 executables. The Rattle runner uses the same source, pinned compiler and O3 settings for both versions.

The matrices use 30 fresh processes per cell targeting 12 ms each. Pairs use 30 adjacent observations per cell, 15 in each order, shuffled with a fixed seed. Warmup is the larger of three and one quarter of the timed count, rounded down. PMU runs used CPU 19, 32 warmups, three trials per event set and separate 997 Hz user-cycle profiles with frame pointers. Counts include startup and warmup. Divide by all decoded bytes, including warmup. No hardware isolation or frequency lock was applied.

**Why we changed calibration.** With independent 8 ms calibration the [first K evaluation](measurements/v016/diagnostics/K/report/gates.csv) failed on 16 MiB literal-heavy Strict at 0.921× after 60 pairs. [N](measurements/v016/diagnostics/N/gates.csv) also failed at 0.918× [0.891, 0.998]. That block has no match. With identical v0.1.5 executables the same procedure produced 0.752–1.859× across the 16 largest cells. One [match-heavy comparison](measurements/v016/raw/pilot-aa-16m-normal/raw.csv) gave the two sides 4 and 27 decodes. Different warmup and timed counts can give each process different exposure to memory pressure.

For the second protocol we fixed **every** 16 MiB case at four warmups and 16 timed decodes on both sides. The smaller sizes still target 8 ms. A/A then ranged from 0.990 to 1.004 across [Normal](measurements/v016/raw/pilot-equal-aa-normal/summary.csv) and [Strict](measurements/v016/raw/pilot-equal-aa-strict/summary.csv). Host load also changed. We cannot attribute the entire difference to calibration. We retained the original results, chose N for the broader distance range, and ran both full matrices of pairs again under the corrected protocol. The two protocols are reported separately. K was not retested under the corrected protocol.

For each mode, take the geometric mean of 48 equally weighted median latency ratios. Each cell must reach 0.95 and each mean 0.98. If an initial interval contains its limit, repeat the entire mode once in reverse case order and pool both series. The median intervals use ranks 10 and 21 for 30 pairs or 22 and 39 for 60. Mean intervals use 10,000 stratified bootstrap draws of intact pairs, seed 5900. Decisions use unrounded point estimates. Intervals are nominal 95%, without correction for multiple tests, design selection or the repeat rule.

![Paired results for all sizes and both policies](measurements/v016/report/speedup.svg)

[Both modes](measurements/v016/report/gates.csv) needed the second series. Across 60 pairs per cell, Normal reached 1.20256× [1.19814, 1.20699] and Strict 1.20941× [1.20442, 1.21348]. The worst cell in each mode was 1 KiB logs. Normal narrowly passed at 0.95069 [0.94017, 0.95729] and Strict reached 0.96305 [0.95112, 0.97150]. Four Normal and three Strict intervals still contain the cell threshold. The measurements support acceptance under the point-estimate rule, with residual uncertainty especially on small logs.

The [independent corpus](measurements/v016/holdout/summary.csv) covers six families at three sizes, with 64 MiB decoded per pass. Three APIs needed a repeat. The separate [API checks](measurements/v016/holdout/gates.csv) passed, with modest decreases in the geometric means. A strict owned 1 MiB source block gave 0.95924 [0.91097, 0.99952]. A loss exceeding 5% is plausible on that workload.

| API | Pairs per cell | Geometric mean [95% CI] | Minimum |
|---|---:|---:|---:|
| `decode` | 60 | 0.99423 [0.99291, 0.99688] | 0.98476 |
| `decode_strict` | 60 | 0.99406 [0.99120, 0.99713] | 0.95924 |
| `decode_into` | 60 | 0.99615 [0.99455, 0.99709] | 0.98526 |
| `decode_strict_into` | 30 | 0.99515 [0.99400, 0.99942] | 0.98608 |

**Head-to-head comparisons, 1 MiB.** Each cell below uses 30 additional pairs. Values divide the control's latency by Rattle's. A ratio above one favors Rattle. The [full table](measurements/v016/report/pairs.csv) has individual intervals and both executable hashes for all 240 comparisons. Host load fell before this series. Do not combine absolute rates from different runs.

| Policy and control | Repetitive | JSON | Silesia | Logs |
|---|---:|---:|---:|---:|
| Normal · Blood | 1.084 | 1.125 | 1.090 | 1.062 |
| Normal · Go | 0.674 | 1.120 | 0.901 | 0.906 |
| Normal · liblz4 | 8.576 | 1.640 | 0.892 | 0.968 |
| Normal · Rust | 1.170 | 1.328 | 1.015 | 0.959 |
| Strict · Blood | 1.085 | 1.128 | 1.094 | 1.066 |

## Bounds and differential checks

[AnTT](VERIFICATION.md#increasing-the-match-distance) checks the phase and the source lower bound before each copy. Only the logical prefix is observable. At most 63 extra bytes can be written in the existing 64-byte slack. The library imports no foreign code. The public contracts and the migration proof against both 0.1.4 models are unchanged.

With initialized length ≥n+64 and representable n+128, a successful n-byte decode can reuse the window without growth. The timed runner checks pointer, length and capacity. Separate GDB runs on [the baseline](measurements/v016/raw/allocation/base.csv) and [the candidate](measurements/v016/raw/allocation/final.csv) exercise both policies on all 48 blocks, with two warmups and eight calls. No monitored allocator or growth entry was hit. These breakpoints cover exposed symbols. The timing harness reports allocation counts as N/A. A smaller vector can grow and a rejected block can modify the window.

[Functional evidence](measurements/v016/tests/) covers 10 native tests and 101,675 blocks per policy, including 100,000 seeded fuzz cases. An independent bytewise model supplied expected values for both modes. On 21,537 generated valid blocks the model also agreed byte for byte with liblz4. Corrupted inputs use the policy-specific model because decoders differ on malformed endings.
