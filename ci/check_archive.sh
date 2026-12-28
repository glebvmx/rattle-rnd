#!/usr/bin/env bash
# Consume the pinned source archive as an external module. No registry writes.
set -euo pipefail
if [[ $# != 2 || ! -f $1 || ! $2 =~ ^[0-9a-f]{64}$ ]]; then
    echo "Usage: bash $0 source.tar.gz SHA256" >&2
    exit 2
fi

rattle=$(realpath "$(dirname "$0")/../vendor/rattle")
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
tar -xzf source.tar.gz
test ! -e "$prefix/docs/kernel_lz4_decompress.c"
for path in benchmark/lz4.{c,h} benchmark/lz4_reference.{c,h} docs/lz4_Block_format.md \
            specs/V014{Lz4,Parser,Strict}.antt migration/specs/V014{Lz4,Parser,Strict}.antt vendor; do
    test ! -e "$prefix/$path"
done
bash "$prefix/ci/check_inputs.sh"

module=registry/modules/rattle_lz4_block
mkdir -p "$module/$version" probe
echo '{}' >registry/bazel_registry.json
printf '{"versions":["%s"],"yanked_versions":{}}\n' "$version" >"$module/metadata.json"
cp "$prefix/MODULE.bazel" "$module/$version/"
integrity=$(openssl dgst -sha256 -binary source.tar.gz | openssl base64 -A)
cat >"$module/$version/source.json" <<JSON
{"url":"file://$work/source.tar.gz","integrity":"sha256-$integrity","strip_prefix":"$prefix"}
JSON

cp "$prefix/.bazelversion" probe/
cp -R "$prefix/ci/src" "$prefix/ci/proofs" probe/
cd probe
cat >.bazelrc <<RC
common --registry=https://bcr.bazel.build
common --registry=file://$work/registry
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
bazelisk --batch --output_base="$work/bazel" test --test_output=all //:consumer_test
sed 's|  bazel-bin/|  bazel-bin/external/rattle_lz4_block+/|' \
    "../$prefix/delivery/proofs.sha256" | sha256sum --strict --check -
