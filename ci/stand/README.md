# LZ4 verification with control A

GitHub Actions checks the source inventory, release logic, measurement tools
and status reader. It has read access to commit statuses. The operator runs
the compiler checks on an isolated Linux x86-64 stand. The stand has no
GitHub credentials, receives no workflow jobs and never publishes a binary.

## Commit checks

Use fresh, operator-controlled Git metadata and a clean checkout of the
independently reviewed head. After a merge use the actual merge commit.
Never run unreviewed pull request code on the stand. Provision
[the external toolchain](../../docs/DEVELOPMENT.md#building), GCC, Python 3,
Go and Bazel 9.3.1. Keep all logs outside the checkout.

Provision the two verifier programs once, from an independently approved
full commit ID in a trusted clone. Use a clean environment. Set VERIFIER_SHA
to that ID, and V to an empty directory outside both checkouts.

```sh
set -eu
git --no-replace-objects show "${VERIFIER_SHA:?}:ci/stand/gate.go" > "${V:?}/gate.go"
git --no-replace-objects show "$VERIFIER_SHA:ci/stand/tree/main.go" > "$V/tree.go"
(
    cd "$V"
    export GOENV=off GOWORK=off GOPROXY=off GOTOOLCHAIN=local GO111MODULE=off CGO_ENABLED=0
    go build -trimpath -o gate gate.go
    go build -trimpath -o check-tree tree.go
    sha256sum gate check-tree
)
```

Record the verifier revision and hashes separately. Mount that directory
read-only at /opt/stand-verifier in the isolated environment, verify those
hashes and exclude concurrent writers. Set EXPECTED_SHA to the full commit
ID under review from outside the checkout. Run from the candidate root.

```sh
export EXPECTED_SHA="${EXPECTED_SHA:?}"
/opt/stand-verifier/gate verify
```

The external verifier checks both revisions, compares both working trees
directly with Git objects and hashes the compiler before executing any
candidate code and again after [ci/check.sh](../check.sh).
It checks both delivery manifests, the toolchain
and its actual Bazel copy, all three proof digests, both migration theorems,
the native tests, the program verdicts, the Python suites and the Go
differential test against liblz4.

For offline work, set BAZEL_CACHE to a populated repository cache and
BAZEL_ROOT to a private output root. Put the pinned Bazel executable at
`/usr/bin/bazel`. Set LZ4_REFERENCE_DIR to a directory with the two upstream
C inputs pinned by [build.sh](../../benchmark/build.sh). Provide the original 0.1.4 source archive via
`LZ4_V014_ARCHIVE` or the repository cache. The script checks its digest
before injecting it into the migration test.

The stand requires retained Bazel results by default. For the first
verification of the reviewed 0.1.7 inputs only, reserve the run and use
`REQUIRE_RETAINED=0 /opt/stand-verifier/gate verify`. Preserve the same
checkout path and output root for the merge check. All subsequent source
checks must reuse the recorded results. To require reuse in a direct local
check set REQUIRE_RETAINED=1.
Missing or stale targets or test results stop the check.
Do not regenerate a missing release or compiler. For a future change to the
build inputs, review the new inputs and pins together.

## External consumer

Use the stored source artifact from the release run. Put it outside the
checkout. Verify the downloaded tarball against the package job's SHA-256
and use that job's run ID. For a newly reserved version, after the initial
source checks, the operator can authorize its first consumer test with
`REQUIRE_RETAINED=0 /opt/stand-verifier/gate verify "$ARCHIVE"` using
EXPECTED_SHA, SHA256 and GITHUB_RUN_ID from the approved run.
The consumer uses a temporary file registry, an isolated Bazel output base
and the reviewed control A proof manifest from the checkout. The verifier
compares the 16 files with the approved commit. The same checkout supplies
the ten native tests, Bazel version and lock file. Only the decoder module
comes from the pinned archive. Preserve the receipt, then
reuse the matching status on retry. Do not repeat the test for delivery.

For the [published 0.1.6 archive](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.6)
only the read-only audit is available. After verifying the checkout with
the external verifier above, set EVIDENCE to the directory with the original
consumer2.commands and consumer2.log. Run from the reviewed checkout.

```sh
export SHA256=5ca3b500e570c30591fcb7cc2a1ed37093e79dd6d2bd3d1212ca865d0c08dd8b
bash ci/check_archive.sh ../rattle_lz4_block-0.1.6.tar.gz "$SHA256" "${EVIDENCE:?}"
```

The audit checks the pinned archive, original inputs, command and log
digests and retained source proof files for control A. The original
external output base was temporary. The audit cannot issue a consumer
receipt or authorize a new release. Without evidence it fails closed.

## Recording a result

Require exit status zero and a single receipt on standard output. Review
the logs on standard error. The maintainer then records a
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

The main branch requires a pull request, resolution of review threads,
both Actions jobs, rattle/stand and Independent review. The maintainer
records the independent review for the exact head only after approval.
This status is a maintainer attestation, distinct from a GitHub user review.

The final job checks the source job's result even when it failed. It runs the
reader from a reviewed commit and reads only the proof manifest as data from
the candidate. When changing the reader, review the new implementation
independently before changing the workflow pin. The repository's main branch
must also require the external `rattle/stand` status independently of the
candidate workflow.
