# PMU counter summary

Whole-process user-space counts include startup, fixture I/O in user space, warmup and the timed loop. Per-byte denominators are `1048576 × (warmup + iterations)`. Values are medians of per-process ratios within each event set. `N/A` indicates that a required counter was unavailable or a ratio denominator was zero in at least one repeat.

Counter values use the scaling already applied by `perf stat`. `Min running %` is the lowest reported running percentage across supported counters and repeats. `Runtime ms` is the median of each repeat's shortest reported supported counter runtime, using repeats with an available runtime.

## Core and branches

| Workload | Decoder | CPU | Repeats | Cycles/B | Instructions/B | IPC | Branches/B | Branch misses/B | Branch misses % | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | rattle | 19 | 3 | 0.45531 | 1.3925 | 3.0583 | 0.25871 | 0.0001001 | 0.038691 | 100 | 290.77 |
| logs | rattle | 19 | 3 | 1.0512 | 2.7794 | 2.6439 | 0.58344 | 0.002291 | 0.39267 | 100 | 383.17 |
| repetitive | rattle | 19 | 3 | 0.67127 | 0.14553 | 0.21679 | 0.027583 | 1.1368e-05 | 0.041214 | 100 | 312.16 |
| silesia | rattle | 19 | 3 | 1.1554 | 2.4041 | 2.0808 | 0.49027 | 0.014206 | 2.8976 | 100 | 306.08 |

## Cache and stalls

| Workload | Decoder | CPU | Repeats | Cache references/B | Cache misses/B | Cache misses % | Frontend stalled cycles/B | Backend stalled cycles/B | STLI other/B | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | rattle | 19 | 3 | 0.054375 | 0.00067316 | 1.2362 | 0.0098709 | N/A | 0.0060594 | 100 | 287.57 |
| logs | rattle | 19 | 3 | 0.062754 | 0.0006704 | 1.0647 | 0.04575 | N/A | 0.0040473 | 100 | 364.94 |
| repetitive | rattle | 19 | 3 | 0.031604 | 0.00052112 | 1.6548 | 0.0036676 | N/A | 0.10823 | 100 | 312.55 |
| silesia | rattle | 19 | 3 | 0.066164 | 0.00069334 | 1.066 | 0.098762 | N/A | 0.014262 | 100 | 306.76 |

STLI other is the raw event `ls_bad_status2.stli_other`.
