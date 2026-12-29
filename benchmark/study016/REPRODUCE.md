# Reproduce the Rattle LZ4 experiments

To audit saved measurements with Go alone, use the [offline analyzer](README.md) and the [holdout replay](cmd/holdout/README.md). The commands below collect **new observations** on a Linux x86-64 host with AVX2 and BMI2. They use the [Blood harness at a67d63c](https://github.com/glebvmx/blood-lz4/tree/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7), its [paired protocol](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/perf-method.md) and its [Rust control](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/rust-method.md).

Use one Bash session. The reference host ran Linux `6.12.122+deb13-amd64` on a Ryzen 9 5900X with the `powersave` governor. Timed child processes used CPU 21 (SMT sibling 9). Separate profiling used CPU 19 (sibling 7). Record the CPU model, topology, governor, kernel, load and tool versions for each new experiment. Avoid concurrent measurements. Absolute rates can change even with identical inputs.

## 1. Restore the controls and verify the corpus

Use absolute paths for the directory variables and a full commit ID for the revision.

| Variable | Required contents |
|---|---|
| `BLOOD`, `RND` | Clean Git checkouts of the pinned Blood revision and this project |
| `WORK` | New experiment directory outside both checkouts |
| `SAVED` | Retained `base/` executables, `tools/` helpers and `silesia.tgz` |
| `SDK` | Pinned Bazel 9.3.1 executable named `bazel`, Rattle source archive named `toolchain.tar.gz` and the retained compiler executable named `rattle` |
| `CONTROL`, `HOLDOUT_BASE` | Independent raw files and packs, and the original v0.1.5 holdout `bazel-bin` directory |
| `CANDIDATE` | Git commit of the selected experimental decoder |

The Git sources and SHA-256 manifests identify the historical programs. The manifests do not contain the executables or the independent corpus. Restore original bytes to their recorded digests. Stop the corresponding comparison if a pin is missing or mismatched. A new build of an old version would invalidate the comparison.

```bash
set -euo pipefail
export LC_ALL=C
cpu=21
pmu_cpu=19
blood_rev=a67d63c8ddcc3800ba5642ac06f1a2a0830063f7
base_rev=5fdfae7de9def70c0ff9131015d52b8feb4e4057
test "$(git -C "$BLOOD" rev-parse HEAD)" = "$blood_rev"
test -z "$(git -C "$BLOOD" status --porcelain --untracked-files=no)"
test "$(git -C "$RND" rev-parse "$CANDIDATE^{commit}")" = "$CANDIDATE"
test "$(go env GOVERSION)" = go1.25.5
mkdir "$WORK"
cd "$WORK"
mkdir -p bench/base bench/tools bench/final run results/asm
date -u >run/start.txt
uname -srm >>run/start.txt
lscpu >run/cpu.txt
cat /proc/loadavg >>run/start.txt
cp -p "$SAVED"/base/{bench,blood,cdec,check,godec,offsets,rattle,rustdec} bench/base/
cp -p "$SAVED"/tools/{counters,flame,hot,pair,pmu,shape} bench/tools/
cp -p "$SAVED/silesia.tgz" bench/
sed 's|  \.work/v012/bin/|  bench/base/|' \
  "$BLOOD/results/v0.1.2/runners.sha256" >run/base.sha256
sha256sum --check --strict run/base.sha256
cat >run/tools.sha256 <<'PINS'
d377426d4cae38110e410a2476919150ff319a400caa7317f99ebdcb103d26ba  bench/tools/counters
7ceafd5ab6a7127e78af7b957aa26224940d7ca94feced1e18b86767a4234091  bench/tools/flame
9dd6bc83f4cab4694b498177f7e9c109f2c7c903ff197d9e5873e5df7c121db2  bench/tools/hot
bd1db1bde69d842d9af2b0bdcd77660b992133cff339922b900a1aa65d247b5f  bench/tools/pair
06269b70639611e7c05a9c1ade2a014ab4476cf17e583678538a9a25b14c67a5  bench/tools/pmu
51003a40f79558c8d11341889744128af1f7335038d13a17f767f13fd61648d3  bench/tools/shape
c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae  bench/silesia.tgz
PINS
sha256sum --check --strict run/tools.sha256
bench/tools/shape -silesia bench/silesia.tgz \
  -run "$BLOOD/results/v0.1.2/matrix" -out run/shape -blocks bench/blocks
awk -F, 'NR>1 { print $5 "  bench/blocks/" $1 "-" $2 ".lz4" }' \
  run/shape/shape.csv >run/blocks.sha256
test "$(wc -l <run/blocks.sha256)" -eq 48
sha256sum --check --strict run/blocks.sha256
```

`shape` checks both compressed and decoded SHA-256 values. The same set of 48 blocks covers eight workloads at six sizes. For the 1 MiB repetitive case it should show 4,194 compressed bytes, one 1,048,500-byte match and distance 56. The shape report models Blood's original probe. It does not count Rattle branches.

## 2. Build one new experimental runner

Choose one path. For a **retained experiment**, restore the recorded programs and the matching trusted `final.sha256` from the experiment store. This example uses the relative paths written by the build below. Continue at step 3 once verification succeeds.

```bash
cp -p bench/base/{blood,cdec,godec,rustdec} bench/final/
cp -p "$SAVED/final/rattle" bench/final/
mkdir -p proof/bazel-bin
cp -Rp "$SAVED"/holdout/{perf,perf_strict} proof/bazel-bin/
cp "$SAVED/final.sha256" run/
sha256sum --check --strict run/final.sha256
```

For a **new experiment** with changed decoder inputs, reserve a distinct identifier and save the input digests before building. These are benchmark programs in an isolated tree. This step does not package or publish a library release.

The [pinned SDK inputs](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/cmd/rattlesetup/main.go) use Rattle source commit `3237c1496bb7566637d2bacf51c67d8c984d4e56`. The historical experiment requires the original compiler executable. Verify its digest before use.

```bash
(cd "$SDK" && sha256sum --check --strict <<'PINS'
7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c  bazel
4e5d430bc3da0ac290af65d97899923e08cb2941e95258d198666c8b752446f0  toolchain.tar.gz
f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  rattle
PINS
)
mkdir proof run/toolchain
git -C "$RND" archive "$CANDIDATE" | tar -xf - -C proof
tar -xzf "$SDK/toolchain.tar.gz" --strip-components=1 -C run/toolchain
install -Dm755 "$SDK/rattle" run/toolchain/rattle/build/rattle
echo 'f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  run/toolchain/rattle/build/rattle' |
  sha256sum --check --strict
mkdir -p proof/vendor
ln -s "$WORK/run/toolchain/rattle" proof/vendor/rattle
cp -R "$BLOOD/bench/rattle" proof/blood_lz4_runner
(
  cd proof
  sha256sum --check --strict <<'PINS'
d37275bc60af16ceaa746fc9f94ff5664b714c58e30933bebed34c68d09113e2  blood_lz4_runner/BUILD.bazel
5e7f70c5051455135271760664e05ee401e654c81989c008d4b14f29e7cb0b70  blood_lz4_runner/src/main.rt
7055ea9434a41e8502e25cb79913d9d771ef9f0730d3875f986b4dfb3029a72f  blood_lz4_runner/proofs/Lib.antt
PINS
  bash benchmark/strict_perf/prepare.sh candidate
  find src specs proofs blood_lz4_runner perf perf_strict -type f -print0 |
    sort -z | xargs -0 sha256sum >../run/inputs.sha256
  sha256sum BUILD.bazel MODULE.bazel MODULE.bazel.lock .bazelrc .bazelversion >>../run/inputs.sha256
  printf '%s\n' "$CANDIDATE" >../run/revision
  "$SDK/bazel" --nosystem_rc --nohome_rc build --lockfile_mode=error \
    //:lz4 //blood_lz4_runner:runner //perf:perf //perf_strict:perf_strict
  sha256sum --check --strict ../run/inputs.sha256
)
cp -p proof/bazel-bin/blood_lz4_runner/runner bench/final/rattle
cp -p bench/base/{blood,cdec,godec,rustdec} bench/final/
sha256sum bench/final/* proof/bazel-bin/{perf/perf,perf_strict/perf_strict} >run/final.sha256
sha256sum --check --strict run/final.sha256
```

The Blood-compatible Rattle runner uses whole-program O3 with fallback disabled. It starts with a reusable initialized vector of decoded size plus 64 bytes and checks that pointer, length and capacity remain stable. Buffer setup and full-output comparison occur outside timing. The timed loop checks the returned length and adds the length plus one rotating output byte to a checksum. Rattle heap counts are unavailable from this driver.

## 3. Time the baseline, pilots and final candidate

The same `bench/base/bench` executable schedules both matrices. The baseline has 2,880 process averages for Rattle Normal and Strict. The final matrix has 10,080 for seven configurations, including Blood Normal and Strict, Go with assembly, liblz4 and Rust lz4_flex. Set the target duration explicitly. The paired tool otherwise defaults to 6 ms.

```bash
kinds=zeroes,repetitive,random,json,logs,silesia,literal-heavy,match-heavy
sizes=64,1024,4096,65536,1048576,16777216
pair_tool=bench/tools/pair
study_pair() {
  local name=$1 left=$2 right=$3 mode=$4 workloads=$5 lengths=$6
  "$pair_tool" -a "$left" -b "$right" -mode "$mode" -blocks bench/blocks \
    -cpu "$cpu" -samples 30 -batch 8ms -warm=true -kinds "$workloads" \
    -sizes "$lengths" -out "results/$name"
}
study_pair pilot-aa bench/base/rattle bench/base/rattle normal repetitive,silesia,logs,json 1048576
bench/base/bench -cpu "$cpu" -samples 30 -batch 12ms -only rattle \
  -bin-dir bench/base -silesia bench/silesia.tgz -revision "$base_rev" -out results/matrix-base
```

To repeat a pilot using retained experimental programs, use its recorded A/B order and executable hashes. This example shows candidate A against the baseline. Run it only if those bytes are available. Keep pilot observations separate from confirmatory comparisons.

```bash
for mode in normal strict; do
  study_pair "pilot-A-$mode" bench/base/rattle bench/A/rattle "$mode" \
    repetitive,silesia,logs,json,zeroes,match-heavy 1048576
  study_pair "pilot-A-small-$mode" bench/base/rattle bench/A/rattle "$mode" \
    zeroes,match-heavy,repetitive 64,1024,4096
done
```

For the selected candidate, each comparison has 30 adjacent pairs per cell, with 15 AB and 15 BA starts in seeded shuffled order. Each observation starts in a new process and warms up for `max(3, iterations/4)` decodes. The paired statistic is the median of within-pair A/B latencies. A ratio above one favors the candidate.

For 16 MiB the original 8 ms calibration produced a spurious 1.86× median between **identical** programs with 4 and 27 timed iterations. Keep the original data and use the [equal-work patch](equal-large.patch) on a private copy of the measurement tool. The corrected series fixes the largest size at four warmups and 16 timed decodes on each side. All smaller sizes retain the original 8 ms calibration, including 1 MiB. The patch changes no decoder, input, timer, checksum or pair schedule. For a retained tool verify its digest. The source commands below document the original build in an empty directory.

```bash
for mode in normal strict; do
  study_pair "pilot-aa-16m-$mode" bench/base/rattle bench/base/rattle "$mode" "$kinds" 16777216
done
mkdir equal
git -C "$BLOOD" archive a67d63c8ddcc3800ba5642ac06f1a2a0830063f7 -- \
  cmd/pair internal/corpus go.mod go.sum | tar -xf - -C equal
(
  cd equal
  git apply --unidiff-zero "$RND/benchmark/study016/equal-large.patch"
  go test -mod=readonly ./cmd/pair
  go build -mod=readonly -trimpath -o ../bench/tools/equal ./cmd/pair
)
echo '22e19ae4759c4ee12897d6ee06e3dd25f2503e32931fc298d5a15921f073f506  bench/tools/equal' |
  sha256sum --check --strict
pair_tool=bench/tools/equal
for mode in normal strict; do
  study_pair "pilot-equal-aa-$mode" bench/base/rattle bench/base/rattle "$mode" "$kinds" 16777216
done
```

```bash
sha256sum --check --strict run/base.sha256 run/tools.sha256 run/blocks.sha256 run/final.sha256
bench/base/bench -cpu "$cpu" -samples 30 -batch 12ms \
  -only blood,rattle,godec,cdec,rustdec -bin-dir bench/final \
  -silesia bench/silesia.tgz -revision "$CANDIDATE" -out results/matrix-final
for mode in normal strict; do
  study_pair "pair-$mode" bench/base/rattle bench/final/rattle "$mode" "$kinds" "$sizes"
done
for control in blood godec cdec rustdec; do
  study_pair "vs-$control" "bench/final/$control" bench/final/rattle normal "$kinds" "$sizes"
done
study_pair vs-blood-strict bench/final/blood bench/final/rattle strict "$kinds" "$sizes"
```

## 4. Isolate the copy distance and inspect machine code

Each synthetic block has 128 bytes of literal history, one match, and five final literals. The sweep captures 19,200 observations per runner. Its decoded-byte denominator includes the history and final literals. The two sweeps are separate series.

```bash
for phase in base final; do
  bench/base/offsets -cpu "$cpu" -samples 30 -batch 1ms -bin-dir "bench/$phase" \
    -decoders rattle/normal -offsets 1-128 -lengths 16,64,256,4096,65536 \
    -out "results/offsets-$phase"
  for fn in decode_into decode_strict_into expand; do
    objdump -d -M intel -j .text --disassemble="lz4::$fn" \
      "bench/$phase/rattle" | sed 's/ *$//' >"results/asm/$phase-$fn.txt"
  done
done
```

Match the sampled symbol plus offset to the listing for **that exact executable**. At offset 56, a 32-byte load covering `[P−56, P−24)` spans the earlier store boundary at `P−32`. Compare offsets 48, 56 and 64 at several lengths and inspect 1 and 2–31 separately. Skid can move a cycle sample to a nearby instruction.

Use GDB in a separate, untimed run. The recorded GDB executable has SHA-256 `b4ba8c0e9c47096e7dd407006a310549e274392d37ec6fe04f7dbc7606f0ac90`. The Go wrapper checks that the named allocator and vector operations resolve, both calls to the runner finish, no monitored entry is hit and the program exits normally. An inlined operation without a retained symbol could escape these breakpoints.

```bash
mkdir -p results/allocation
for phase in base final; do
  (cd "$RND/benchmark/study016" && go run ./cmd/checkwindow \
    -runner "$WORK/bench/$phase/rattle" -blocks "$WORK/bench/blocks" -gdb gdb) \
    >"results/allocation/$phase.csv"
done
```

## 5. Collect and interpret PMU evidence

Use the [Blood profiling procedure](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/perf-counters.md) with Linux perf 6.12.122-1 and GNU binutils 2.44. The Debian perf package SHA-256 is `71018214ae5933ee301e65583f2b5420ce530fb15830eef42a4a206474d04419`. Put the matching `perf` on PATH. Where the site requires an authorized launcher, set `PERF_LAUNCHER` to that executable. The benchmark child runs as the unprivileged caller. Keep original recordings private because they contain host and command metadata.

```bash
launcher=${PERF_LAUNCHER:-perf}
for phase in base final; do
  data="run/raw-$phase"
  report="results/pmu-$phase"
  mkdir "$report"
  bench/tools/pmu -cpu "$pmu_cpu" -samples 3 -bin "bench/$phase" -blocks bench/blocks \
    -perf "$launcher" -decoders rattle -record=true -out "$data"
  cp "$data/counts.csv" "$report/counts.csv"
  bench/tools/counters "$report/counts.csv" >"$report/summary.md"
  bench/tools/hot -dir "$data" -out "$report/stacks" -flame bench/tools/flame
  sha256sum "bench/$phase/rattle" bench/blocks/{json,logs,repetitive,silesia}-1048576.lz4 \
    "$data"/*.data >"results/asm/$phase.sha256"
  sha256sum --check --strict "results/asm/$phase.sha256"
  perf report --header-only -i "$data/rattle-repetitive.data"
done
```

The Go collector calibrates from 128 timed iterations, targets about 300 ms per process and uses 32 warmups. It repeats both event groups three times per workload. For the original repetitive baseline the collector used 1,926 timed iterations for `stat` and 5,778 for `record`. The following shows the equivalent single-trial calls for auditing the setup. They are already covered by the collector. Keep separate diagnostic runs out of the three repeats.

```bash
target=(taskset -c 19 bench/base/rattle bench normal bench/blocks/repetitive-1048576.lz4 1048576 32)
"$launcher" stat --no-big-num -x ';' -e cycles:u,instructions:u,branches:u,branch-misses:u \
  -- "${target[@]}" 1926
"$launcher" stat --no-big-num -x ';' \
  -e cache-references:u,cache-misses:u,stalled-cycles-frontend:u,stalled-cycles-backend:u,ls_bad_status2.stli_other:u \
  -- "${target[@]}" 1926
"$launcher" record --no-buildid --no-buildid-cache -F 997 -e cycles:u --call-graph fp \
  -o run/diagnostic.data -- "${target[@]}" 5778
perf annotate --stdio -i run/diagnostic.data -s 'lz4::decode_into'
```

The counts include user-space startup, preparation and warmup. Normalize by `1048576 × (32 + timed iterations)`. Preserve unsupported events as `N/A`. The Zen 3 event `ls_bad_status2.stli_other` is a proxy for store/load interaction. Use it alongside cycles per byte, IPC, cache and branch counts, code generation and the sweep. It cannot attribute a precise stall duration to a particular load.

## 6. Repeat borderline modes and verify the independent corpus

The [decision rule](README.md#statistics-and-outputs) tests the 0.95 cell threshold and 0.98 geometric mean threshold separately for Normal and Strict. A first interval containing its threshold triggers one entire second series for the affected mode. Reverse both workload and size order, keep A and B fixed, and pool the two series.

```bash
study_analysis() {
  (cd "$RND/benchmark/study016" && go run . -in "$WORK/results" "$@")
}
study_analysis -out "$WORK/run/initial"
for mode in normal strict; do
  if grep -q "^pair-$mode,.*,repeat$" run/initial/gates.csv; then
    study_pair "repeat-$mode" bench/base/rattle bench/final/rattle "$mode" \
      match-heavy,literal-heavy,silesia,logs,json,random,repetitive,zeroes \
      16777216,1048576,65536,4096,1024,64
  fi
done
sha256sum --check --strict run/base.sha256 run/tools.sha256 run/blocks.sha256 run/final.sha256
(cd "$RND/benchmark/study016" && go test ./... && go vet ./...)
study_analysis -out "$WORK/report" -require-pass
(
  cd "$RND/benchmark/study016"
  go run ./cmd/holdout -cpu "$cpu" -manifest ../../docs/measurements/control.jsonl \
    -control "$CONTROL" -base "$HOLDOUT_BASE" -candidate "$WORK/proof/bazel-bin" \
    -out "$WORK/results/holdout" -require-pass
  go run ./cmd/holdout -in "$WORK/results/holdout" -out "$WORK/run/holdout-replay" -require-pass
)
diff -ru results/holdout run/holdout-replay
```

The [holdout command](cmd/holdout/README.md) checks all four public APIs on 18 independent cells. It automatically repeats an affected API with seed 5901 after the initial seed 5900. Preserve the original input CSVs, matrix JSON, generated JSON companions, summaries, SHA-256 manifests and SVGs. The internal timer covers decoding, length checks and the checksum. The paired regression checks and the four absolute throughput goals answer different questions. Report both outcomes.
