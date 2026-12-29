# LZ4 0.1.6 measurement archive

[English report](../../performance.md) · [Отчёт на русском](../../performance.ru.md) · [Collection commands](../../../benchmark/study016/REPRODUCE.md) · [Statistics](../../../benchmark/study016/)

The [source patches](variants/) start at the pinned 0.1.5 revision. Variant N is the measured release candidate. Its executable SHA-256 is `ea1e01a58c0b198ccf774db14f032d868d57fd394c4de1ea62b147b7ab680c0b`. [Functional tests](tests/) ran separately from all timed measurements.

| Directory | Contents |
|---|---|
| [raw](raw/) | Blood-format observations, paired CSVs, matrices in CSV and JSON, code listings, counter events, stack summaries and untimed allocation probes |
| [report](report/summary.md) | Normalized results, SVGs and lossless JSON exports of the paired, offset and PMU CSVs in corresponding subdirectories |
| [holdout](holdout/gates.csv) | The independent 18-cell comparison of four APIs, including all repeat samples |
| [diagnostics/K](diagnostics/K/report/gates.csv) | First full comparison for the 64-byte dispatch threshold with adaptive 16 MiB calibration |
| [diagnostics/N](diagnostics/N/gates.csv) | Initial result with the 128-byte threshold under the same adaptive protocol. The source CSVs are `raw/pilot-N-{full,repeat}-{normal,strict}` |

The original A/A and corrected A/A controls use the same pinned executable on both sides. The analysis rejects changed binary identities, missing control comparisons, incorrect case or pair order in final comparisons, mismatched timings, checksums or different fixture digests. Raw hardware recordings can contain host metadata. We retain the recordings privately, publish their SHA-256 digests and supply the derived [baseline](raw/pmu-base/stacks/) and [candidate](raw/pmu-final/stacks/) tables and flame graphs. An unavailable RSS or Rattle allocation count is N/A.

Run from the repository root with Bash and Go 1.22 or newer on Linux amd64. CI verifies the data manifest and replays both decision tables. Use the same commands outside CI without an installed decoder or a CPU performance monitor.

```bash
set -euo pipefail
data="$PWD/docs/measurements/v016"
(cd "$data" && sha256sum --check --quiet --strict SHA256SUMS)
scratch=$(mktemp -d)
cd benchmark/study016
go run . -in "$data/raw" -out "$scratch/report" -require-pass
diff -ru "$data/report" "$scratch/report"
go run ./cmd/holdout -in "$data/holdout" -out "$scratch/holdout" -require-pass
diff -ru "$data/holdout" "$scratch/holdout"
```

To reproduce the two initial protocol failures, continue in the same shell. These replays intentionally allow the historical adaptive calibration at 16 MiB. The full comparison uses a fixed 16 timed calls for this size.

```bash
for id in K N; do
  d="$scratch/input-$id"
  mkdir "$d"
  cp -R "$data/raw/matrix-base" "$d/"
  if [[ $id == K ]]; then
    saved="$data/diagnostics/K/report"
    cp -R "$data/diagnostics/K"/{matrix-final,pair-*,repeat-*} "$d/"
  else
    saved="$data/diagnostics/N"
    cp -R "$data/raw/matrix-final" "$d/"
    for mode in normal strict; do
      cp -R "$data/raw/pilot-N-full-$mode" "$d/pair-$mode"
      cp -R "$data/raw/pilot-N-repeat-$mode" "$d/repeat-$mode"
    done
  fi
  go run . -partial -in "$d" -out "$scratch/report-$id"
  for file in gates.csv pairs.csv; do
    cmp "$saved/$file" "$scratch/report-$id/$file"
  done
done
```
