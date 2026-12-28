# Authorship and source map

This audit covers the sources shipped in [rattle_lz4_block 0.1.4][release].
The LZ4 decoder started in [this project][start]. The model and the proof
work drew on Anthropic's **zlib** example. The pinned Rattle tree has no
LZ4 example from which this decoder could have been forked.

## Project history

Gleb Orlioglo (glebvmx) wrote the LZ4 grammar and decoder, integrated
[the proof][verify] and [chunked writes][window], and later added
[paired sequences][pair] and [strict decoding with a trace proof][strict].
Farouk Umar (@papaonlegs) [named the Bazel module][module] and
[moved the historical programs out of the source tree][packages].
Git history records authorship of the changes here. The upstream notices
also identify work that predates those changes.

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

The project's own code is under [Apache-2.0](../LICENSE). Keep the
[project notice](../NOTICE) and [Rattle acknowledgments](../NOTICE.rattle).
The [Zlib notice](../LICENSES/Zlib.txt) is an exact copy of the
[upstream notice][zlib-license]. It was missing from the published 0.1.4
archive. This correction leaves the original archive and Git tags intact.
The C reference carries its own [BSD terms](../benchmark/lz4_reference.c).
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
