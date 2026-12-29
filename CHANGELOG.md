# Changelog

## v0.1.7

- Ship the decoder, its AnTT specifications and proofs, Bazel declarations, LICENSE and NOTICE in a 16-file source archive. The six public functions and proof sources are unchanged from 0.1.6.
- Keep benchmarks, measurements, CLI programs, tests and documentation in the repository. Provide the 0.1.4 compatibility input only to the development checks.
- Verify the exported files against the tag and run the native tests from the reviewed checkout against the published module in an independent Bazel project.

## v0.1.6

- Increase the copy distance on long, overlapping matches from nearby history. Keep the single-byte fill, paired sequence parser, six API contracts, 64-byte slack and both ending policies.
- Prove that doubling the distance preserves the original period, source bounds and logical output in AnTT. Continue to check equivalence with both 0.1.4 models.
- Exercise the transition to bulk copying, dirty windows, truncated blocks and malformed offsets. Add Go differential tests and replay the performance measurements in CI.
- Publish the [English study](docs/performance.md) and [Russian study](docs/performance.ru.md) with paired results, PMU evidence, assembly and instructions to reproduce the experiments.

## v0.1.5

- Parse literal runs with a single bounds check. Both modes share the LZ4 sequence grammar and the proof of periodic match copying.
- Check both policies against the pinned 0.1.4 models in a development-only Bazel target. Keep the public API, permissive CLI and reuse contract.
- Test periods 1 through 65 around lane and length boundaries. Fetch the reference C implementation only for comparisons and link to the pinned block format.

## v0.1.4

- Add `decode_strict`, `decode_strict_with_capacity` and `decode_strict_into` for independent raw blocks. The existing API and command-line defaults retain permissive endings.
- Prove the two additional ending conditions against an independent trace, including completeness, erasure and refinement. See [Two Blocks, One Output](docs/STRICT_LZ4.md).
- Test both policies with boundary cases, reused windows and liblz4. CI builds both drivers from the checkout and checks the source manifest outside Git. The v0.1.0 compatibility check is a separate local command.
- Replace the Linux decoder snapshot with a [pinned upstream link](https://github.com/torvalds/linux/blob/f0ef073e213a3a1a494b6f55a76ce1242600a453/lib/lz4/lz4_decompress.c).
- The [0.1.4 source audit and license notices](https://github.com/glebvmx/rattle-rnd/blob/d110ab4e3f5b5180d3462116781a576aa27861df/docs/AUTHORSHIP.md#sources-used-in-014) document the origins of this version and a notice omitted from its archive.

## v0.1.3

- Decode up to two short sequences after a shared bounds check. The decoder reads the second token before copying the first match and can resume at that token if it needs the general parser.
- Extend the AnTT proof and run the paired decoder from the current checkout with `bazel test //ci:decode_test`. The block model, public API and 64-byte slack are unchanged.
- Keep the Bazel module source-only.

## v0.1.2

The decoder, its proofs and the v0.1.0 programs are unchanged.

- Moved the v0.1.0 programs out of the source tree so the Bazel module contains only source files.

## v0.1.1

Bazel packaging only. The decoder, its proofs and the v0.1.0 programs are unchanged.

- Named the Bazel module `rattle_lz4_block`, so that other projects can depend on `@rattle_lz4_block//:lz4`.

## v0.1.0

First distribution of the LZ4 decoder. The existing compiler package has its own version and release.

- Added `decode_into` for initialized, caller-owned output windows.
- Preserved `decode`, `decode_with_capacity`, the CLI and 64 bytes of copy slack.
- Proved equality of the logical output for arbitrary initial windows.
- Included a reuse driver, boundary tests, a Linux x86-64 archive and its SHA-256 manifest.
- Documented [the architecture](docs/ARCHITECTURE.md) and [performance measurements](docs/BENCHMARKS.md).

The implementation follows [the capacity hint in #7](https://github.com/glebvmx/rattle-rnd/pull/7). The experimental short path described in the measurement notes remains outside this release.
