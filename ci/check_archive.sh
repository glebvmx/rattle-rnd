#!/usr/bin/env bash
# Consume the pinned source archive as an external module. No registry writes.
set -euo pipefail
# A third argument is an explicit, read-only audit of historic evidence.
# gate verify only supplies two arguments and must never issue a new
# consumer receipt for an audit.
if [[ ( $# != 2 && $# != 3 ) || ! -f $1 || ! $2 =~ ^[0-9a-f]{64}$ ]]; then
    echo "Usage: bash $0 source.tar.gz SHA256 [evidence-dir]" >&2
    exit 2
fi

repo=$(realpath "$(dirname "$0")/..")
evidence=
if [[ $# == 3 ]]; then
    evidence=$(realpath -e -- "$3")
    test -d "$evidence"
fi
bash "$repo/ci/setup_rattle.sh"
rattle=$(realpath "$repo/vendor/rattle")
test -f "$rattle/MODULE.bazel"
work=$(mktemp -d)
cleanup() {
    # Bazel seals output directories, including the AnTT caches. Leave
    # symlink targets and the files themselves untouched.
    find "$work" -type d -exec chmod u+w {} +
    rm -rf -- "$work"
}
trap cleanup EXIT
cp -- "$1" "$work/source.tar.gz"
cd "$work"
printf '%s  source.tar.gz\n' "$2" | sha256sum --strict --check -
# Find the version in the archive, even when the caller renamed the file.
prefix=$(tar -tzf source.tar.gz | sed -n '1s|/$||p')
[[ $prefix =~ ^rattle_lz4_block-([0-9]+\.[0-9]+\.[0-9]+)$ ]]
version=${BASH_REMATCH[1]}
# Only consume the version under review. Authenticate the immutable release
# before extracting any files or invoking code from the archive.
grep -Fxq "    version = \"$version\"," "$repo/MODULE.bazel"
# The immutable 0.1.6 tarball predates the fork's compiler. Its original
# proof manifest stays in the archive. Require the separately reviewed A pins.
pins="$work/$prefix/delivery/proofs.sha256"
if [[ $version == 0.1.6 ]]; then
    test "$2" = 5ca3b500e570c30591fcb7cc2a1ed37093e79dd6d2bd3d1212ca865d0c08dd8b
    if [[ -z $evidence ]]; then
        echo "Published 0.1.6 requires a retained evidence audit. No new consumer run." >&2
        exit 1
    fi
    pins="$repo/ci/stand/proofs.sha256"
elif [[ -n $evidence || ${REQUIRE_RETAINED:-1} != 0 ]]; then
    echo "No retained consumer evidence for this version. Refusing to build." >&2
    exit 1
fi
tar -xzf source.tar.gz
test ! -e "$prefix/docs/kernel_lz4_decompress.c"
for path in benchmark/lz4.{c,h} benchmark/lz4_reference.{c,h} docs/lz4_Block_format.md \
            specs/V014{Lz4,Parser,Strict}.antt migration/specs/V014{Lz4,Parser,Strict}.antt vendor; do
    test ! -e "$prefix/$path"
done
bash "$prefix/ci/check_inputs.sh"
go run "$repo/ci/stand/pins/main.go" "$pins"
if [[ -n $evidence ]]; then
    (
        cd "$evidence"
        sha256sum --strict --check <<'HISTORY'
0dc06b9f4cdbe573ea513ba8c0ff46b304ba4df6f2a4b8e87af28c4ca8653c2a  consumer2.commands
e45303126af08ffb962b43182bec12cf55c53ebafda8f1557bc37543323d9faf  consumer2.log
HISTORY
    )
    cd "$repo"
    echo 'd0e1d125e9986aa4b347866af946c80fca4c210a6189af3d2630344c9b3a6c23  ci/stand/proofs.sha256' | sha256sum --strict -c
    sha256sum --strict -c "$pins"
    echo 'Historical consumer evidence validated. No fresh consumer run or release receipt.'
    exit 0
fi

module=registry/modules/rattle_lz4_block
mkdir -p "$module/$version" probe
echo '{}' >registry/bazel_registry.json
printf '{"versions":["%s"],"yanked_versions":{}}\n' "$version" >"$module/metadata.json"
cp "$prefix/MODULE.bazel" "$module/$version/"
integrity=$(openssl dgst -sha256 -binary source.tar.gz | openssl base64 -A)
cat >"$module/$version/source.json" <<JSON
{"url":"file://$work/source.tar.gz","integrity":"sha256-$integrity","strip_prefix":"$prefix"}
JSON

cp "$prefix/.bazelversion" "$prefix/MODULE.bazel.lock" probe/
cp -R "$prefix/ci/src" "$prefix/ci/proofs" probe/
cd probe
cat >.bazelrc <<RC
common --registry=file://$work/registry
common --registry=https://bcr.bazel.build
RC
cat >MODULE.bazel <<BZL
module(name = "lz4_consumer")
bazel_dep(name = "rattle_lz4_block", version = "$version")
bazel_dep(name = "rattle")
local_path_override(module_name = "rattle", path = "$rattle")
BZL
cat >BUILD.bazel <<'BZL'
load("@rattle//bazel:rules.bzl", "rattle_library", "rattle_test")
rattle_library(
    name = "consumer_cases",
    testonly = True,
    deps = ["@rattle_lz4_block//:lz4", "@rattle//library/std"],
)
rattle_test(
    name = "consumer_test",
    size = "small",
    testonly = True,
    crate = ":consumer_cases",
    o3 = True,
)
BZL
bazel=(bazelisk)
opts=(--lockfile_mode=error --distdir="$work")
if [[ -n ${BAZEL_CACHE:-} ]]; then
    echo "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c  /usr/bin/bazel" | sha256sum --strict -c
    bazel=(/usr/bin/bazel --host_jvm_args=-XX:ActiveProcessorCount=5)
    opts+=(--repository_cache="$BAZEL_CACHE" --repository_disable_download --jobs=5)
fi
"${bazel[@]}" --batch --output_base="$work/bazel" test "${opts[@]}" --test_output=all //:consumer_test
cmp "$rattle/build/rattle" bazel-bin/external/rattle+/rattle
sed 's|  bazel-bin/|  bazel-bin/external/rattle_lz4_block+/|' "$pins" | sha256sum --strict --check -
