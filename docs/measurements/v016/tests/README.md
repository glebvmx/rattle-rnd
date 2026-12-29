# Functional checks on experimental decoders

Each experiment used the [decoder sources](../variants/README.md) identified in its `reservation`, together with the native cases and Go harness identified in its `inputs.sha256`. The recorded source commit identifies the library. The test additions were supplied separately. All runs used Bazel 9.3.1, the project’s pinned Rattle compiler and Go 1.25.5.

| Variant | Native tests | Blocks per policy | Strict accepts | Normal only | Both reject | Compared with liblz4 |
|---|---:|---:|---:|---:|---:|---:|
| [A](0.1.6-exp.A/) | 10/10 | 100,541 | 39,288 | 88 | 61,165 | 20,529 |
| [K](0.1.6-exp.K/) | 10/10 | 100,541 | 39,288 | 88 | 61,165 | 20,529 |
| [N](0.1.6-exp.N/) | 10/10 | 101,675 | 40,296 | 88 | 61,291 | 21,537 |

The [Go harness](../../../../benchmark/verify016/verify_test.go) uses seed 1601 for 100,000 deterministic cases, including generated valid blocks, mutations, truncations, splices and random bytes. Another 529 blocks cover offsets from 1 to 65,535 and outputs up to 1 MiB. Twelve fixed cases exercise malformed input and policy boundaries.

N adds 1,134 boundary cases after the same random sequence. For each offset from 2 through 127, six lengths bracket the transition from seeding to bulk copying and the end of the first 64-byte iteration. The next three blocks are valid, invalid, then valid again. The middle block contains a zero offset after a long match. The driver reuses one shared window within each batch of up to 128 blocks.

Every block goes through the [reuse driver](../../../../reuse/src/main.rt) once per policy. It exercises all three API forms within each policy. A byte-at-a-time model supplies the expected output or rejection. For generated conforming blocks, the harness also checks the model’s output byte for byte against the pinned `LZ4_decompress_safe` driver. Other decoders can classify malformed inputs differently. The count in the last column is a subset of the blocks tested.

## Reproduction

Use a clean experimental tree with the [pinned toolchain](../../../DEVELOPMENT.md#building) and the test inputs listed in the selected directory. For A and K, the harness predates the additional period-boundary cases. Recover it in a disposable copy of the study checkout with this patch before running the tests.

```sh
git apply --unidiff-zero docs/measurements/v016/tests/verify-A-K.patch
echo '9f2be72420e1d97e7ba56376f6886042ec50a392db8127d8ede22259a5c3656a  benchmark/verify016/verify_test.go' | sha256sum -c -
```

With the C checker available at `benchmark/lz4_safe_check` from [the pinned C sources](../../../../benchmark/build.sh), run these commands from the repository root.

```sh
bazelisk build --lockfile_mode=error //reuse:reuse
bazelisk test --lockfile_mode=error --test_output=errors //ci:decode_test
(cd benchmark/verify016 && go test -count=1 -v -cases 100000 -seed 1601)
```

Each directory contains the test list, native and Go logs, and a short extract of both Bazel logs in `bazel.txt`. The `outputs.sha256` manifest also identifies the original executables and full build logs kept on the measurement host. The source archive includes only text. The elapsed times in the logs measure the test runs. See the paired study for decoder throughput.
