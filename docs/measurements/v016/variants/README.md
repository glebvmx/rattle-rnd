# LZ4 experimental source trees

Each patch applies **independently** to [rattle-rnd v0.1.5](https://github.com/glebvmx/rattle-rnd/commit/5fdfae7de9def70c0ff9131015d52b8feb4e4057). It includes the complete changes under `src/`, `specs/` and `proofs/` for one experimental runner. The comparison column explains what changed between designs. Apply only the patch in the first column to a clean baseline, even when comparing two later designs.

| Patch | Comparison | Experiment |
|---|---|---|
| [A](A.patch) | v0.1.5 | For matches of at least 256 bytes at distances 2–511, grow the initialized period until the effective distance reaches at least 512 bytes or the match ends. Continue with two ordered 32-byte lanes. |
| [B3](B3.patch) | A | Use four ordered lanes while more than 64 bytes remain after seeding. Keep the two-lane finish. |
| [C](C.patch) | A | Move the distance-one fill into the inline copy dispatch. |
| [D](D.patch) | A | Extend the paired parser's guarded independent-match probe from 32 to 64 bytes, allowing a second lane and reserving 220 bytes of output space. |
| [E](E.patch) | A | Increase the short-literal fallback snapshot from 16 to 32 bytes when the input has enough room. |
| [Fgit](Fgit.patch) | A | Bound all lane accesses in the widened match path by the match end and finish byte by byte. |
| [G](G.patch) | A | Route distances below 512 through the out-of-line expansion helper. Check the match length there after the distance-one case. |
| [H](H.patch) | G | Reduce the expansion dispatch threshold from 512 to 128 bytes. |
| [I](I.patch) | H | Keep the exact literal-copy helper `put` out of line. |
| [J](J.patch) | H | Use B3's four-lane bulk loop under H's dispatch. |
| [K](K.patch) | H | Route distances below 64 to expansion and inline `widen` inside that helper. |
| [L](L.patch) | J | Combine J's four-lane loop with K's threshold and inlining. |
| [M](M.patch) | H | Route distances below 64 to expansion and target 128 bytes of initialized history before streaming. Keep `widen` out of line. |
| [N](N.patch) | K | Raise K's dispatch threshold to 128 bytes while retaining the inline `widen` and the 512-byte seeding target. |

B and B2 stopped at the AnTT theorem check. Neither produced a runner or timing samples. B3 completed the four-lane experiment with the lane positions expressed as successive 32-byte advances. To determine which binaries actually ran in a particular pair, check `runner_a_sha256` and `runner_b_sha256` in its raw CSV.

## Identity

The five fields are the experiment ID, source commit, patch SHA-256, source-manifest SHA-256 and Blood-compatible Rattle runner SHA-256. Each source manifest covers **every** file in the three directories. The runner digest identifies the original complete benchmark executable, including the adapter. The [reproduction guide](../../../../benchmark/study016/REPRODUCE.md) pins the three adapter inputs, Rattle compiler and harness. The [independent holdout](../../../../benchmark/study016/cmd/holdout/README.md) uses separate drivers with their own hashes.

```text
A fc79946b98ea36ea9c5947a6c18afe7b7ea63d3c 7e3eccb1088f3a9bf3e9399e37e46eaa8d456bf7094e765745e7eaf103eaf7c4 676338f32939f7cf5c62d2eb44439191e9c1b14ccebec7432d0e6d674b4d1513 d2c4dfe075cef27dba4555c33823003a983a7d9869385ea9ad3190ca2be4146b
B3 6312026f87af9bbca2715fc098d11e61c3e9582e cdf63d2fb433af83284f4ebb686e20c53ec80e56c3c4afe7c745d0c3468dbeaf 10fe13fca398e60c22058ed00c4b9c63d749f2017cec64f0a45b701586938adc 92d3466ecb1789ec90a7f1b00b4e8c44245666595526a0d7f5c8e4a7f1f4035e
C 544e9ad2797c4a2771f583e5164d33a657bbecd7 a392f61b5231f39324b102e1ff2800d837846876aea971f2159d23766e9d6282 bcfd0c223f301b5cd8662b4bae2c7129dff565ffb00731e8bffc84feac31e4e5 ee49b56e62cea9c4c5d775a072e8b285578a122e51f32ce07182efe62beae089
D a650061fc19e40dd9ca20057113e9f0768754d7f fcbdad83b639d413760cd0cbd714d5596abb41441c00cb8f54be0241be584048 5d6f45ac69ea18e54f1c60b53b842b4baf1c9f11e162f56c4112d42445d8f973 8fbd219ef45f08472c6dcd9510048218e1a34b0ef451e231be1981ffd0a4e0e4
E 147d4aee12363d4687e62c1a22c20ec8fe48465b 7c97b190ec1c7dc21032215837d4253883d5a89d8d7ecb90466e6ea19577d463 4ea0fef555ef61598b66b45005c299e0c7ebc8c7fa2777f7138c2798ca1cdf94 c780d2a26f136980c4ec6e15e1b9486f10d6f8044032c13aa3d35b5125701709
Fgit 6f74f2e7da50c1b34f2da63a7a53401723032a25 fe04306cf34a901d79e110978bc34043b1cf3071ec810fa0b140ac8c67cf8bfc 2b6f5f1aa02dc4d0c0a8a5b565c54aeb6273936945b2145bb40661c9e2225c32 238943195ffaa84f12017c46c641db173a8f7150b65dd8a4284e226fd06299b0
G 23043d6bb3b9f046cd513c3e4619baf5a45cfd1b 56c2298e66ebb4a19334cfc2b4f167b27c6fa796b946dc1e152daa00004f6239 aac595e206c69f441fce20e8359196ce275eb3ed92a316686234f68eb54888f0 6b9e8cada1580dd3d5da0a8214f3c8f6ad017812969df60796a922dd43f54962
H ce4875fb20603e2c5bae7d9b4f9a539324afc4b8 e481d95c327ed9466468f838c993007add77360d2045d8ed1471f8445d255641 cfe8a891d73f915246401438fa5447f35fe90b48d44ab027dbba335053b3eef4 86a330b678591f7578de8bfb6e46e97824584be7e5aa3d8d69afbe357b31b397
I 4836e85c50e41ac8ac62f46bad4326e8e27bf96e 1aaabe549487624245c04ec104e66283314a6e47126ddc700c4971cc8949164c b3779238c67d11b93db03cb34fae7b8f190c91c70edc24d7edba6580a57c8b14 f064b4bc5f2a1958287f800a5c6b4e0d205bab50bb5c98608e174ac253e988fb
J cf70c1565d3ba6f5a0375f4808477b3e0a603145 2cc337c39a38984107c9e29ab8b384193aabb9e9778b7544e0e112e98228389a edb168b995e208b3cdca48703e974386fbe73a6a8720e7fa4ec355e977bfb541 39bb7e1609a2c901cf6b25cba1472e48ecf76cea7470f186a07ec8987725a459
K 75e2bd399188a24579afb2ce33fd56b5a59c2ba7 7e78909b70a465d3dd2f1b0ff17a2c7d9eb382d20d2ea48a16d7902fb60e6218 0125441ecf547418dc96b2fbde2ee0b3e5a3bcf3503b76c5cbb4a4d7cb62b9a4 c2a0057251a2270cc644630f58629de488560cb161ad1b0e6eac21a1db9aadf6
L b53e5f3884e98e81fcdc357e6f0b8875975f10f3 71d45481e332ba4c430689788c930e2d3c5e5517446390df94140616c61aa4b9 845f243e7c26aecce22e2cd2d2935e28fff37cff8035df5d4c03bf9fbb155686 608912a624d113fe17c79e543bb9f07cc266536c8dc13f1c88c9c56275080144
M 906c6e892993f6eeccd9231c1740a4c5e313dc0f ff1ca0637b419878c4d4f05a57a931a14a11b3ecb7e747bcbc55e90ecd4f37c2 d503a521e5143287695a403c7d69cfafa723cbcf1fbde4463ba29e246cd3540b f235767b139cd4d351d7566d3a888ecd264174414cc02f85e89b91c9fbdd1def
N 3afec458fbd4d0c56dc0ae349d519229c2652a7a 34106224c2e7bd1ee456ca4be558d8e87b49a490b0620056ce46b4a9d80846d9 f90cae032d043b468f4699c4c4ff5d97cad49d44ecee37eab88d87cc77e5916b ea1e01a58c0b198ccf774db14f032d868d57fd394c4de1ea62b147b7ab680c0b
```

The experiment commits identify the capture history. Reconstructing the files requires only the baseline commit and these patches. For each variant the patched files were compared byte for byte with its experimental commit, and the recorded build-input digests were checked. Each original runner also matched its recorded output digest. The patches preserve source evidence. They do not provide the original binaries.

## Reconstruct and verify

Run from the repository root with Bash, Git and GNU coreutils. Choose the ID you need. A temporary directory outside the checkout keeps the working tree and index untouched.

```bash
set -euo pipefail
export LC_ALL=C
variant=N
base=5fdfae7de9def70c0ff9131015d52b8feb4e4057
dir="$PWD/docs/measurements/v016/variants"
read -r id commit patch_sha source_sha runner_sha < <(
  awk -v id="$variant" '$1 == id && NF == 5 {print}' "$dir/README.md"
)
test "$id" = "$variant"
printf '%s  %s\n' "$patch_sha" "$dir/$id.patch" | sha256sum --check --strict
scratch=$(mktemp -d)
mkdir "$scratch/tree"
git archive "$base" | tar -xf - -C "$scratch/tree"
(
  cd "$scratch/tree"
  git apply --check "$dir/$id.patch"
  git apply "$dir/$id.patch"
  find proofs specs src -type f -print0 | sort -z | xargs -0 sha256sum >../source.sha256
  printf '%s  %s\n' "$source_sha" ../source.sha256 | sha256sum --check --strict
)
printf '%s %s\n' "$commit" "$scratch/tree"
```

The baseline's packaging metadata remains unchanged. Use the reconstructed tree to inspect the experimental code and proofs. To replay the original experiment, set `RUNNER` to the retained executable and check it before measurement.

```bash
printf '%s  %s\n' "$runner_sha" "$RUNNER" | sha256sum --check --strict
```

A checkout that also contains the experiment commit can regenerate the same patch. The final filter removes the lone context marker on empty lines.

```bash
git diff --no-ext-diff --no-color --no-renames --full-index "$base" "$commit" -- src proofs specs |
  sed 's/^ $//' | cmp - "$dir/$id.patch"
```
