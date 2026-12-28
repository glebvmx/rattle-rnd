# rattle-rnd

**An LZ4 block decoder in [Rattle](https://github.com/anthropics/rattle) with machine-checked AnTT proofs.** Decode one independent block at a time or reuse a caller-owned output window across blocks.

[Use as a library](#use-as-a-library) · [Rattle compiler](#rattle-compiler) · [Run the checks](#reproduce-the-checks) · [API](docs/API.md) · [Architecture](docs/ARCHITECTURE.md) · [Proofs](docs/VERIFICATION.md) · [Measurements](docs/BENCHMARKS.md) · [Changes](CHANGELOG.md)

Supply a **raw LZ4 block**. A framed `.lz4` file needs a frame reader first. This research implementation has no output quota. Use bounded, trusted inputs.

**0.1.5 is a development candidate.** It replaces the parser, window proofs and match copier. [Two AnTT theorems](docs/VERIFICATION.md#compatibility-with-014) compare both decoding policies with the released 0.1.4 model. All six entry points and the permissive CLI default stay the same. Read [Two Blocks, One Output](docs/STRICT_LZ4.md) for a worked counterexample, the AnTT proof and measurements.

## Use as a library

To try this checkout, use a [local override for 0.1.5](docs/API.md#using-a-local-copy). The [0.1.4 release](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.4) contains the source-only Bazel module. Check [Rattle on Legs](https://rattle.onle.gs/m/rattle_lz4_block/) for available versions. If 0.1.4 is not yet listed, use the [local override](docs/API.md#using-a-local-copy) with the extracted archive and substitute 0.1.4 in the module version and path. In your Rattle project's `.bazelrc`, list the Bazel Central Registry (BCR) first. Bazel then checks Rattle on Legs for module versions missing from the BCR, including this decoder.

```text
common --registry=https://bcr.bazel.build
common --registry=https://rattle.onle.gs
```

With 0.1.4 in the registry, add the decoder to your root `MODULE.bazel`.

```starlark
bazel_dep(name = "rattle_lz4_block", version = "0.1.4")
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

The [decoder](src/lib.rt) agrees with the [permissive model](specs/Lz4.antt) or [strict model](specs/Strict.antt), according to the selected API. The [trace theorem](specs/Trace.antt) connects strict success in both directions to a complete parse with a valid ending. For a fixed input, the [independence lemma](specs/Window.antt#L236) establishes the same success or failure, length and logical bytes for any two initialized windows. The unused tail is deliberately unspecified. [Verification](docs/VERIFICATION.md) describes the trust boundary and the tests against liblz4.

## What changed on one workload

On a Ryzen 9 5900X, one source archive decoded at **4,170 MB/s** using a reused window and **2,911 MB/s** using the size hint. The 43.24% difference includes allocation and page costs. The [measurements](docs/BENCHMARKS.md) separate explicit clearing, other corpora and a later comparison with liblz4.

## Rattle compiler

The LZ4 archive contains source only. For Linux x86-64 with AVX2, this project distributes a [separate Debian package](https://github.com/glebvmx/rattle-rnd/releases/tag/compiler-0.1.0-git3237c1496) built from [Anthropic Rattle at `3237c1496`](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56). This is the compiler used in CI.

[Download the amd64 package](https://github.com/glebvmx/rattle-rnd/releases/download/compiler-0.1.0-git3237c1496/rattle_0.1.0%2Bgit3237c1496-1_amd64.deb) or run these commands to download it, check the package before installation and verify the installed compiler.

```sh
(
  set -eu
  deb=rattle_0.1.0+git3237c1496-1_amd64.deb
  curl -fsSL 'https://github.com/glebvmx/rattle-rnd/releases/download/compiler-0.1.0-git3237c1496/rattle_0.1.0%2Bgit3237c1496-1_amd64.deb' -o "$deb"
  echo "172a04715f6b81da1eb25130a6d928dc976da7d3830767499f71b110fd500505  $deb" | sha256sum --strict --check -
  sudo dpkg -i "$deb"
  echo "f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0  /usr/bin/rattle" | sha256sum --strict --check -
)
```

Next, [connect the matching Rattle sources](docs/DEVELOPMENT.md#the-compiler-from-a-deb) for the Bazel rules, standard library and logic.

## Reproduce the checks

Set up the [pinned Rattle toolchain](docs/DEVELOPMENT.md#building), GCC, curl and Python 3. From the repository root, run

```sh
bash ci/check.sh
bazelisk build --lockfile_mode=error //ci:proofs //migration:proofs
sha256sum --strict --check delivery/proofs.sha256
bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test
```

The script checks the source list and hashes directly on disk, then builds both test programs. It also works in an unpacked release without Git metadata. It downloads and verifies two pinned liblz4 source files in temporary storage for differential tests. Only the migration check needs the historical source archive. Neither dependency is needed to decode a block. Bazel also checks the [proofs](docs/VERIFICATION.md#checking-a-release) and runs the native decoder tests.

## Credits

Thanks to [papaonlegs](https://github.com/papaonlegs) for packaging the Bazel module, independently testing it in a clean project and [listing it on Rattle on Legs](https://github.com/glebvmx/rattle-rnd/issues/9#issuecomment-8098611604).

Gleb Orlioglo developed this LZ4 decoder and its strict block model. The project uses the [Rattle toolchain](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56) as an external dependency. Version 0.1.4 used parts of the zlib example and its zlib-ng port. See the [authorship and source map](docs/AUTHORSHIP.md) for contributions, changes and license notices.

For comparison, see the [Linux kernel LZ4 decoder](https://github.com/torvalds/linux/blob/f0ef073e213a3a1a494b6f55a76ce1242600a453/lib/lz4/lz4_decompress.c) at commit `f0ef073e213a`.
