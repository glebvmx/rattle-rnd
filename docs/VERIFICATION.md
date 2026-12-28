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

## Independence from previous contents

Let the same block run against two arbitrary initialized windows. Write r and s for the optional lengths and w and v for the final windows. The [two postconditions](../src/lib.rt#L420) give

```text
view(r, w) = model(block) = view(s, v)
fits(r, w) and fits(s, v)
```

`view(None, w)` is absent. `view(Some(n), w)` contains the first n bytes. Different constructors cannot yield the same view. If both succeed, the lists are equal. The bound in `fits` ensures that taking n bytes really returns n bytes, so equality of lists implies equality of the returned lengths. This last step rules out accidental equality from a truncated take. See [independent](../specs/Window.antt#L236).

The conclusion covers two returning calls. It allows different window lengths, different allocations and different tails. It says nothing about secure erasure, allocation failure, resource bounds or execution time.

## Checking a release

The [workflow](../.github/workflows/ci.yml) restores the pinned Rattle compiler and matching toolchain sources. [Input hashes](../delivery/inputs.sha256) cover crate sources, declarations, specs, proofs and C reference inputs.

The [proof rule](../ci/check.bzl) requests the library's contracts, theorem checks and typing through Rattle's proof provider. CI compares [three output digests](../delivery/proofs.sha256) with the verified values.

The proof is relative to the model and the Rattle and AnTT toolchain. Neither Python tests nor the test driver are proof premises. Differential tests against liblz4 probe the model. Some malformed inputs can be classified differently by other decoders. This research code has no security audit.

## Regression tests

`bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test` runs [native Rattle tests](../ci/src/lib.rt) linked to the checkout's `//:lz4`. They compare decoded bytes with bytewise copies for all 256 second tokens at four positions, reject invalid offsets, reuse a window after failure and exercise the input and output limits. The test crate is separate from the library. Its assertions supplement the AnTT proof.

With the [toolchain](DEVELOPMENT.md#building), GCC and Python 3 installed, run `bash ci/check.sh` from the repository root. The [input check](../ci/check_inputs.sh) compares the files on disk with the manifest, including in an extracted release with no Git index. It rejects missing, changed and extra source files. The driver check uses Bazel to build `decompress` and `reuse` against the current library. It compiles the checked-in liblz4 reference programs in a temporary directory. The [model](../benchmark/check_model.py) and [decoder](../benchmark/check_binary.py) checks compare their results with liblz4.

[check_reuse.py](../benchmark/check_reuse.py) checks a bank of 5,811 blocks with 110,409 borrowed calls per policy, plus 85 CLI checks and 64 additional strict round trips on liblz4 output. It tests different initial lengths, fill bytes, reuse after failure, overlaps, extensions and the maximum offset. The paired cases cover every second token at four positions, invalid distances, fallback and both bounds. The model supplies 5,810 answers. The maximum-offset example uses a known prefix and copy.

The eight native tests include the 238 combinations of M = 4…20 and L = 0…13, all low nibbles for zero through five literals, the last committed match on both preview paths and a success/failure/success cycle at 63, 64 and 65 bytes of slack.

For historical comparison only, run `bash ci/check_v010.sh /path/to/rattle-rnd-v0.1.0-linux-x86_64.tar.xz`. It verifies the supplied archive and internal checksums before exercising the permissive drivers. The default workflow neither downloads nor executes these historical binaries.
