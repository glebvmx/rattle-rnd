# Changelog

## v0.1.2

The decoder, its proofs and the v0.1.0 programs are unchanged.

- Moved the archive with the v0.1.0 programs from the source tree to the [v0.1.0 release](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.0). `ci/check.sh` downloads it and checks its SHA-256 digest.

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
