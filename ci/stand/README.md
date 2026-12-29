# LZ4 verification with control A

GitHub Actions checks the source inventory, release logic, measurement tools
and status reader. It has read access to commit statuses. The operator runs
the compiler checks on an isolated Linux x86-64 stand. The stand has no
GitHub credentials, receives no workflow jobs and never publishes a binary.

## Commit checks

Use a clean checkout of the independently reviewed head. After a merge use
the actual merge commit. Never run unreviewed pull request code on the stand.
Provision [the external toolchain](../../docs/DEVELOPMENT.md#building),
GCC, Python 3, Go and Bazel 9.3.1. Keep all logs outside the checkout.

```sh
export EXPECTED_SHA=$(git rev-parse HEAD)
go run ci/stand/gate.go verify
```

Compare EXPECTED_SHA with the full SHA under review before starting.
The operator command checks the revision and clean tree before and after
[ci/check.sh](../check.sh). It checks both delivery manifests, the toolchain
and its actual Bazel copy, all three proof digests, both migration theorems,
the native tests, the program verdicts, the Python suites and the Go
differential test against liblz4.

For offline work, set BAZEL_CACHE to a populated repository cache and
BAZEL_ROOT to a private output root. Put the pinned Bazel executable at
`/usr/bin/bazel`. Set LZ4_REFERENCE_DIR to a directory with the two upstream
C inputs pinned by [build.sh](../../benchmark/build.sh). For retained results
set REQUIRE_RETAINED=1. Bazel then fails on stale targets or test results.
Do not regenerate a missing release or compiler. For a future change to the
build inputs, review the new inputs and pins together.

## External consumer

Use the stored source artifact from the release run. Put it outside the
checkout. Verify the downloaded tarball against the package job's SHA-256
and use that job's run ID, including on retry. For an offline check of the
published [0.1.6 archive](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.6)
run the following from the current checkout.

```sh
export SHA256=5ca3b500e570c30591fcb7cc2a1ed37093e79dd6d2bd3d1212ca865d0c08dd8b
export GITHUB_RUN_ID=52547786603
go run ci/stand/gate.go verify ../rattle_lz4_block-0.1.6.tar.gz
```

The external consumer uses a temporary file registry before the Central
Registry and the archive's module lock. The exact 0.1.6 tarball uses the
separate control A proof pins. Other versions require their own included
proof manifest. Never repackage a published version.

## Recording a result

After a successful run and review of the logs, the maintainer records a
GitHub commit status for **exactly** the SHA and context printed on the
final Verified line. The description must match the rest of that line.

| Check | Context | Description |
|---|---|---|
| Source | `rattle/stand` | `proofs=<SHA-256 of ci/stand/proofs.sha256>` |
| Consumer | `rattle/consumer` | `run=<run ID> sha256=<tarball SHA-256>` |

Use the maintainer account outside the stand. Record a failure on a failed
check. Do not reuse a pull request status on the merge commit. Actions reads
the latest status for that context on that revision. A missing or pending
result times out, and a failure, different author or different digest blocks
the job. A successful status is the maintainer's attestation of the logs.
This process relies on the operator and the maintainer's GitHub account.
No automated network connection to the stand is required.

The final job checks the source job's result even when it failed. It runs the
reader from a reviewed commit and reads only the proof manifest as data from
the candidate. When changing the reader, review the new implementation
independently before changing the workflow pin. The repository's main branch
must also require the external `rattle/stand` status independently of the
candidate workflow.
