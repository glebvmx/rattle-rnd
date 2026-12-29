# PMU counter summary

Whole-process user-space counts include startup, fixture I/O in user space, warmup and the timed loop. Per-byte denominators are `1048576 × (warmup + iterations)`. Values are medians of per-process ratios within each event set. `N/A` indicates that a required counter was unavailable or a ratio denominator was zero in at least one repeat.

Counter values use the scaling already applied by `perf stat`. `Min running %` is the lowest reported running percentage across supported counters and repeats. `Runtime ms` is the median of each repeat's shortest reported supported counter runtime, using repeats with an available runtime.

## Core and branches

| Workload | Decoder | CPU | Repeats | Cycles/B | Instructions/B | IPC | Branches/B | Branch misses/B | Branch misses % | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | rattle | 19 | 3 | 0.35973 | 1.3924 | 3.8706 | 0.25868 | 0.00010053 | 0.038861 | 100 | 317.05 |
| logs | rattle | 19 | 3 | 0.6927 | 2.7794 | 4.0125 | 0.58347 | 0.0021433 | 0.36734 | 100 | 311.82 |
| repetitive | rattle | 19 | 3 | 0.08018 | 0.14539 | 1.8133 | 0.027509 | 3.5295e-06 | 0.01283 | 100 | 228.78 |
| silesia | rattle | 19 | 3 | 0.90846 | 2.4097 | 2.6525 | 0.49198 | 0.014317 | 2.91 | 100 | 322.23 |

## Cache and stalls

| Workload | Decoder | CPU | Repeats | Cache references/B | Cache misses/B | Cache misses % | Frontend stalled cycles/B | Backend stalled cycles/B | STLI other/B | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | rattle | 19 | 3 | 0.052887 | 0.0012132 | 2.2633 | 0.00233 | N/A | 0.0068874 | 100 | 305.87 |
| logs | rattle | 19 | 3 | 0.058117 | 0.0006785 | 1.154 | 0.014609 | N/A | 0.0051539 | 100 | 316.25 |
| repetitive | rattle | 19 | 3 | 0.031901 | 0.00091595 | 2.8712 | 0.001749 | N/A | 0.003632 | 100 | 243.85 |
| silesia | rattle | 19 | 3 | 0.061976 | 0.00099947 | 1.5944 | 0.060174 | N/A | 0.017631 | 100 | 324.03 |

STLI other is the raw event `ls_bad_status2.stli_other`.
