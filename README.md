# rattle-rnd

A verified LZ4 block decompressor, written in [Rattle](https://github.com/anthropics/rattle)
and proved correct with AnTT.

The goal is the one Anthropic set with their verified zlib: an implementation
of a real compression format, proved to agree with a small specification of
that format, and fast enough to be worth using.

## What is here

| Path | What it holds |
| - | - |
| `specs/Lz4.antt` | The mathematical model of the LZ4 block format: the grammar of a sequence, and what a block decodes to. |
| `specs/Parser.antt` | The parser combinators that the model is written with. |
| `specs/Window.antt` | The lemmas about writing over a list and about a match's copy: the window the decoder writes into, and how a match grows. |
| `src/lib.rt` | The implementation, in Rattle, with contracts that tie it to the model. |
| `proofs/` | The proofs that the implementation agrees with the model. |
| `decompress/` | `decompress`, a program that decodes one LZ4 block file. |
| `benchmark/` | The speed harness against upstream `liblz4`, and a check of the model against it. |
| `packaging/` | Packs a built compiler into a Debian package, and puts an installed one where Bazel expects it. |
| `docs/` | The upstream description of the block format, and the Linux kernel's decompressor, for reference. |

## What is proved

`decode` in `src/lib.rt` returns what the model in `specs/Lz4.antt` returns for
the same block: the bytes of a well-formed block, or `None` for a malformed
one. The model gives `None` for a token that runs out of bytes, an offset of
zero, an offset that reaches before the start of the output, and a length that
no `usize` can hold.

Every function that a contract names is tied to its twin in the model by that
contract, and `bazel build //...` checks all of them, with the proofs that
discharge what the contracts leave open. `bazel build //decompress:decompress`
also checks `main`'s contract for the whole program and compiles the proved
code.

The model itself is not proved to match the format. It is checked against
`liblz4` by `benchmark/check_model.py`.

## How it decodes

`sequences` writes the output into a window that it allocates up front, and
`end` says how much of the window holds the output so far. A copy moves whole
chunks, so it may write up to 64 bytes past what it adds. The window keeps that
much slack, and each step makes room for it.

The literals of a sequence go in as one 16-byte chunk when they are short
enough and the input has 16 bytes to read from, and as one slice copy
otherwise. A match of up to 32 bytes that does not overlap itself is one copy.
A longer one comes in steps of 64 bytes, or of whole periods when the distance
is under 32, so a run of one byte is a fill. The contracts of those steps name
the lemmas in `specs/Window.antt`, and `proofs/Invariants.antt` says what each
loop keeps.

## The format

An LZ4 block is a series of sequences. Each starts with a token byte: its high
nibble is a literal length and its low nibble a match length. A nibble of 15
means that the length continues in further bytes, each adding 255 while it is
255. The literals follow the token, then a two-byte little-endian offset, then
the match copies bytes from that far back in the output. The last sequence of a
block holds literals only.

See `docs/lz4_Block_format.md`, the upstream description of the format.

## Building

Bazel builds the implementation, its proofs and `decompress`. It needs x86-64
Linux, a CPU with AVX2, the Rattle sources at `vendor/rattle` and a Rattle
compiler. `.bazelversion` pins Bazel 9.3.1, which bazelisk reads.

### The compiler from a .deb

Bootstrapping the compiler takes hours, so pack it once and install it
anywhere:

```sh
packaging/debian/build-deb.sh ../rattle/rattle/build/rattle
sudo dpkg -i dist/rattle_0.1.0+git3237c1496-1_amd64.deb
```

The package installs `/usr/bin/rattle`, its license and its notices under
`/usr/share/doc/rattle`. It is a static x86-64 executable and needs a CPU
with AVX2. The same package is attached to the
[compiler-0.1.0-git3237c1496 release](https://github.com/glebvmx/rattle-rnd/releases/tag/compiler-0.1.0-git3237c1496).

With the package installed, a fresh machine needs only the Rattle sources of
the commit that the compiler was built from, and the compiler from the package:

```sh
git clone https://github.com/anthropics/rattle.git ../rattle
git -C ../rattle checkout 3237c1496
mkdir -p vendor
ln -s ../../rattle/rattle vendor/rattle
packaging/use-system-rattle.sh
bazel build //...           # the implementation, its proofs and decompress
```

`vendor/rattle` is the `rattle` folder of that checkout: the Bazel module with
the build rules, the standard library and the logic. The folder `vendor` is
not in this repository, so a fresh clone needs the `mkdir`.

### The compiler from its bootstrap

The Rattle compiler is built by its own bootstrap, which takes four to six
hours on 12 cores with 32 GiB of memory. From a checkout of
`anthropics/rattle`:

```sh
(cd antt && rustup target add x86_64-unknown-linux-musl)
(cd rattle && ./bootstrap.sh)
```

The bootstrap leaves the compiler in `rattle/build/rattle`, where the rules
look for it by default.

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

```sh
benchmark/build.sh
benchmark/run.sh <corpus-file>
```

`run.sh` compresses the corpus with upstream `liblz4`, the C library that the
kernel port follows, times its decompression and prints the speed. Then it
decodes the same block with the Rattle `decompress`, which writes the bytes it
decodes without timing itself; the two speeds are not compared.

## How fast it is

Measured on an x86-64 machine outside this repository, best of nine
decompressions of the same block, in MB/s of output, with the output going to
`/dev/null` and the block made by upstream `liblz4`:

| corpus | `decompress` | `liblz4` |
| - | -: | -: |
| a tar of source code, 262 MB | 1500 | 2410 |
| 50 MB of random bytes | 1660 | 1415 |
| 50 MB of zeros | 7050 | 10200 |
| 50 MB of a 1 KB pattern | 7000 | 10200 |

Random bytes expand to their own size, and there `decompress` is the faster of
the two. Zeros and the pattern expand 250-fold; there `liblz4` writes into a
buffer that its caller sized, while `decompress` allocates and grows an output
of its own, and on those blocks the growing costs about as much as the
copying.

## Checking the model against liblz4

`benchmark/check_model.py` runs the model of `specs/Lz4.antt`, transcribed
into `benchmark/model.py`, against `liblz4`:

- well-formed: `liblz4` compresses random input, and the model decodes it back
  to the same bytes;
- malformed: on random bytes, the model accepts exactly the blocks that
  `LZ4_decompress_safe` accepts, and decodes them to the same bytes.

```sh
benchmark/build.sh
python3 benchmark/check_model.py        # 60 well-formed blocks and 300 malformed ones
python3 benchmark/check_model.py 200    # 200 and 1000
```

It exits with a non-zero status if a check fails.

## Checking the binary against liblz4

`benchmark/check_binary.py` runs the built `decompress` against `liblz4`:

- well-formed: `liblz4` compresses random input, and the binary decodes it back
  to the same bytes;
- malformed: on random bytes, the binary accepts exactly the blocks that
  `LZ4_decompress_safe` accepts, and decodes them to the same bytes.

```sh
bazel build //decompress:decompress
benchmark/build.sh
python3 benchmark/check_binary.py        # 40 well-formed blocks and 120 malformed ones
python3 benchmark/check_binary.py 200    # 200 and 600
```

It exits with a non-zero status if a check fails.

## CI

Each push to `main` and each pull request runs `.github/workflows/ci.yml` on a
standard GitHub runner, which has 4 cores and 16 GiB of memory. It installs the
compiler from the release, fetches the Rattle sources, runs
`bazelisk build //...` and then checks the model against `liblz4`.

The compiler's own bootstrap is not run there: it takes four to six hours on 12
cores with 32 GiB of memory.
