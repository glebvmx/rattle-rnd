# What the proof covers

The reference answer for a block is an optional list of bytes. The implementation can modify storage beyond the logical output. The contract therefore compares a **projection** of the final state with the reference answer.

| Layer | Responsibility |
| --- | --- |
| [Parser](../specs/Parser.antt) and [block grammar](../specs/Lz4.antt) | Define the answer and malformed input cases |
| [Strict summary](../specs/Strict.antt) | Retain just the last committed match and terminal literal count |
| [Parse trace](../specs/Trace.antt) | Express the independent positional rule and prove equivalence and refinement |
| [Window lemmas](../specs/Window.antt) | Describe the logical effect of writes and overlapping matches |
| [Loop invariant](../proofs/Invariants.antt) | Relate the prefix and input remainder to the model at each step |
| [Implementation proof](../proofs/Lz4.antt) | Establish contracts for the copy paths, loop exits and API wrappers |

## From a trace to a return value

[Trace.strict_equivalence](../specs/Trace.antt) pairs `strict_soundness` and `strict_completeness`. The witness contains a complete parse with the output and a positional `End` predicate. `last_match_equation` and `end_iff` justify replacing the final position test by a length test. `parse_erasure` recovers the original parser, including failure. `strict_refinement` preserves the bytes of every success and `permissive_failure` preserves rejection. See [the derivation and its scope](STRICT_LZ4.md).

The strict implementation proof includes the return branches of `strict_tail`, both loop transitions and `follow_strict`. All three strict contracts refer to the summary model. The two policies use the same copy functions. For the independence argument below, fix one policy at a time.

## Compatibility with 0.1.4

The [migration proof](../migration/specs/Equivalence.antt) establishes two equations on every finite input list, including malformed inputs.

```antt
pub legacy_permissive_equivalence : (b : Cursor) → L.decode b ≡ P14.decode b
pub legacy_strict_equivalence : (b : Cursor) → S.decode b ≡ S14.decode b
```

The new cursor reads literal slices with a single bounds check. The old model took one byte per step. `slice_agrees` handles both a complete run and an early end. The proof then relates the two representations of a loop transition, propagates equality over the remaining input budget and proves that both finishing filters return the same optional value. This includes identical rejection and byte-for-byte equality on success. The two models can share a mistake in their interpretation of the written format.

The [Bazel target](../migration/BUILD.bazel) checks this in a test-only crate. The [developer check](../ci/check.sh) verifies the SHA-256 of the 0.1.4 source archive and injects a local repository for `//migration:proofs`. This keeps the older version out of the published dependency graph. Bazel extracts only Parser, Lz4 and Strict from the published 0.1.4 source archive into its output tree. The only edits are to the module qualifiers on import lines. The decoder target never imports the migration crate. No archived executable is run.

The runtime proof is separate. Every successful sequence consumes input. [Progress and budget independence](../proofs/Parsing.antt) let the loop invariant refer to the unread suffix. [Window.copy_periodic_correct](../specs/Window.antt) relates bytewise feedback to a periodic extension of the original dictionary. The implementation may write whole lanes while the public contracts expose only the logical prefix.

## Independence from previous contents

Let the same block run against two arbitrary initialized windows. Write r and s for the optional lengths and w and v for the final windows. The [two postconditions](../src/lib.rt) give

```text
view(r, w) = model(block) = view(s, v)
fits(r, w) and fits(s, v)
```

`view(None, w)` is absent. `view(Some(n), w)` contains the first n bytes. Different constructors cannot yield the same view. If both succeed, the lists are equal. The bound in `fits` ensures that taking n bytes really returns n bytes, so equality of lists implies equality of the returned lengths. This last step rules out accidental equality from a truncated take. See [independent](../specs/Window.antt).

The conclusion covers two returning calls. It allows different window lengths, different allocations and different tails. It says nothing about secure erasure, allocation failure, resource bounds or execution time.

## Increasing the match distance

The [`Period` invariant](../proofs/Invariants.antt) combines the existing `Tile` relation with four facts about a match starting at `start` with distance `d`. The cursor `pos` has reached `start`, `back ≤ pos`, `start + back ≤ pos + d`, and `back = m × d` for some natural `m`. The inequalities are on mathematical naturals in the proof. The implementation uses subtraction after a bounds check. Its source starts at or after `start − d` and has the same phase in the original dictionary.

At entry `m = 1`. The [seed step](../proofs/Lz4.antt) snapshots 32 bytes and uses `stripe` to commit only `min(back, 32)`. A later lane can overwrite the rest. The test `pos − (start − d) ≥ 2 × back` permits doubling. In that branch `add-mul` supplies the new witness `m + m`. Otherwise the witness stays unchanged. Doubling occurs only below 512. If the seed loop exits with bytes left to write, the displacement is at least 512.

The bulk step applies `stripe` twice in order, then advances by 64. A step begins strictly before the logical limit, so at most 63 additional bytes can be written. Each source lies in the initialized vector and both destinations fit the caller's checked 64-byte slack. The final `finish` projects the extended tile to exactly the match length. The six public contracts, the two model definitions and the migration theorem are unchanged. The theorem concerns logical bytes and bounds. Allocation behavior is checked separately in the [performance study](performance.md).

## Checking a release

The [workflow](../.github/workflows/ci.yml) checks the [source inventory](../delivery/inputs.sha256) and requires [verification on the stand](../ci/stand/README.md) for the exact commit. The operator uses a pre-provisioned checkout of [glebvmx/rattle](https://github.com/glebvmx/rattle/tree/3237c1496bb7566637d2bacf51c67d8c984d4e56) and its pinned compiler A.

The [proof rule](../ci/check.bzl) requests contracts, theorem checks and typing through the proof provider. The 0.1.6 release keeps its [historical proof hashes](../delivery/proofs.sha256). A different compiler build ID affects the serialized AnTT interfaces and dependency records. The current stand requires [all three A hashes](../ci/stand/proofs.sha256) and checks the original input and proof manifest digests. The pinned [Bazel rule](https://github.com/glebvmx/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/bazel/rules.bzl#L243-L246) omits the axiom list for targets with no declared axioms. The three executable checks reject any nonempty list. There is no fallback between toolchains.

The proof is relative to the model and the Rattle and AnTT toolchain. Neither Python tests nor the test driver are proof premises. Differential tests against liblz4 probe the model. Some malformed inputs can be classified differently by other decoders. This research code has no security audit.

## Regression tests

`bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test` runs [native Rattle tests](../ci/src/lib.rt) linked to the checkout's `//:lz4`. They compare decoded bytes with bytewise copies for all 256 second tokens at four positions, reject invalid offsets, reuse a window after failure and exercise the input and output limits. The test crate is separate from the library. Its assertions supplement the AnTT proof.

With the [toolchain](DEVELOPMENT.md#building), GCC, curl, Python 3 and Go 1.22 or newer installed, run `bash ci/check.sh` from the repository root. The [input check](../ci/check_inputs.sh) compares the files on disk with the manifest, including a full checkout copied without its Git index. It rejects missing, changed and extra source files. The driver check uses Bazel to build `decompress` and `reuse` against the current library. It downloads the [pinned liblz4 sources](../benchmark/build.sh), checks their SHA-256 digests and compiles both local C drivers in temporary storage. The [model](../benchmark/check_model.py) and [decoder](../benchmark/check_binary.py) checks compare their results with liblz4.

The [Go test](../benchmark/verify016/verify_test.go) checks deterministic mutations, truncated blocks and independent byte-at-a-time decoding under both policies. Generated conforming blocks also pass through `LZ4_decompress_safe`. The native overlap test reads a freshly generated period in a second, shorter match and tries windows with 63, 64 and 65 extra bytes. It verifies an untouched canary after the allowed slack and checks the buffer identity when enough room was supplied.

[check_reuse.py](../benchmark/check_reuse.py) checks a bank of 5,811 blocks with 110,409 borrowed calls per policy, plus 85 CLI checks and 64 additional strict round trips on liblz4 output. It tests different initial lengths, fill bytes, reuse after failure, overlaps, extensions and the maximum offset. The paired cases cover every second token at four positions, invalid distances, fallback and both bounds. The Python decoder supplies all 5,811 answers. The maximum-offset example also checks against a known prefix and copy.

The ten native tests include a long period followed by a short match, the 238 combinations of M = 4…20 and L = 0…13, all low nibbles for zero through five literals, the last committed match on both preview paths and a success/failure/success cycle at 63, 64 and 65 bytes of slack. The `periodic_lanes` test checks 845 distance/length pairs with a nonuniform dictionary, including 32-byte transitions and 255-byte extensions.

For historical comparison only, run `bash ci/check_v010.sh /path/to/rattle-rnd-v0.1.0-linux-x86_64.tar.xz`. It verifies the supplied archive and internal checksums before exercising the permissive drivers. The default workflow neither downloads nor executes these historical binaries.

## Negative controls for the replacement

In an isolated tree on the Ryzen host, the unmodified proof build and
both host assertions passed. Each experiment changed one expression in
`src/lib.rt` while leaving the specifications, proofs and tests fixed.

| Mutation | AnTT check | Host assertion |
| --- | --- | --- |
| `strict_tail` uses 11 instead of 12 | `strict_tail-returns` failed | `strict_last_match_boundary` failed on the late match |
| `lane` loads from `pos` instead of `pos - back` | `lane-returns` failed | `periodic_lanes` failed on the nonuniform dictionary |

Both proof builds exited 1. For the second mutation the tactic exhausted
its split budget, which by itself gives no counterexample. The failing
runtime assertion independently demonstrates the wrong result. Both
host test runs exited 101 with rustc 1.99.0-nightly (d453bdd8f). After
restoring the original source, both proof targets passed and the three
library artifact hashes matched again.

To repeat, follow the [isolated worktree procedure](STRICT_LZ4.md#11-a-mutation-the-checker-must-catch).
Use a fresh copy for each row. For the second row replace
`copy_chunk_at(buf, pos - back)` with `copy_chunk_at(buf, pos)` and run
`python3 ci/boundary_control.py periodic_lanes` both before and after
the edit. The host control supplies the two Rattle slice primitives in
Rust. It does not bypass the proof requirement on the Rattle executable.
