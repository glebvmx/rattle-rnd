#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash ci/setup_rattle.sh
bash ci/check_inputs.sh

# The 0.1.6 source archive keeps its original manifest. Control A has
# a separate, mandatory pin set for this exact version of the inputs.
go run ci/stand/pins/main.go ci/stand/proofs.sha256
sha256sum --strict --check <<'PINS'
d0e1d125e9986aa4b347866af946c80fca4c210a6189af3d2630344c9b3a6c23  ci/stand/proofs.sha256
e17e0c1c8e36b0ec41b573c96fa901df99682327aaf399430cb1c94941959821  delivery/inputs.sha256
8673afc3d041107b8fe8c7b873055ec860a3e1d58257591f9fcf01ad9e0b8f02  delivery/proofs.sha256
PINS

bazel=(bazelisk)
opts=(--lockfile_mode=error --nobuild_tests_only --test_output=errors)
if [[ -n ${BAZEL_CACHE:-} ]]; then
    echo "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c  /usr/bin/bazel" | sha256sum --strict -c
    bazel=(/usr/bin/bazel --batch --ignore_all_rc_files --host_jvm_args=-XX:ActiveProcessorCount=5 --output_user_root="${BAZEL_ROOT:?}")
    opts+=(--repository_cache="$BAZEL_CACHE" --repository_disable_download --jobs=5 --color=no --curses=no --show_progress_rate_limit=60)
fi
# The stand may only reuse the accepted results for this frozen version.
if [[ -n ${EXPECTED_SHA:-} || ${REQUIRE_RETAINED:-0} == 1 ]]; then
    opts+=(--check_up_to_date --check_tests_up_to_date)
fi
"${bazel[@]}" test "${opts[@]}" //ci:proofs //migration:proofs //decompress:decompress //reuse:reuse //ci:decode_test
cmp vendor/rattle/build/rattle bazel-bin/external/rattle+/rattle
sha256sum --strict --check ci/stand/proofs.sha256
for exe in ci/decode_test_harness decompress/decompress reuse/reuse; do
    cmp "bazel-bin/$exe" "bazel-bin/$exe.verdict"
    # Upstream emits the list only for a target with declared axioms.
    test ! -s "bazel-bin/$exe.verdict.axioms"
done
export DECOMPRESS="$PWD/bazel-bin/decompress/decompress" REUSE="$PWD/bazel-bin/reuse/reuse"

# Keep the C reference programs next to the Python checks, outside the checkout.
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
cp benchmark/{build.sh,*.py,lz4_ref_main.c,lz4_safe_check.c} "$scratch/"
if [[ -n ${LZ4_REFERENCE_DIR:-} ]]; then
    cp "$LZ4_REFERENCE_DIR"/lz4.{c,h} "$scratch/"
    (
        cd "$scratch"
        sed -n '/^[a-f0-9]\{64\}  lz4\.[ch]$/p' build.sh > sources.sha256
        test "$(wc -l < sources.sha256)" = 2
        sha256sum --strict --check sources.sha256
        gcc -O3 -march=native -c lz4.c -o lz4.o
        gcc -O3 -march=native -I. -o lz4_ref lz4_ref_main.c lz4.o
        gcc -O3 -march=native -I. -o lz4_safe_check lz4_safe_check.c lz4.o
    )
else
    bash "$scratch/build.sh"
fi
python3 -B "$scratch/check_model.py"
python3 -B "$scratch/check_binary.py"
python3 -B "$scratch/check_reuse.py"
(
    cd benchmark/verify016
    go test -count=1 -v -reuse "$REUSE" -safe "$scratch/lz4_safe_check"
)
