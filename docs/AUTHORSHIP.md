# Authorship of rattle_lz4_block

Gleb Orlioglo (glebvmx) wrote the [LZ4 decoder](../src/lib.rt), the
[block grammar](../specs/Lz4.antt) and the [strict ending rules](../specs/Trace.antt).
The [implementation proofs](../proofs/Lz4.antt) connect the six public
functions to the two models. The project code is licensed under
[Apache-2.0](../LICENSE).

Farouk Umar (@papaonlegs) [named the Bazel module][module] and
[moved the historical programs out of the source tree][packages].

## Sources and dependencies

The parser follows the [LZ4 block format][block]. Both modes expand matches
using the same periodic copy operation. The [window proof](../specs/Window.antt)
relates each copied byte to its position in the dictionary.

The [library target](../BUILD.bazel) depends on the Rattle standard library.
The [build guide](DEVELOPMENT.md#building) covers the external toolchain.
The [reference C code][lz4] is fetched for comparisons. The
[compatibility proof](../migration/specs/Equivalence.antt) uses the previous
models only in a [test target](../migration/BUILD.bazel).

## Long overlapping matches in 0.1.6

The [Blood study](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/docs/performance.md)
motivated increasing the copy distance. The [Blood decoder](https://github.com/glebvmx/blood-lz4/blob/a67d63c8ddcc3800ba5642ac06f1a2a0830063f7/src/block.blood)
copies complete initialized prefixes. Rattle uses the existing lane primitive and
a new AnTT invariant to track the usable displacement. The [measurement tools](../benchmark/study016/)
consume results from the Blood benchmark programs. The decoder has no Blood
runtime dependency or foreign calls.

## Source audit for 0.1.5

The implementation was developed with access to earlier sources. The review
combined a comparison of source text with a manual check of the parser, copy
operations and proof invariants. It was not a formal clean-room process.

To reproduce the comparison, connect the pinned Rattle checkout as described
in the build guide and run `python3 ci/audit_sources.py` from the project root.
The script compares complete files and groups of four consecutive lines after
removing comments, punctuation-only lines and whitespace.

For 0.1.5 the scan compared 22 project files with 28,209 upstream Rattle and
AnTT files. It found no identical files. The two matching groups were standard
library imports in [the decoder proof](../proofs/Lz4.antt). This check can
miss code that has been reorganized.

[module]: https://github.com/glebvmx/rattle-rnd/commit/ac1ddb0
[packages]: https://github.com/glebvmx/rattle-rnd/commit/a2eaa67
[lz4]: https://github.com/lz4/lz4/tree/dbf3c319f9f8afafc1ce69c56ba5f5040aef04d4
[block]: https://github.com/lz4/lz4/blob/364d0b18341aef3ea6f9e42f8f0b49d074bc36bf/doc/lz4_Block_format.md
