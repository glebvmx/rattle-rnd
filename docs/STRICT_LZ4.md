# Two Blocks, One Output: Proving LZ4 Block Conformance with Rattle and AnTT

```text
13 41 01 00 50 42 43 44 45 46
22 41 41 01 00 50 42 43 44 45 46
```

Both blocks decode to `AAAAAAAABCDEF`. Only the first passes the strict ending checks. What information did we lose by looking at the output alone?

## 1. The registry review

When [papaonlegs checked 0.1.3 for Rattle on Legs](https://github.com/glebvmx/rattle-rnd/issues/9#issuecomment-8132905357), the package built with proofs enabled. The tests also passed. The review pointed out that two rules about the end of a block were missing from the model.

The distinction matters when choosing an API. A reader recovering data from an old producer may want every block with a well-defined expansion. A tool validating a producer needs to notice when a match starts too late. The [LZ4 document](https://github.com/lz4/lz4/blob/364d0b18341aef3ea6f9e42f8f0b49d074bc36bf/doc/lz4_Block_format.md#end-of-block-conditions) permits decoders to reject violations. The original policy remains useful. This work adds the second policy and gives its acceptance criterion a precise meaning.

## 2. Reading a raw block

The caller supplies the exact extent of one independent block. Start with an empty dictionary. Each sequence begins with a token. The high nibble describes how many literal bytes to take. If those bytes reach the end of the supplied slice, the sequence is complete and the low nibble is unused. Otherwise read a two-byte little-endian distance and use the low nibble plus four for the match length.

A nibble of 15 requires an extension, even when the extra length is zero. Keep adding bytes while the last byte was 255. The match extension follows the distance. Literal extensions precede the literals.

A match can refer to bytes it has just generated. At distance one the decoder repeatedly copies the last byte. That observation lets us check both examples by hand.

## 3. The missing byte of history

Use zero-based positions in the **decoded** stream. The first token, `13`, contributes one literal A and a match of length 3 + 4. The second block starts with `22`, two literal As and a match of length 2 + 4. Both read distance `01 00`. Both finish with `50` and the five bytes BCDEF.

```text
position   0 1 2 3 4 5 6 7 8 9 10 11 12
output     A A A A A A A A B C  D  E  F
block 1    L M M M M M M M L L  L  L  L
block 2    L L M M M M M M L L  L  L  L
```

| Block | Last match start S | Match M | Final literals L | Size N | N − S |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 | 1 | 7 | 5 | 13 | 12 |
| 2 | 2 | 6 | 5 | 13 | 11 |

Suppose there were a predicate on decoded bytes alone that decided conformance. Applied to these two results it would receive identical arguments and have to give different answers. Even a byte-for-byte comparison against a trusted reference output cannot distinguish these endings. The regression test [strict_last_match_boundary](../ci/src/lib.rt) keeps both encodings.

## 4. What the original proof guarantees

In [0.1.3](https://github.com/glebvmx/rattle-rnd/tree/450fb2a27efc87268895c3a9b51ef98912d0ad8b), [Lz4.next_sequence](https://github.com/glebvmx/rattle-rnd/blob/450fb2a27efc87268895c3a9b51ef98912d0ad8b/specs/Lz4.antt) takes the decoded prefix as its state. It appends the literals, looks at the input remainder, then either finishes or expands one match. An empty remainder after a match still needs another token. This already enforces a literal-only final sequence.

The implementation uses an initialized vector whose physical length can exceed the decoded length. Its contract compares the logical prefix with the model. Both example blocks satisfy the original grammar and return the same prefix. No proof about that return value requires remembering which A came from a literal.

## 5. Auditing the written format

The reference for this interpretation is the [upstream document at 364d0b18](https://github.com/lz4/lz4/blob/364d0b18341aef3ea6f9e42f8f0b49d074bc36bf/doc/lz4_Block_format.md). The document at that revision has SHA-256 `5055dcfa77c209ea3a9f692d5768f46e0e686631941eb0fb14e110b0b8b0a6d0`. This table records a human reading of the text. The mathematical assertions below are what AnTT checks.

| Requirement or guidance | Audit of the original model | Strict policy |
| --- | --- | --- |
| Raw sequence stream, no framing fields | Slice length supplies the end. No dictionary from a previous call. | Same scope. Frame headers, checksums, dictionaries and dependent blocks are outside it. |
| Token and literal bytes | Division and remainder by 16 split the byte. An exact count of literals must exist. | Retained. Empty compressed input fails. |
| Extended lengths | A field of 15 consumes at least one byte. Each 255 requires another, including a terminating zero for exact multiples. | Retained. Truncated extensions fail. |
| Offset | Two bytes, low first. With byte inputs the maximum is 65,535. Zero or a distance beyond the current prefix fails. | Retained. The dictionary includes this sequence's literals. |
| Match | The minimum is four. A low nibble of 15 starts at 19. The model appends a byte at a time, so overlaps work. | Retained. |
| Final sequence | Ends immediately after literals. Its low nibble is ignored, even when it is 15. A missing terminal token fails. | Retained. `00` gives an empty result and `1f 41` gives A. |
| Final five literals | A shorter ending after a match used to succeed. | Require L ≥ 5 after a match. With no match the whole output is literal, including sizes 0 through 4. |
| Last match starts early enough | Its start was discarded. | Require S + 12 ≤ N. With no external dictionary S ≥ 1, so the smallest independent output containing a match has 13 bytes. |
| Large lengths and resource limits | The format has no finite length maximum. Each extended count in the model is bounded by 2⁶⁴ − 1. The executable checks addition on the specified 64-bit target. | Same restriction. The guidance on supporting 4 MiB is not a format limit. A successful allocation is a separate assumption. |
| Safe decoding and compression advice | Missing bytes, dictionary bounds and overlap are covered by the grammar and copying contracts. Metadata, allocation policy, output quotas and compressor strategies are separate concerns. | No additional acceptance rule for encoder preferences, including zeroing the unused nibble. |

The word “input” in the ending rules describes the source seen by the compressor. We count positions in its reconstruction. Subtracting a match's compressed cursor from the compressed size would measure a different quantity.

## 6. Separate the parse from the check

[Trace.antt](../specs/Trace.antt) defines an independent parser. Its step uses the existing byte grammar and the bytewise copy operation. For each match it saves the token, literals, position immediately before copying, distance and run length. It prepends the event, making the most recent match the list head. The terminal token, final literals and output size complete the trace. The predicate explicitly requires an empty input remainder.

```text
Parse block trace output = parse block ≡ some ((output, trace), [])

end_of [] l n = Unit
end_of (m ∷ ms) l n = (5 ≤ l) × (m.start + 12 ≤ n)
End t = end_of t.matches (length t.last_literals) t.size
```

Neither `Parse` nor `End` calls the strict decoder or its Boolean check. The no-match case is a separate constructor case. A full trace is useful for stating the claim, but keeping it while decoding would require space proportional to the sequence count.

[Strict.antt](../specs/Strict.antt) instead carries the prefix and two numbers. At a sequence boundary they are the last committed match length M and zero. On termination the second number becomes the literal count L. A run of zero denotes the absence of matches. The lemma `match_positive` justifies the sentinel, including the extended-length case.

Why is this enough? From the last match onward, exactly M copied bytes and L literal bytes are added. The theorem `last_match_equation` gives

```text
N = S + M + L
S + 12 ≤ N   ⇔   12 ≤ M + L
```

The proof uses natural numbers. In the program a sum of two lengths could overflow. The [actual function](../src/lib.rt) only subtracts after the comparisons establish the range.

```rust
fn strict_tail(last: usize, literals: usize) -> bool
    ensures { result ≡ strict.allowed last literals }
{
    let distance = 12usize;
    if last == 0 { return true; }
    if literals < 5 { return false; }
    if literals >= distance { return true; }
    last >= distance - literals
}
```

In the final branch, 5 ≤ L < 12. The required difference lies in 1…7. `end_iff` proves the position-to-length equivalence under the trace invariant. The four `strict_tail-returns` obligations connect the branches to `Strict.allowed`.

## 7. Soundness and completeness

The central theorem in [Trace.antt](../specs/Trace.antt) is short because the work happens earlier.

```text
pub strict_equivalence : (b y : Bytes)
    → Equivalent (S.decode b ≡ some y) ((t : Trace) × Parse b t y × End t)
strict_equivalence b y = (strict_soundness b y, strict_completeness b y)
```

Here `S` names the strict summary model. `Equivalent` is a pair of functions, one for each implication. The dependent pair on the right supplies the witness itself.

The proof of `parse_agreement` follows the trace, summary and permissive parsers with the same bound on remaining steps. At each nonterminal step the literal prefix and the copied bytes agree. The new match starts at the prefix length and contributes exactly its run length. At termination `literal_count` relates the terminal list to the encoded count. The invariant `Fits` now gives the equation above. A failing parse forces both other parsers to fail.

* **Soundness.** A successful summary rules out trace failure. Recover the trace and the same output, extract the true Boolean check, then apply the forward direction of `end_iff`.
* **Completeness.** Given the trace, agreement determines the summary. The reverse direction of `end_iff` makes its check true and the result is the supplied output.

`parse_deterministic` gives uniqueness of both trace and output. This equivalence is a theorem about the models. The concrete link is the postcondition of each returning Rattle call.

## 8. Keeping permissive results stable

`parse_erasure` establishes `erase (S.sequences b) ≡ L.sequences b`, including the unconsumed suffix and failures. Erasure occurs **before** filtering. Erasing after filtering would lose the second opening block.

Given strict success, `parse_output` projects its witness to the original result. This proves `strict_refinement`. Conversely `permissive_failure` rules out strict success when the original parser fails. Permissive success alone makes no claim about the tail.

## 9. Proving the two-sequence fast path

The [implementation](../src/lib.rt) keeps the original permissive loop. The separate strict loop avoids adding a mode check to every permissive sequence. This duplicates some control flow and proof obligations. Both paths share length parsing, window growth and all copy routines.

The strict loop invariant in [Invariants.antt](../proofs/Invariants.antt) relates the tuple `(take end out, (last, 0))` and the remaining input to the whole block's summary parse. A direct match and a general match both establish a new invariant with `last` set to the committed run.

The subtle case is a preview. With at least 36 input bytes including the token, 156 free output bytes and the arithmetic guard satisfied, the decoder can inspect a second token before writing the first copy. Either short sequence may contribute 14 literals and a 32-byte match. The window has room for twice 46 bytes plus 64 bytes of slack.

```rust
let mut tail = probe;
let ahead = next(&mut tail);
end = write_short(out, end, input, lit, run, d);
let pair = follow_strict(&mut probe, ahead, tail, out, end, run);
end = pair.0;
last = pair.1;
input = probe;
```

If the second probe fails, `follow_strict` preserves the first run, cursor and window. If it commits, its result describes the second run. A stale first run would misclassify adjacent matches of lengths six and seven followed by five literals. [strict_last_match_after_preview](../ci/src/lib.rt) tests both orders, with distance 64 for a fast copy and distance one for overlapping fallback.

In [Lz4.antt](../proofs/Lz4.antt), `decode_strict_into-loop-input-preserved` uses one or two applications of `loop-turns`. The theorem `follow_strict-returns-then-d-end-clause-step` discharges the second hit. The general branch uses `decode_strict_into-loop-input-preserved-2`. [takes-strict](../proofs/Takes.antt) supplies progress of the parser step. Every malformed exit has to imply failure of the whole parse.

## 10. A window is larger than its result

```text
view result out.new ≡ strict.decode block.now
fits result out.new
```

These are the actual postconditions of `decode_strict_into`. On `Some(n)`, `view` reads just the first n bytes. `fits` proves the vector has at least n bytes. Without the bound, `take` could silently return a shorter list. Applying [Window.independent](../specs/Window.antt) to two calls makes their results and visible prefixes equal regardless of initial contents.

Keeping the physical length allows reuse. For an n-byte result, n + 64 initialized bytes suffice to avoid growth when n + 128 fits and allocation succeeds. The whole prefix starts empty on the next call. A late ending check can return `None` after writing all the output. There is no rollback. The caller must discard the failed result.

The copy lemmas allow copying through overlap and writing beyond the logical end. Pointer stability and slack thresholds are also checked by the [reuse driver](../reuse/src/main.rt). They are separate from the `view` and `fits` equality claim.

## 11. A mutation the checker must catch

At [e453cdc8](https://github.com/glebvmx/rattle-rnd/commit/e453cdc8f572f17fa199f67031d1892aef81597f) an isolated worktree changed only the executable constant in `strict_tail` from 12 to 11. Both models and all proofs stayed fixed. The proof build returned status 1 with one failure at [strict_tail-returns](../proofs/Lz4.antt). The failing obligation was the guarded subtraction branch.

Rattle requires the proof before publishing a runnable test program. A separate [host control](../ci/boundary_control.py) uses rustc on the executable function bodies and the very same `strict_last_match_boundary` test. It supplies checked Rust slice operations for the two Rattle chunk primitives. This experiment does not alter the Bazel rules or run a Rattle binary without its verdict. With rustc 1.99.0-nightly (d453bdd8f), the original test passed. On the mutant it exited 101. The second block yielded `Some(AAAAAAAABCDEF)` where the assertion expected `None`.

To reproduce on a configured checkout, use a disposable worktree. Run the last two commands independently since both should fail.

```sh
git worktree add --detach ../lz4-negative HEAD
mkdir -p ../lz4-negative/vendor
ln -s "$(realpath vendor/rattle)" ../lz4-negative/vendor/rattle
cd ../lz4-negative
python3 ci/boundary_control.py
sed -i 's/let distance = 12usize;/let distance = 11usize;/' src/lib.rt
git diff --stat
bazelisk build --lockfile_mode=error //ci:proofs
python3 ci/boundary_control.py
```

The experiment was discarded. As a second check in a separate model-only experiment, relaxing `Strict.allowed` to eleven while retaining the trace's twelve broke `end_iff`.

## 12. Testing the interpretation

[The native suite](../ci/src/lib.rt) tests all 238 combinations of M from 4 through 20 and L from 0 through 13. It covers all 16 terminal low nibbles for literal-only lengths 0 through 5. It also varies the input and window bounds of the paired path and reuses a dirty buffer across success, failure and success.

[check_reuse.py](../benchmark/check_reuse.py) feeds 5,811 blocks to both policies. The iterative Python decoder supplies permissive results. A known prefix provides an additional check for the largest offset. On a successful parse an independent cursor counts output positions to check the strict ending. For each policy the driver exercises all three APIs, including 19 borrowed calls per block. These include three fill patterns and windows around the slack boundary.

A further 64 seeded inputs mix repeated patterns and random data. The pinned external liblz4 compressor produces the blocks, `LZ4_decompress_safe` confirms the original bytes and the strict driver must recover them too. For arbitrary inputs, [check_binary.py](../benchmark/check_binary.py) checks the permissive CLI against the Python decoder. [check_model.py](../benchmark/check_model.py) reports differences in acceptance by liblz4 and checks bytes on shared successes. Rejection by liblz4 does not define the formal grammar.

## 13. Measuring the cost

These measurements describe the original 0.1.4 experiment. The [replacement comparison](BENCHMARKS.md) uses the same frozen inputs and compares the two implementations directly.

### Protocol

Each [input family](measurements/control.jsonl) supplies 64 MiB of raw bytes. The 18 combinations pair six families with 4 KiB, 64 KiB and 1 MiB independent blocks. Each of nine modes sees the same input on the same logical CPU. Each timed sample includes four passes. Eighteen balanced orders vary which mode runs first and which mode precedes each other mode. The driver checks every byte outside the timed region. The timed loop checks the length and accumulates a checksum of boundary bytes.

The experiment includes a second strategy. [The prepass](../benchmark/strict_perf/prepass.rt) scans the compressed structure without producing output, checks the tail and then delegates validation of distances and expansion to the permissive decoder. It is an experimental timing control outside the verified library. The public implementation performs just one pass.

For this harness, the two permissive whole-program executables from 0.1.3 and the candidate compared byte for byte equal. Their SHA-256 is `c73b27d7994367371403f2cb8398aee07f7aec3eaad1f837dc2a007fa4b60cbc`. The observed difference between these timings is a direct check on noise. It does not predict code layout in every application.

### Results

One AMD Ryzen 9 5900X logical CPU (4, SMT sibling 16), Linux 6.12.122+deb13-amd64, powersave governor and THP always. Rattle 3237c1496 ran with whole-program O3, Bazel 9.3.1 and x86-64-v3. The C control used liblz4 1.12.0, GCC 14.2.0, O3, LTO and x86-64-v3. Python 3.13.5 drove the experiment.

Each cell gives **decimal MB/s / microseconds per block**. For each block size, take the median batch-average latency in each family and then the geometric mean of those six medians. Divide the output size by that time to get throughput. These are warm, batched measurements. An individual request's tail latency is not measured.

| Decoder | 4 KiB | 64 KiB | 1 MiB | Process peak RSS range, MiB |
| --- | ---: | ---: | ---: | ---: |
| 0.1.3 decode | 3,566 / 1.149 | 3,945 / 16.613 | 4,742 / 221.144 | 74.6–142.5 |
| 0.1.4 decode | 3,522 / 1.163 | 3,899 / 16.806 | 4,715 / 222.391 | 74.6–142.5 |
| 0.1.4 decode_strict | 3,585 / 1.143 | 3,968 / 16.518 | 4,777 / 219.516 | 74.6–142.5 |
| Prepass + decode | 2,433 / 1.683 | 2,597 / 25.239 | 3,150 / 332.861 | 74.6–142.5 |
| 0.1.3 decode_into | 4,300 / 0.952 | 4,306 / 15.220 | 5,412 / 193.746 | 72.3–111.8 |
| 0.1.4 decode_into | 4,290 / 0.955 | 4,299 / 15.244 | 5,409 / 193.856 | 72.3–111.8 |
| 0.1.4 decode_strict_into | 4,351 / 0.941 | 4,337 / 15.110 | 5,461 / 192.003 | 72.3–111.9 |
| Prepass + decode_into | 2,761 / 1.483 | 2,757 / 23.774 | 3,440 / 304.811 | 72.3–111.9 |
| LZ4_decompress_safe | 4,913 / 0.834 | 4,897 / 13.383 | 6,388 / 164.158 | 74.5–113.1 |

Peak RSS includes the raw and compressed data, allocation behaviour and program pages. It cannot resolve the cost of an extra machine word. Only the two Rattle reuse modes and the prepass reuse control share the initialized-window convention. C receives a destination of size n. The owned modes include allocation and freeing the output.

For ratios, take the median of paired round ratios within each cell and then their geometric mean across all 18 cells. A paired bootstrap resamples families and rounds 10,000 times. These intervals describe this experiment. They cannot capture a systematic difference between processes.

| Comparison | Owned, estimate [95% interval] | Reuse, estimate [95% interval] |
| --- | ---: | ---: |
| Permissive throughput vs 0.1.3 | −0.99% [−1.32, −0.70] | −0.17% [−0.35, −0.01] |
| Strict time vs 0.1.4 permissive | −1.62% [−2.07, −1.18] | −1.09% [−1.28, −0.87] |
| Prepass time vs strict | +50.55% [+46.70, +54.67] | +57.90% [+54.45, +61.58] |
| Permissive throughput vs C | — | −13.43% [−16.54, −10.17] |
| Strict throughput vs C | — | −12.46% [−15.68, −9.10] |

The byte-identical permissive programs give intervals that exclude zero. That control makes it hard to attribute a one-percent difference to the algorithm. I would draw two practical conclusions. The single pass has no visible large penalty on this matrix, and scanning the compressed stream twice is costly here. The C decoder still leads.

The [protocol and commands](../benchmark/strict_perf/README.md), [raw rounds](measurements/strict.csv) and [machine and process records](measurements/strict.json) include the source snapshot, compiler and executable hashes. The timed source differs from the implementation commit only in comments, whitespace and the inclusion of the proof-only trace module for checking.

## 14. Reproducing the proofs

Use [the build instructions](DEVELOPMENT.md#building) on x86-64 Linux. Rattle is pinned to [3237c1496](https://github.com/anthropics/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56). With Bazelisk, GCC and Python installed, run these commands from the project root.

```sh
bash ci/check.sh
bazelisk build --lockfile_mode=error //ci:proofs //migration:proofs
sha256sum --strict --check delivery/proofs.sha256
bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test
bazelisk aquery --lockfile_mode=error 'deps(//ci:proofs)' > /tmp/lz4-actions.txt
grep -E '(Strict|Trace)\.antt=specs/|Lz4\.antt=proofs/' /tmp/lz4-actions.txt
python3 benchmark/strict_perf/analyze.py docs/measurements/strict.csv
```

The [proof target](../ci/check.bzl) requests the contracts, theorem and transitive checks from the library's proof provider. [specs/Lib.antt](../specs/Lib.antt) includes both new modules. The action graph shows their actual inputs. The [workflow](../.github/workflows/ci.yml) checks the source manifest and builds both drivers directly from the checkout. Historical programs play no role in these checks.

For a pinned release, pass the archive and its separately recorded SHA-256 to [check_archive.sh](../ci/check_archive.sh). This creates a disposable registry and a new consumer project, resolves the module from the archive, uses the consumer's own Rattle override, runs the tests as an external dependency and checks the three proof digests. No registry upload is involved.

```sh
bash ci/check_archive.sh rattle_lz4_block-0.1.5.tar.gz "$EXPECTED_SHA256"
```

### Traceability

Names in the third column refer to [Trace](../specs/Trace.antt), [the implementation proofs](../proofs/Lz4.antt), [Takes](../proofs/Takes.antt) and [Window](../specs/Window.antt). Implementation names are in [src/lib.rt](../src/lib.rt). Tests live in [ci/src/lib.rt](../ci/src/lib.rt) and [check_reuse.py](../benchmark/check_reuse.py).

| Specification requirement | Formal definition | AnTT theorem | Implementation | Regression test |
| --- | --- | --- | --- | --- |
| Consume a complete token stream | `Trace.Parse`, `Parser.loop` | `parse_agreement`, `takes-strict` | `next`, `decode_strict_into` | `strict_last_match_boundary` |
| Literal count and extensions | `Lz4.literal_length`, `Lz4.next_byte` | `literal_count`, `extended-overflow_add-total` | `literal_length`, `extended` | `examples`, `preview_every_second_token` |
| Little-endian distance within the prefix | `Lz4.offset_of`, `Trace.step` | `offset_of-returns`, `decode_strict_into-copy_match-end-requires` | `offset_of`, `within` | `reject_bad_second_offsets_then_reuse` |
| Match length and overlap | `Lz4.match_length`, `Lz4.copy_back` | `match_positive`, `copy_periodic_correct`, `copy_match-returns` | `match_length`, `copy_match`, `expand` | `strict_end_grid`, `periodic_lanes` |
| Literal-only ending, unused nibble, empty output | `Trace.step`, `end_of []` | `end_iff`, `strict_completeness` | `strict_tail`, terminal branch | `strict_literal_only` |
| At least five final literals after a match | `Trace.end_of`, `Strict.allowed` | `end_iff`, `strict_tail-returns-then-literals-lt5` | `strict_tail` | `strict_end_grid` |
| Last match starts at least twelve bytes from the end | `Trace.End`, `Trace.Fits` | `last_match_equation`, `strict_tail-returns` | `strict_tail`, `follow_strict` | `strict_last_match_boundary`, `strict_last_match_after_preview` |
| Same expansion on success | `Trace.Witness`, `Strict.decode` | `strict_equivalence`, `parse_erasure`, `strict_refinement`, `permissive_failure` | All three strict wrappers | `modes`, `check_reference` |
| Valid prefix after reuse | `Window.view`, `Window.fits` | `independent`, `decode_strict_into-loop-input-preserved` | `decode_strict_into`, `write_short` | `strict_window_slack_and_reuse`, `paired_input_and_output_limits` |

## 15. What must still be trusted

The trace is an interpretation of a prose document. A reviewer still has to check that interpretation. The three parsers share low-level grammar functions. A common mistake there could survive a proof of agreement. The generated inputs and differential checks help examine that risk.

The AnTT model uses lists of natural numbers. Its LZ4 interpretation is restricted to byte-valued elements, enforced at the public boundary by `&[u8]`. Extension counts have the stated 64-bit bound. The mathematical output need not fit physical memory. Completeness for the executable is conditional on the implementation contracts and returning execution, including available memory. The API has no decompression quota. Frame validity, external dictionaries, checksums and encoder choices are outside the theorem.

The trusted base includes the interpretation of Rattle contracts, AnTT's checker and primitive logic, the platform and library assumptions, and the compiler and runtime that execute the checked program. Test harnesses, the Rust control and benchmark timings are evidence about experiments. None is a premise of `strict_equivalence`.

## 16. What this changed

The first two blocks still return identical bytes under the original API. What changed is that a caller can now ask a second question about how the bytes were produced. One extra word survives each loop iteration. The proof retains a much richer account of the same execution.

An output quota would be a useful next step. It needs its own result policy. A valid block that exceeds a caller's budget is different from a block that violates the format. Keeping those cases separate would preserve the meaning of the equivalence proved here.
