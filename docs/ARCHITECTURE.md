# How a block becomes a prefix

A block has two cursors. The input cursor points at the next unread byte. The output cursor `end` counts valid bytes in an initialized vector. Only `out[..end]` is the dictionary. The [loop](../src/lib.rt#L288) sets `end = 0` at the beginning of every call.

```mermaid
flowchart TD
    A[decode or decode_with_capacity] --> B[Allocate a window]
    C[decode_into] --> D[Borrow the caller's window]
    B --> E[sequences_into]
    D --> E
    E --> F[Read token and literal length]
    F --> G[Check input and append literals]
    G -->|Input exhausted| H[Return logical length]
    G -->|More input| I[Read little-endian offset]
    I -->|Zero or beyond end| J[None]
    I -->|In dictionary| K[Extend match length and copy]
    K --> F
    H --> L[Owned result truncates]
    H --> M[Borrowed window keeps length]
```

Missing bytes and invalid length encodings also return `None`. Each loop iteration consumes a token. The last sequence ends after its literal run. The [parser](../specs/Parser.antt) and [block model](../specs/Lz4.antt) specify what each step consumes.

## Overlap

Suppose the prefix is `AB`, distance is 2 and the match adds six bytes. The second pair comes from bytes produced by the first pair.

```text
before       A B | . . . . . .
copy 1       A B | A B . . . .
copy 2       A B | A B A B . .
copy 3       A B | A B A B A B
```

A snapshot of six old bytes would read beyond the two-byte dictionary. For a match of at most 32 bytes that fits within its distance, `copy_short` can take one wide snapshot. Otherwise `copy` handles distances of at least 32 with two ordered 32-byte copies per iteration. At smaller distances, `repeat` expands the period and handles distance one with a fill. The [proofs](../proofs/Lz4.antt) relate each route to the byte-by-byte model.

## Wide writes and slack

```text
index    0                 end          n             n + 64
         | logical prefix  | future data | copy slack  |
         |<-------- initialized vector length -------->|
```

Here n is the eventual output length. A short literal run can write 16 bytes when the input actually contains that many readable bytes. Only its declared length advances the cursor. Wide match copies obey the same prefix rule. No extra input padding is assumed.

[make_room](../src/lib.rt#L225) checks addition before growth, preserves the existing prefix and provides space for the run and 64 bytes of slack. Its growth calculation checks a further margin of 128 bytes beyond the new end. If the calculation cannot be represented, the decoder falls back to exact append operations. See [verification](VERIFICATION.md) for the invariant.

## Window lifetime

```mermaid
stateDiagram-v2
    [*] --> Initialized
    Initialized --> Decoding: end = 0
    Decoding --> Consume: Some(n)
    Consume --> Initialized: finish reading prefix
    Decoding --> Initialized: None, discard contents
```

A window can outlive many blocks. A dictionary lives for one call. This distinction lets the caller keep initialized memory without carrying data dependencies between blocks.
