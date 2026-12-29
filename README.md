# rattle_lz4_block

**An LZ4 block decoder in [Rattle](https://github.com/glebvmx/rattle) with machine-checked AnTT proofs.** Decode one independent block at a time or reuse a caller-owned output window across blocks.

[Use as a library](#use-as-a-library) · [Rattle toolchain](https://github.com/glebvmx/rattle) · [Run the checks](#reproduce-the-checks) · [API](docs/API.md) · [Architecture](docs/ARCHITECTURE.md) · [Proofs](docs/VERIFICATION.md) · [Measurements](docs/BENCHMARKS.md) · [Changes](CHANGELOG.md)

Supply a **raw LZ4 block**. A framed `.lz4` file needs a frame reader first. This research implementation has no output quota. Use bounded, trusted inputs.

**Version 0.1.7** packages just the library, its specifications and proofs, the two Bazel files, LICENSE and NOTICE. The six APIs and their proofs are unchanged from 0.1.6. The [benchmark data](docs/measurements/v016/), [articles](docs/BENCHMARKS.md), test drivers and CI tools stay in this repository.

The decoder expands the initialized period before copying long overlapping matches. It retains the paired sequence parser introduced in earlier releases. [Two AnTT theorems](docs/VERIFICATION.md#compatibility-with-014) show that the permissive and strict models return exactly the same results as their 0.1.4 counterparts, including rejection. All six public signatures, their contracts and the permissive CLI default remain unchanged. [Two Blocks, One Output](docs/STRICT_LZ4.md) explains why two encodings of the same bytes can differ in validity.

## Use as a library

This project ships the LZ4 source, specifications and proofs. The [Rattle toolchain](https://github.com/glebvmx/rattle) is maintained separately.

For **0.1.7**, download the [source archive](https://github.com/glebvmx/rattle-rnd/releases/download/v0.1.7/rattle_lz4_block-0.1.7.tar.gz) and verify its SHA-256 against the [release notes](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.7). If [Rattle on Legs](https://rattle.onle.gs/m/rattle_lz4_block/) does not list this version yet, extract the archive and use a [local override](docs/API.md#using-a-local-copy).

In your project's `.bazelrc`, put [Rattle on Legs](https://rattle.onle.gs/) first. Bazel checks it for the decoder and falls back to the Bazel Central Registry for dependencies such as `rules_cc`.

```text
common --registry=https://rattle.onle.gs
common --registry=https://bcr.bazel.build
```

In your root `MODULE.bazel`, select the decoder version. Use this line with the local override until 0.1.7 is listed.

```starlark
bazel_dep(name = "rattle_lz4_block", version = "0.1.7")
```

Keep your [local Rattle override](https://rattle.onle.gs/add/#rattle-override) in the same file. Bazel ignores overrides in dependencies. If your project needs an override, point `path` at the directory containing `MODULE.bazel` in your configured Rattle checkout.

```starlark
bazel_dep(name = "rattle")
local_path_override(
    module_name = "rattle",
    path = "../rattle/rattle",
)
```

Add `"@rattle_lz4_block//:lz4"` to your target's `deps` in `BUILD.bazel`. The crate name in your code is `lz4`. This snippet decodes one block in a [Rust-dialect Rattle program](decompress/src/main.rt).

```rust
let bytes = lz4::decode(b"\x50hello").unwrap();
assert_eq!(&bytes[..], b"hello");
```

The high nibble of `0x50` announces five literal bytes. For other inputs, handle `None` if the decoder rejects the block. See [output policies](#pick-an-output-policy) for repeated calls.

## Pick an output policy

| Permissive (default) | Strict (since 0.1.4) | Returns |
| --- | --- | --- |
| `decode(block)` | `decode_strict(block)` | Owned `Option<Vec<u8>>` |
| `decode_with_capacity(block, n)` | `decode_strict_with_capacity(block, n)` | Owned `Option<Vec<u8>>` with a size hint |
| `decode_into(block, &mut out)` | `decode_strict_into(block, &mut out)` | `Option<usize>` for the caller's window |

Both require a final literal sequence. After any match, strict decoding additionally requires five or more final literals and at least twelve **output** bytes from the last match's start to the end. Literal-only blocks can be shorter.

```rust
let mut out = vec![0u8; max_output.checked_add(64).unwrap()];
for block in blocks {
    match lz4::decode_into(block, &mut out) {
        Some(n) => consume(&out[..n]),
        None => continue,
    }
}
```

Each call starts with an empty dictionary. Consume only the returned prefix. Keep the length for the next call, even after failure. See [buffer sizing and error handling](docs/API.md).

## What is verified

```mermaid
flowchart LR
    B[Block] --> L[Literal run]
    L -->|Input exhausted| E{Ending allowed by policy?}
    E -->|Yes| R[Return prefix]
    E -->|No| X[None]
    L -->|More input| D[Check offset]
    D --> M[Copy match]
    M --> L
    S[AnTT block model] -. contracts and invariants .-> L
    S -. prefix equality .-> R
```

The [decoder](src/lib.rt) agrees with the [permissive model](specs/Lz4.antt) or [strict model](specs/Strict.antt), according to the selected API. The [trace theorem](specs/Trace.antt) connects strict success in both directions to a complete parse with a valid ending. For a fixed input, the [`Window.independent` lemma](specs/Window.antt#L177-L187) establishes the same success or failure, length and logical bytes for any two initialized windows. The unused tail is deliberately unspecified. [Verification](docs/VERIFICATION.md) describes the trust boundary and the tests against liblz4.

## Performance

On a Ryzen 9 5900X the 1 MiB repetitive block reached **64,937 MiB/s** in Normal with a reusable buffer. The paired gain over 0.1.5 was **9.695×** (95% interval 9.177–9.781). JSON and logs had no clear speed change. Silesia was 0.8% slower in pairs.

| 1 MiB Normal | MiB/s | Research goal |
|---|---:|---:|
| Repetitive | 64,937 | 50,000 |
| JSON | 11,819 | 12,000 |
| Silesia sample | 5,004 | 4,800 |
| Logs | 6,343 | 6,500 |

Both modes met the regression limits after repeating the 48-block matrix. The tightest result was a 4.93% slowdown on 1 KiB logs in Normal. Across 18 independent cases per API the geometric means were 0.38–0.59% below 0.1.5. See the [English report](docs/performance.md), [русский отчёт](docs/performance.ru.md), [raw results and replay commands](docs/measurements/v016/) and [historical comparisons](docs/BENCHMARKS.md).

## Reproduce the checks

Set up the [pinned Rattle toolchain](docs/DEVELOPMENT.md#building), GCC, curl, Go 1.22 or newer and Python 3. From a full Git checkout, run

```sh
bash ci/check.sh
```

The script checks the source list and hashes directly on disk, then builds both test programs. It uses two pinned liblz4 source files in temporary storage for differential tests. The migration check also needs the pinned 0.1.4 source archive. See the [stand procedure](ci/stand/README.md) for archive verification. Neither dependency is needed to decode a block. Bazel also checks the [proofs](docs/VERIFICATION.md#checking-a-release) and runs the native decoder tests.

## Credits

Thanks to [papaonlegs](https://github.com/papaonlegs) for packaging the Bazel module, independently testing it in a clean project and [listing it on Rattle on Legs](https://github.com/glebvmx/rattle-rnd/issues/9#issuecomment-8098611604).

Gleb Orlioglo developed the LZ4 decoder and its strict block model. See [authorship and dependencies](docs/AUTHORSHIP.md) for the 0.1.5 source audit.

For comparison, see the [Linux kernel LZ4 decoder](https://github.com/torvalds/linux/blob/f0ef073e213a3a1a494b6f55a76ce1242600a453/lib/lz4/lz4_decompress.c) at commit `f0ef073e213a`.
