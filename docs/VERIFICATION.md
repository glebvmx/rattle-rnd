# What the proof covers

The reference answer for a block is an optional list of bytes. The implementation can modify storage beyond the logical output. The contract therefore compares a **projection** of the final state with the reference answer.

| Layer | Responsibility |
| --- | --- |
| [Parser](../specs/Parser.antt) and [block grammar](../specs/Lz4.antt) | Define the answer and malformed input cases |
| [Window lemmas](../specs/Window.antt) | Describe the logical effect of writes and overlapping matches |
| [Loop invariant](../proofs/Invariants.antt) | Relate the prefix and input remainder to the model at each step |
| [Implementation proof](../proofs/Lz4.antt) | Establish contracts for the copy paths, loop exits and API wrappers |

## Independence from previous contents

Let the same block run against two arbitrary initialized windows. Write r and s for the optional lengths and w and v for the final windows. The [two postconditions](../src/lib.rt#L328) give

```text
view(r, w) = model(block) = view(s, v)
fits(r, w) and fits(s, v)
```

`view(None, w)` is absent. `view(Some(n), w)` contains the first n bytes. Different constructors cannot yield the same view. If both succeed, the lists are equal. The bound in `fits` ensures that taking n bytes really returns n bytes, so equality of lists implies equality of the returned lengths. This last step rules out accidental equality from a truncated take. See [independent](../specs/Window.antt#L236).

The conclusion covers two returning calls. It allows different window lengths, different allocations and different tails. It says nothing about secure erasure, allocation failure, resource bounds or execution time.

## Checking a release

The v0.1.0 programs are the existing r1 verdict outputs. The release contains no new compiler build. [Input hashes](../delivery/inputs.sha256) cover crate sources, declarations, specs, proofs and C reference inputs. [Archive hashes](../delivery/SHA256SUMS) identify the tested bytes.

The [workflow](../.github/workflows/ci.yml) restores the pinned compiler and source revision. The [proof rule](../ci/check.bzl) requests the library's contracts, theorem checks and typing through Rattle's proof provider. CI compares [three outputs](../delivery/proofs.sha256) to the previously verified artifacts. The two driver trials check source obligations without linking executables. A trial alone cannot establish a verdict. The binding to the distributed programs depends on the original build and reviewed SHA-256 pins.

The proof is relative to the model and the Rattle and AnTT toolchain. Neither Python tests nor the test driver are proof premises. Differential tests against liblz4 probe the model. Some malformed inputs can be classified differently by other decoders. This research code has no security audit.

## Regression tests

Run `bash ci/check.sh` from a clean checkout to check the source digests, download the v0.1.0 programs and exercise them. [check_reuse.py](../benchmark/check_reuse.py) covers 4,778 blocks, 90,782 calls of the borrowed API and 85 CLI checks. It tests different initial lengths, fill bytes, reuse after failure, overlaps, extensions and the maximum offset. The model supplies 4,777 answers. The maximum-offset example uses a known prefix and copy.
