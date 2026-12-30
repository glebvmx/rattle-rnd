# Development and historical CLI measurements

Commands run from the repository root. The timing sections preserve the earlier capacity study.

## Building

Bazel builds the library, its proofs and the two test drivers. It needs x86-64
Linux, a CPU with AVX2, the Rattle sources at `vendor/rattle` and a Rattle
compiler. `.bazelversion` pins Bazel 9.3.1, which bazelisk reads.

### Connect an existing Rattle checkout

Use the [Rattle fork](https://github.com/glebvmx/rattle) for the compiler,
Bazel rules, standard library and logic. The LZ4 release contains source
and proofs. Keep the toolchain outside this checkout.

For 0.1.7 use the [pinned fork revision](https://github.com/glebvmx/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56)
and its retained [control A executable](https://github.com/glebvmx/rattle/blob/4e41c1ff1ba3466d120965af52b424b628b86183/ci/stand/compiler.sha256).
Bazel expects the Rattle module in the `rattle` subdirectory of that checkout.
Connect an already prepared sibling tree from the decoder checkout.

```sh
mkdir -p vendor
ln -s ../../rattle/rattle vendor/rattle
bash ci/setup_rattle.sh
```

Setup verifies the source revision and compiler digest. The operator runs the
[stand checks](../ci/stand/README.md) on a clean, reviewed commit. GitHub
Actions waits for that commit's result before completing CI.

### Releasing a source module

In 0.1.7, [Git export rules](../.gitattributes) select the two Bazel files,
LICENSE, NOTICE, the library source and its AnTT specifications and proofs.
The registry compares that export with the uploaded archive. The full test
suite, measurements and articles remain available in the Git checkout.
The [release script](../ci/release.py) independently lists the required files
and verifies every exported blob against the reviewed revision.

After the version in `MODULE.bazel` and the changelog land on `main`, wait
for [CI](../.github/workflows/ci.yml) on that commit. In GitHub Actions, the
owner can run [Release](../.github/workflows/release.yml) on `main`. Enter
the module version without the leading `v`. This is a manual release decision.
A push or a pull request cannot trigger publication.

1. The package job checks the version and CI result. Before packaging a new
   version it reserves a draft with the commit and run URL. It checks every
   archived file against Git, records the digest on the draft and stores the
   archive as a single Actions artifact.
2. The operator tests that exact source artifact in a new Bazel project
   on the stand, including the decoder tests and all three proof hashes.
   The consumer job verifies the artifact digest and waits for the
   matching commit, digest and run ID. Publication checks both statuses again.
3. The publisher rechecks the original revision and CI,
   compares the tested digest, verifies the draft asset, publishes the release
   and compares the public download byte for byte. Only the package and publish
   jobs get `contents: write` via the short-lived repository token. The consumer
   has read access. The workflow never updates the community registry.

If the consumer or publisher fails, use **Re-run failed jobs** on that run.
A later commit on `main` is fine if it descends from the tested commit.
Keep the draft even if the run expires. Its existence blocks a second build.
Check the draft and the tag first. A matching asset can be reused. A differing
asset, missing original or changed commit requires investigation. Preserve
the original bytes and digest. The release notes include SHA-256, Bazel
integrity and the extraction prefix.

### Stand delivery for 0.1.7

The original [release run](https://github.com/glebvmx/rattle-rnd/actions/runs/52619233405)
stored artifact `18186730719` before the consumer timed out. The operator's
downloader requires a completed successful workflow. The manual
[source check](../.github/workflows/verify-source-017.yml) verifies the
original package job, ZIP, tarball and Git tree independently. Run it on
`main` once, after checking for an existing verified ZIP. It has read-only
repository permissions and leaves the original release and statuses alone.
If the run stops after storing the ZIP, retry the failed job in that same
run. It rechecks the original and reuses its own unexpired copy only when
the source, size and digest match. An existing copy from a different run
stops the job. Use that run's result if it succeeded.

Use the successful verification run and its artifact ID to download
`verified-source-0.1.7.zip`. Require 30,253 bytes and SHA-256
`afbb4b5d7df0d632e3f04d9d7b0dcd22bd9ce840e7c9f946ac87afb9e77b8759`.
Verify the sole member `rattle_lz4_block-0.1.7.tar.gz` against the
SHA-256 recorded on draft release `503063060`,
`2246b1e0b870167b863a892a487b50f0f0a716a86a28074810d7119d6f1a352f`.
For the [stand receipt](../ci/stand/README.md#external-consumer) keep the
original run ID `52619233405` and source revision
`6f380435b3feea960158384f89211cbb3f9a83fe`. Only the original Release
workflow publishes after the consumer passes. Resume its failed jobs as
described above.

### Historical releases

Version 0.1.5 predates this workflow. It has a pinned [source revision](https://github.com/glebvmx/rattle-rnd/tree/5fdfae7de9def70c0ff9131015d52b8feb4e4057),
a pre-existing draft and a source archive imported by Git object ID. The
[release script](../ci/release.py) checks its original SHA-256 and the
historical PR's CI result as well as the current main CI. It cannot recreate
the 0.1.5 package if the import is missing.

### While working

```sh
bazel run //:lz4.dev                  # recheck the crate's proofs, with antt's cache kept
bazel run //decompress:decompress.dev  # the same for the program
bazel build //decompress:decompress    # the program, with its proofs
```

A `.dev` target checks the contracts and the theorem of one crate in a single
step, and keeps antt's cache between runs. It is a trial: only a build gives
the verdict on the program.

## The benchmark

The [build script](../benchmark/build.sh) needs curl, sha256sum and GCC.
It verifies both C reference inputs before compiling them and discards
the downloaded sources when it exits. The production library is pure Rattle.

```sh
benchmark/build.sh
ROUNDS=5 benchmark/run.sh ./README.md
```

Pass a readable regular file relative to your current directory or use an
absolute path. Use small, trusted inputs that fit comfortably in memory.
The C harness expects a single block of at most 0x7e000000 bytes.
`ROUNDS` controls only the number of timed liblz4 decodes.
If the Rattle CLI is available, the script supplies the original file size
as its capacity hint and compares the output with the input byte for byte.
Both output files are temporary. The script reports when it skips the CLI.
For paired timings of both implementations, see [the protocol](../benchmark/strict_perf/README.md).

## How fast it is

Measured on an x86-64 machine outside this repository, best of nine
decompressions of the same block, in MB/s of output, with the output going to
`/dev/null` and the block made by upstream `liblz4`:

| corpus | `decompress` | `decompress` with the capacity | `liblz4` |
| - | -: | -: | -: |
| a tar of source code, 262 MB | 2170 | 2405 | 2400 |
| 50 MB of random bytes | 2490 | 2470 | 1420 |
| 50 MB of zeros | 7070 | 7990 | 10440 |
| 50 MB of a 1 KB pattern | 7160 | 7980 | 10570 |

Random bytes expand to their own size, and there `decompress` is the faster of
the two. Zeros and the pattern expand 250-fold; there `liblz4` writes into a
buffer that its caller sized, while `decompress` allocates and grows an output
of its own, and on those blocks the growing costs about as much as the
copying. With the capacity of the output given to `decompress`, as the
benchmark gives it to `liblz4`, the tar is as fast as `liblz4` and the other
two gain 12%. The sections below say how the time splits, why the mapping of
the window matters, and what the capacity changes.

## Where the time goes

The four blocks of the table above, timed as whole processes: read the block
file, decode, write the output to `/dev/null`. The columns are the wall time,
the user and system time it splits into, and the minor page faults of the
process, best of several runs. `liblz4` is the C harness of the benchmark,
which is given the size of the output.

| corpus | `decompress` wall / user / sys, ms | faults | `liblz4` wall / user / sys, ms | faults |
| - | -: | -: | -: | -: |
| a tar of source code | 120 / 76 / 44 | 999 | 108 / 36-56 / 52-72 | 645-1157 |
| 50 MB of random bytes | 19 / 4 / 15 | 460 | 35 / 9 / 26 | 1021 |
| 50 MB of zeros | 7 / 3 / 3 | 613 | | |
| 50 MB of a 1 KB pattern | 7 / 0 / 7 | 615 | | |

On the first two blocks about half of the wall time or more is system time:
reading the block, and the faults and zeroing of the pages of the output. On
random bytes the decoder itself is one copy of 50 MB, so a faster copy loop
would not show there. Zeros and the pattern are two sequences with a match of
25 MB each, so those times are the speed of writing memory.

## Huge pages

For the two APIs that return a vector, `sequences` allocates the window
with `Vec::with_capacity`. When the output grows, `make_room` calls `resize`.
The heap maps the window without the extra bytes it gives a zeroed block.
On this machine transparent huge pages are enabled (`always`), so the
window gets 2 MB pages, as the buffers of `liblz4` and the input of
`decompress` do.

With `Vec::zeroed` the window got 4 KB pages instead. The heap of Rattle maps a
large zeroed block a whole number of 512 KB units plus 4096 bytes, on purpose:
a zeroed block may be touched here and there, and a huge page would be asked
for whole. `map_pages`, the intrinsic that maps it, tells the kernel to
decline huge pages when the size is not a multiple of a quarter of one, and
4096 bytes past the units is exactly that. On the tar that cost 64602 faults
of about a microsecond each: the system time was 107 ms of the 175, and the
decoder ran at 1500 MB/s.

With `Vec::with_capacity` the tar makes 999 faults, its system time falls to
44 ms and the decoder goes from 1500 to 2160 MB/s; random bytes go from 1700
to 2490. The window is now cleared by `resize` as it grows rather than by the
kernel on first touch, which is the user time going from 67 to 76 ms, against
the 63 ms of system time that the faults gave back.

## The capacity of the output

`decode` guesses how large the output is, at `length * 4 + 64` bytes, and the
window grows when that is short. Zeros and the pattern expand 250-fold, so
there the guess is short by a factor of sixty and `make_room` calls `resize`
twice: it clears about 49 MB and copies about 26 MB. `decode_with_capacity`
takes the size of the output instead, and `make_room` then grows the window
only as far as its capacity reaches, so the window is not moved while the
output fits. `decompress` passes its third argument, when it has one, as that
capacity:

```sh
decompress block.lz4 out [capacity]
```

With the size of the benchmark file as that argument, the tar goes from 2170
to 2405 MB/s, zeros from 7070 to 7990 and the pattern from 7160 to 7980; random
bytes are unchanged. The window is still cleared as it grows, since that is how
a `Vec` gets its length, and that clearing is most of what is left of the gap
to `liblz4` on the blocks that expand 250-fold.

## What could come next

1. The time split in the benchmark, as in the table above, so that a change
   in the loop can be told from the noise of the kernel.
2. The loop itself on the tar: 17.5 million sequences, 94% of them a short
   match that is one 32-byte copy, 76 ms of user time against 36 to 56 for
   `liblz4`. A token and an offset read as one chunk, and fewer bounds
   checks, are the candidates. They need new lemmas.
3. A limit on the output. A block of 196 KB decodes zeros into 50 MB, and the
   format allows about 255 times the input. `decode` gives `None` for what is
   wrong, but has no ceiling on what is right.

Tried and left out, each within noise or worse: `fill_bytes` for a run of one
byte, a 64-byte copy for a far match, explicit bounds checks before the
copies, `offset_of` in one step, growing the window with a fresh `Vec::zeroed`
and a copy, `#[inline(never)]` on `put`, and one `checked_add` in `make_room`.
