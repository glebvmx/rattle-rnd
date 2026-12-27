# rattle-rnd

**An LZ4 block decoder in [Rattle](https://github.com/anthropics/rattle) with machine-checked AnTT proofs.** Decode one independent block at a time or reuse a caller-owned output window across blocks.

[Use as a library](#use-as-a-library) · [Try the CLI](#quick-start) · [API](docs/API.md) · [Architecture](docs/ARCHITECTURE.md) · [Proofs](docs/VERIFICATION.md) · [Measurements](docs/BENCHMARKS.md) · [Changes](CHANGELOG.md)

Supply a **raw LZ4 block**. A framed `.lz4` file needs a frame reader first. This research implementation has no output quota. Use bounded, trusted inputs.

## Use as a library

Get [`rattle_lz4_block` 0.1.2](https://rattle.onle.gs/m/rattle_lz4_block/) from Rattle on Legs, an unofficial community registry. In your Rattle project's `.bazelrc`, list the Bazel Central Registry (BCR) first. Bazel then checks Rattle on Legs for module versions missing from the BCR, including this decoder.

```text
common --registry=https://bcr.bazel.build
common --registry=https://rattle.onle.gs
```

Add the decoder to your root `MODULE.bazel`.

```starlark
bazel_dep(name = "rattle_lz4_block", version = "0.1.2")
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

## Quick start

The Bazel module contains source only. The [v0.1.0 archive](https://github.com/glebvmx/rattle-rnd/releases/download/v0.1.0/rattle-rnd-v0.1.0-linux-x86_64.tar.xz) contains the original Linux x86-64-v3 programs and their notices. From the repository root, download and verify the archive and decode a five-byte literal.

```sh
curl -fLO https://github.com/glebvmx/rattle-rnd/releases/download/v0.1.0/rattle-rnd-v0.1.0-linux-x86_64.tar.xz
sha256sum -c delivery/SHA256SUMS
tar -xJf rattle-rnd-v0.1.0-linux-x86_64.tar.xz
(cd rattle-rnd-v0.1.0 && sha256sum -c SHA256SUMS)
printf '\120hello' > hello.block
./rattle-rnd-v0.1.0/decompress hello.block hello.txt
cat hello.txt
```

`decompress` writes the five bytes `hello` to `hello.txt`. The final `cat` command prints them.

## Pick an output policy

| Entry point | Return type | When to use it |
| --- | --- | --- |
| `decode(block)` | `Option<Vec<u8>>` | The output size is unknown. |
| `decode_with_capacity(block, n)` | `Option<Vec<u8>>` | A size estimate is available. |
| `decode_into(block, &mut out)` | `Option<usize>` | Many blocks share an initialized vector. |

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
    L -->|Input exhausted| R[Return prefix]
    L -->|More input| D[Check offset]
    D --> M[Copy match]
    M --> L
    S[AnTT block model] -. contracts and invariants .-> L
    S -. prefix equality .-> R
```

The [decoder](src/lib.rt) agrees with the [block model](specs/Lz4.antt). For a fixed input, the [independence lemma](specs/Window.antt#L236) establishes the same success or failure, length and logical bytes for any two initialized windows. The unused tail is deliberately unspecified. [Verification](docs/VERIFICATION.md) describes the trust boundary and the tests against liblz4.

## What changed on one workload

On a Ryzen 9 5900X, one source archive decoded at **4,170 MB/s** using a reused window and **2,911 MB/s** using the size hint. The 43.24% difference includes allocation and page costs. The [measurements](docs/BENCHMARKS.md) separate explicit clearing, other corpora and a later comparison with liblz4.

## Reproduce the checks

With the [pinned Rattle toolchain](docs/DEVELOPMENT.md#building) set up, run the tests against the **current decoder** and verify the proof digests.

```sh
bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test
bazelisk build --lockfile_mode=error //ci:proofs
sha256sum --strict --check delivery/proofs.sha256
```

To check compatibility with the **archived CLI** separately, run

```sh
bash ci/check.sh
```

This checks source and archive digests and runs the model, binary and reuse suites against the v0.1.0 programs, which it downloads from the release page. The reference programs use glibc. CI also runs the [proof checks](docs/VERIFICATION.md#checking-a-release) with the [pinned compiler](https://github.com/glebvmx/rattle-rnd/releases/tag/compiler-0.1.0-git3237c1496). The [development notes](docs/DEVELOPMENT.md) cover toolchain setup and the earlier CLI experiments.

## Credits

Thanks to [papaonlegs](https://github.com/papaonlegs) for packaging the Bazel module, independently testing it in a clean project and [listing it on Rattle on Legs](https://github.com/glebvmx/rattle-rnd/issues/9#issuecomment-8098611604).

The original example and toolchain come from [Anthropic Rattle](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56). See [LICENSE](LICENSE), [NOTICE](NOTICE), [Rattle notices](NOTICE.rattle), the [LZ4 reference source](benchmark/lz4_reference.c) and the [block format](docs/lz4_Block_format.md) for attribution and applicable terms.
