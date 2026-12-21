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
| `reuse/` | A test driver for the three decoder entry points and the cost of clearing the window. |
| `benchmark/` | The speed harness against upstream `liblz4`, and a check of the model against it. |
| `packaging/` | Packs a built compiler into a Debian package, and puts an installed one where Bazel expects it. |
| `docs/` | The upstream description of the block format, and the Linux kernel's decompressor, for reference. |

## What is proved

`decode` in `src/lib.rt` returns what the model in `specs/Lz4.antt` returns for
the same block: the bytes of a well-formed block, or `None` for a malformed
one. The model gives `None` for a token that runs out of bytes, an offset of
zero, an offset that reaches before the start of the output, and a length that
no `usize` can hold. `decode_with_capacity` returns the same bytes as `decode`:
it takes the capacity that the window starts with.

`decode_into` takes the window itself. Its `value` contract says that the
returned length and the final window, viewed as an optional prefix, give
the same answer as the model. Its `bound` contract says that the prefix
fits. The lemma `independent` in `specs/Window.antt` applies these facts to
two calls on the same block. Both fail, or both succeed with equal prefixes.
Since each prefix fits, its length is exactly the returned number. The
initial windows can differ in both length and contents.

Every function that a contract names is tied to its twin in the model by that
contract, and `bazel build //...` checks all of them, with the proofs that
discharge what the contracts leave open. `bazel build //decompress:decompress`
also checks `main`'s contract for the whole program and compiles the proved
code.

The model itself is not proved to match the format. It is checked against
`liblz4` by `benchmark/check_model.py`.

## How it decodes

Each call of `sequences_into` starts with an empty dictionary. The caller
or the allocating wrapper supplies the window. The cursor `end` records
how much of it holds the output so far. A copy moves whole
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

## Reusing the output window

If you decode many independent blocks, initialize a vector once and keep
its length between calls. For example, given a known upper bound on the
output size, the same vector can serve the entire loop. The example
assumes the size and allocation are valid.

```rust
let mut out = vec![0u8; max_output.checked_add(64).unwrap()];
for block in blocks {
    match lz4::decode_into(block, &mut out) {
        Some(n) => consume(&out[..n]),
        None => continue,
    }
}
```

Only the first `n` bytes are the result. The tail can contain old data or
bytes written by a wide copy. On `None` the window may have grown and its
contents are unspecified. You can reuse it immediately for the next block.
Do not clear or truncate the vector between blocks if you want to reuse
the initialized space.

For a block that decodes to `n` bytes, a length of at least `n + 64` avoids
growth when `n + 128` fits in `usize`. Each intermediate end is at most
`n`, leaving room for the 64 bytes of slack. Reserving capacity alone leaves
the length unchanged. If the size is unknown, start with `Vec::new()` and
let the window grow. The initial size imposes no limit on decoded output.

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

## Checking reuse

With the `reuse` and `decompress` binaries available, run the following
from the repository root with Python 3.9 or later.

```sh
python3 benchmark/check_reuse.py
```

The script looks under `bazel-bin`. Set `REUSE` and `DECOMPRESS` to use
binaries elsewhere. The driver checks the three APIs against the same
expected output. It varies the initial length and fill byte, checks that a window
with enough space keeps its length, capacity and address and reuses a window after failure.
The script uses the Python model and a known answer for offset 65535.
The driver is test code. The proof covers the decoder.

To inspect timing for one pair of compressed and original files, run
`bazel-bin/reuse/reuse block.lz4 original 5`. Each line gives a mode and
the elapsed nanoseconds. Modes 0 through 3 are `decode`,
`decode_with_capacity` with the original size, `decode_into` with a reused
window, and `decode_into` with a full clear inside the timed interval.
Each round rotates the order and checks the results outside the timer.

## CI

Each push to `main` and each pull request runs `.github/workflows/ci.yml` on a
standard GitHub runner, which has 4 cores and 16 GiB of memory. It installs the
compiler from the release, fetches the Rattle sources, runs
`bazelisk build //...` and then checks the model against `liblz4`.

The compiler's own bootstrap is not run there: it takes four to six hours on 12
cores with 32 GiB of memory.
