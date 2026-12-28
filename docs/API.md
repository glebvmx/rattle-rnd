# Decoder API

The input is one independent [block](https://github.com/lz4/lz4/blob/364d0b18341aef3ea6f9e42f8f0b49d074bc36bf/doc/lz4_Block_format.md). The caller supplies no external dictionary. Each output policy is available with the [permissive grammar](../specs/Lz4.antt) and, since 0.1.4, [strict ending checks](../specs/Strict.antt).

```rust
pub fn decode(block: &[u8]) -> Option<Vec<u8>>
pub fn decode_with_capacity(block: &[u8], capacity: usize) -> Option<Vec<u8>>
pub fn decode_into(block: &[u8], out: &mut Vec<u8>) -> Option<usize>

pub fn decode_strict(block: &[u8]) -> Option<Vec<u8>>
pub fn decode_strict_with_capacity(block: &[u8], capacity: usize) -> Option<Vec<u8>>
pub fn decode_strict_into(block: &[u8], out: &mut Vec<u8>) -> Option<usize>
```

## Choosing a policy

Both parsers require a final literal-only sequence and ignore its low token nibble. With a match, strict decoding requires at least five final literals and at least twelve bytes from the last match's start to the output end. Both accept short literal-only blocks. Strict success always gives the same bytes as permissive success.

| Input in hex | Permissive | Strict | Reason |
| --- | --- | --- | --- |
| `00` | Empty | Empty | Empty literal run |
| `1f 41` | A | A | Low nibble ignored |
| `13 41 01 00 50 42 43 44 45 46` | AAAAAAAABCDEF | AAAAAAAABCDEF | Seven copied and five literal bytes |
| `22 41 41 01 00 50 42 43 44 45 46` | AAAAAAAABCDEF | `None` | Six copied and five literal bytes |
| `14 41 01 00 40 42 43 44 45` | AAAAAAAAABCDE | `None` | Only four final literals |
| `13 41 00 00 50 42 43 44 45 46` | `None` | `None` | Zero distance |

## Using a local copy

With the [Rattle setup](../README.md#use-as-a-library), replace the decoder dependency in the **consumer's** root MODULE.bazel with the following lines, adjusting the path to the extracted release or checkout. Keep the Rattle override. The path must point to the directory containing the decoder's `MODULE.bazel`. Remove only the decoder override when your chosen version is listed in the registry.

```starlark
bazel_dep(name = "rattle_lz4_block", version = "0.1.5")
local_path_override(module_name = "rattle_lz4_block", path = "../rattle_lz4_block-0.1.5")
```

## Ownership

Within each policy, the first two functions allocate a vector and truncate it to the logical result. The first estimates the output size from the input length. The second takes a byte count as a hint. An undersized estimate can grow.

The third function borrows an initialized vector. It returns the prefix length and leaves the physical length available to subsequent calls. Reserving capacity alone does not initialize those bytes. Calling `clear()` after each block discards the length that enables reuse.

```rust
let mut out = Vec::new();
for block in blocks {
    if let Some(n) = lz4::decode_into(block, &mut out) {
        consume(&out[..n]);
    }
}
```

Finish consuming or copy the prefix before the next call. The decoder may overwrite the entire previous result. Never expose the unused tail to a consumer.

## Window size

For an output of n bytes, an initialized length of at least n + 64 avoids growth if n + 128 fits in `usize` and the allocation succeeds. Each intermediate end is at most n. A wide write can use the slack. A smaller window still works and can grow. The size hint and the initial length do not cap expansion. Memory exhaustion can terminate the process.

| Input in hex | Result | Why |
| --- | --- | --- |
| `00` | `Some(0)` | Empty final literal run |
| `10 41` | `Some(1)` and `A` | One final literal |
| `10 41 00 00` | `None` | Zero offset after writing a literal |
| `00 01 00` | `None` | No dictionary byte yet, even after a previous success |
| Empty input | `None` | Missing first token |

On `None` the length and bytes may have changed. Reuse the vector directly but discard the failed output. There is no rollback or data erasure guarantee.

## Command line

```sh
decompress INPUT OUTPUT [capacity]
```

The optional unsigned byte count selects the capacity hint. Exit codes are 0 for success, 1 for a file error and 2 for a missing argument, invalid capacity or rejected block. The CLI always uses the permissive policy and handles one block per process. Use the library for repeated calls.
