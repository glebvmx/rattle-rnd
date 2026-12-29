# How a block becomes a prefix

A block has two cursors. The input cursor points at the next unread byte. The output cursor `end` counts valid bytes in an initialized vector. Only `out[..end]` is the dictionary. The [loop](../src/lib.rt) sets `end = 0` at the beginning of every call.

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

## Strict state

The diagram above follows the original API. The strict wrappers allocate the same way and call [decode_strict_into](../src/lib.rt). This loop carries one extra machine word. It starts at zero because every encoded match has length at least four. The general path records the run after `copy_match`. On the paired path `follow_strict` returns both the new logical end and the last committed run. When the second probe misses, both numbers still describe the first match.

At exhaustion, `strict_tail` uses the final literal count already available in the loop. It accepts a zero previous run immediately. Otherwise it requires at least five literals, then checks the twelve-byte distance with guarded subtraction. It can reject after writing the whole result. Discard those bytes and keep the vector. The [trace](../specs/Trace.antt) exists only in AnTT.

## Two short sequences in one iteration

The [decoder](../src/lib.rt) can share a bounds check across two sequences. Each can have up to 14 literals and a match of 4 to 32 bytes that fits within its distance. The offset must point into the logical prefix after those literals. The input needs 36 readable bytes including the first token, enough for two tokens, 28 literals, two offsets and two single-byte match extensions. The window needs room for 92 output bytes and 64 bytes of slack.

The decoder reads the second token on a private cursor before writing the first sequence. It checks the second offset against the prefix **after** the first copy, so the second match can use the new bytes. If the second sequence needs the general parser, its token remains unread on the main cursor. If the first probe fails, parsing resumes just after the first token with the window unchanged.

## Overlap

Suppose the prefix is `AB`, distance is 2 and the match adds six bytes. The second pair comes from bytes produced by the first pair.

```text
before       A B | . . . . . .
copy 1       A B | A B . . . .
copy 2       A B | A B A B . .
copy 3       A B | A B A B A B
```

A snapshot of six old bytes would read beyond the two-byte dictionary. For a match of at most 32 bytes that fits within its distance, `copy_short` can take one wide snapshot. For distances of at least 128, `copy` issues two ordered 32-byte lanes per iteration. Smaller distances go through `expand`, which handles distance one with a fill.

On matches of at least 256 bytes, `widen` grows the usable displacement. Each step writes a 32-byte lane and commits at most one displacement. The distance doubles once the initialized periodic prefix contains two copies of the current period. At a displacement of 512 bytes or more the loop switches to two lanes per iteration. If the match ends during expansion, no bulk copy is needed. The [proof of the displacement change](VERIFICATION.md#increasing-the-match-distance) explains why the source stays in phase.

On shorter matches, `expand` doubles the available displacement after each partial lane. Once the displacement reaches 32, each iteration can commit a full lane using that fixed displacement.

For example, distance 3 starts by committing 3, 6, 12 and 24 bytes, provided the match lasts that long. The next displacement is 48. Reading 48 bytes back has the same phase as reading 3 bytes back. Each load snapshots 32 initialized bytes. Only the committed prefix contributes to the dictionary.

[Window.copy_periodic_correct](../specs/Window.antt) identifies byte `i` of the match with the byte at `start - distance + i % distance` in the original dictionary. The `Tile` invariant tracks that relation across partial and full lanes. [The implementation proofs](../proofs/Lz4.antt) project the resulting storage down to the requested length.

## Wide writes and slack

```text
index    0                 end          n             n + 64
         | logical prefix  | future data | copy slack  |
         |<-------- initialized vector length -------->|
```

Here n is the eventual output length. A short literal run can write 16 bytes when the input actually contains that many readable bytes. Only its declared length advances the cursor. Wide match copies obey the same prefix rule. No extra input padding is assumed.

[make_room](../src/lib.rt) checks addition before growth, preserves the existing prefix and provides space for the run and 64 bytes of slack. Its growth calculation checks a further margin of 128 bytes beyond the new end. If the calculation cannot be represented, the decoder falls back to exact append operations. See [verification](VERIFICATION.md) for the invariant.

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
