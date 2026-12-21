# Decoder API

The input is one independent [block](lz4_Block_format.md). The caller supplies no external dictionary. All three entry points implement the same acceptance rules in [the model](../specs/Lz4.antt).

```rust
pub fn decode(block: &[u8]) -> Option<Vec<u8>>
pub fn decode_with_capacity(block: &[u8], capacity: usize) -> Option<Vec<u8>>
pub fn decode_into(block: &[u8], out: &mut Vec<u8>) -> Option<usize>
```

## Ownership

The first two functions allocate a vector and truncate it to the logical result. The first estimates the output size from the input length. The second takes a byte count as a hint. An undersized estimate can grow.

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

The optional unsigned byte count selects the capacity hint. Exit codes are 0 for success, 1 for a file error and 2 for a missing argument, invalid capacity or rejected block. The CLI handles one block per process. Use the library for repeated calls.
