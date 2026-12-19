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
| `src/lib.rt` | The implementation, in Rattle, with contracts that tie it to the model. |
| `proofs/` | The proofs that the implementation agrees with the model. |
| `benchmark/` | The speed harness, against upstream `liblz4`. |
| `packaging/` | Packs a built compiler into a Debian package, and puts an installed one where Bazel expects it. |

## The format

An LZ4 block is a series of sequences. Each starts with a token byte: its high
nibble is a literal length and its low nibble a match length. A nibble of 15
means that the length continues in further bytes, each adding 255 while it is
255. The literals follow the token, then a two-byte little-endian offset, then
the match copies bytes from that far back in the output. The last sequence of a
block holds literals only.

See `doc/lz4_Block_format.md` of the upstream project.

## Building

The Rattle compiler is built by its own bootstrap, which needs 12 cores and
32 GiB of memory. From a checkout of `anthropics/rattle`:

```sh
(cd antt && rustup target add x86_64-unknown-linux-musl)
(cd rattle && ./bootstrap.sh)
```

Then this module builds against it, with `vendor/rattle` pointing at the
checkout:

```sh
bazel build //...          # the implementation and its proofs
bazel run //:program.dev  # check the proofs while working
```

### The compiler from a .deb

Bootstrapping the compiler takes hours, so pack it once and install it
anywhere:

```sh
packaging/debian/build-deb.sh ../rattle/rattle/build/rattle
sudo dpkg -i dist/rattle_0.1.0+git3237c1496-1_amd64.deb
```

The package installs `/usr/bin/rattle`, its license and its notices under
`/usr/share/doc/rattle`. It is a static x86-64 executable and needs a CPU
with AVX2.

With the package installed, a fresh machine needs only the Rattle sources and
the compiler from the package:

```sh
git clone https://github.com/anthropics/rattle.git ../rattle
ln -s ../rattle/rattle vendor/rattle
packaging/use-system-rattle.sh
bazel build //...
```

## The benchmark

```sh
benchmark/build.sh && benchmark/run.sh <corpus-file>
```

It measures the decompressor against upstream `liblz4`, the C library that the
kernel port follows.
