# Authorship and source map

This audit covers the sources shipped in [rattle_lz4_block 0.1.4][release].
The LZ4 decoder started in [this project][start]. The model and the proof
work drew on Anthropic's **zlib** example. The pinned Rattle tree has no
LZ4 example from which this decoder could have been forked.

## The replacement in 0.1.5

The current decoder keeps the project's paired probes, strict policy,
public contracts and tests. It uses the [raw block specification][block]
to define the shared sequence grammar and a periodic dictionary for
match expansion. Rattle, AnTT, the standard library and Bazel remain
external dependencies. The benchmark uses the two [pinned LZ4 inputs][lz4]
only while building the C controls. The [migration proof][proof] compares
the new model to the old model in a separate test-only crate.

The developers had access to the earlier sources. This is an independent
reimplementation after a source audit. No formal clean-room process was used.
The map below describes the historical release. It also records the work
that informed the new design.

### How the replacement was checked

Run `python3 ci/audit_sources.py` at the project root after connecting
the [pinned Rattle checkout](DEVELOPMENT.md#building). It reads Git objects
at the pinned commit, including the port under `third_party`. It checks
exact file content and consecutive groups of four lines after removing
comments, punctuation-only lines and whitespace.

For 0.1.5, the scan compared 22 project files with 28,209 regular
`.rt` and `.antt` paths in the upstream Rattle tree. It found zero identical
files and two overlapping groups of standard library imports in
[the decoder proof](../proofs/Lz4.antt). No function or proof body matched
that four-line test. The same scan on the previous implementation identified
the parser, two driver modules, proof sections and output helpers.

A text comparison can miss reorganized code. The review also traced the
decoder from its first commit through the introduction of parser proofs,
chunk copying and the strict policy. The table below lists the historical
matches. In the replacement, a checked slice consumes literals in one
step, a shared transition updates both output policies, and a pointwise
invariant connects each new byte to its original dictionary position.
The conventions for declaring a Rattle library and selecting AnTT's
default tactic are still part of the toolchain interface.

## Project history

Gleb Orlioglo (glebvmx) wrote the LZ4 grammar and decoder, integrated
[the proof][verify] and [chunked writes][window], and later added
[paired sequences][pair] and [strict decoding with a trace proof][strict].
Farouk Umar (@papaonlegs) [named the Bazel module][module] and
[moved the historical programs out of the source tree][packages].
Git history records authorship of the changes here. The upstream notices
also identify work that predates those changes.

### Why the CLI heading changed

The [initial LZ4 command](https://github.com/glebvmx/rattle-rnd/blob/e7b5e4de8848fab8fb9f8f98574e1a8a7d7e0231/src/main.rt) carried the same Anthropic heading as the example.
The [file-based CLI](https://github.com/glebvmx/rattle-rnd/commit/c1656020d35f1b0eb3ca75081dc01d6708dc7692) replaced the prototype's I/O and diagnostics.
It [moved into its own package](https://github.com/glebvmx/rattle-rnd/commit/a6dd08430949f261894295e9e1b3f7a8f9062b8e)
and later [gained a capacity argument](https://github.com/glebvmx/rattle-rnd/commit/d5f00670d994fee14a815ed2df075d567650a781).
It opens the two files named by the caller and invokes the LZ4 decoder once.
The [upstream zlib program](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/zlib/decompress/src/main.rt)
uses a standard input/output filter with an I/O contract and retries decompression
when the destination is too small. We found no corresponding LZ4 command in
the pinned Rattle tree. The project history and this comparison informed
the attribution of [the CLI](../decompress/src/main.rt) to Gleb Orlioglo.

## Sources used in 0.1.4

The comparison uses [Rattle at 3237c1496][zlib]. Paths in the right column
are relative to its `rattle/examples/zlib/` unless linked separately.
Identical means a byte comparison of the release and the pinned source.

| Release file or routine | Origin and changes |
| --- | --- |
| `specs/Parser.antt` | Identical to `format/specs/Parser.antt`. |
| `ci/proofs/Lib.antt`, `reuse/proofs/Lib.antt` | Identical to `benchmark/drivers/rattle/proofs/Lib.antt`. |
| `proofs/Parsing.antt` | `format/proofs/Parsing.antt` with the module import changed. |
| `specs/Lz4.antt` | Local LZ4 grammar with byte feedback from `format/specs/Deflate.antt`. |
| `specs/Window.antt` | Adapted list, paste and copy lemmas from `lemmas/specs/`, `common/proofs/` and `bytes/proofs/Words.antt`. The result projection and reuse guarantee belong to this project. |
| `proofs/Invariants.antt`, `proofs/Lz4.antt`, `proofs/Takes.antt` | Adaptations of the output and parsing proofs in `common/proofs/`, `bytes/proofs/` and `format/proofs/`, extended to the paired and strict loops. |
| `src/lib.rt` | The LZ4 loop uses helpers adapted from `format/src/parser.rt`, `format/src/deflate.rt` and `bytes/src/lib.rt`. |
| `copy_short`, `copy`, `repeat` | [Rattle's port of zlib-ng][port], with local contracts and visibility. The upstream example uses a link to that port. |
| `proofs/Lib.antt` and crate declarations | Rattle module and Bazel templates with local dependencies and proof modules. |
| `specs/Strict.antt`, `specs/Trace.antt` | Project definitions and proofs using the parser above. |
| C reference and format document | [Upstream LZ4][lz4] files `lib/lz4.c`, `lib/lz4.h` (two local names) and `doc/lz4_Block_format.md`. |

## Notices

The project's own code is under [Apache-2.0](../LICENSE). See the
[project notice](../NOTICE) and the [upstream Rattle acknowledgments][notices].
The [Zlib notice in the attribution correction][correction] is an exact copy of the
[upstream notice][zlib-license]. It was missing from the published 0.1.4
archive. This correction leaves the original archive and Git tags intact.
The C reference carries its own [BSD terms][bsd].
The separately packaged compiler retains its own notices.

[release]: https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.4
[start]: https://github.com/glebvmx/rattle-rnd/commit/e7b5e4de8848fab8fb9f8f98574e1a8a7d7e0231
[verify]: https://github.com/glebvmx/rattle-rnd/commit/f7dda5a83f269ffbd59e1b7bae6229a50f1495d2
[window]: https://github.com/glebvmx/rattle-rnd/commit/58fdf8d56430ff7442adff3086096d62aa8ca98b
[pair]: https://github.com/glebvmx/rattle-rnd/commit/0298bd2
[strict]: https://github.com/glebvmx/rattle-rnd/commit/e453cdc
[module]: https://github.com/glebvmx/rattle-rnd/commit/ac1ddb0
[packages]: https://github.com/glebvmx/rattle-rnd/commit/a2eaa67
[zlib]: https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/zlib
[port]: https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/third_party/zlib-ng/examples/zlib/common/src/output.rt
[zlib-license]: https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/third_party/zlib-ng/LICENSE.md
[lz4]: https://github.com/lz4/lz4/tree/dbf3c319f9f8afafc1ce69c56ba5f5040aef04d4
[block]: https://github.com/lz4/lz4/blob/364d0b18341aef3ea6f9e42f8f0b49d074bc36bf/doc/lz4_Block_format.md
[proof]: ../migration/specs/Equivalence.antt
[notices]: https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/NOTICE
[correction]: https://github.com/glebvmx/rattle-rnd/blob/addd10df74a786593a0ae5ed8cc62e6d37e109b6/LICENSES/Zlib.txt
[bsd]: https://github.com/lz4/lz4/blob/dbf3c319f9f8afafc1ce69c56ba5f5040aef04d4/lib/lz4.c
