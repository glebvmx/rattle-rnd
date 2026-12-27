#!/usr/bin/env python3
"""Check all three APIs on the same blocks, including reuse after an error."""
import os
from pathlib import Path
from random import Random
import subprocess
import sys
from tempfile import TemporaryDirectory

from model import decode


ROOT = Path(__file__).resolve().parents[1]
REUSE = Path(os.environ.get("REUSE") or ROOT / "bazel-bin/reuse/reuse").resolve()
DECOMPRESS = Path(os.environ.get("DECOMPRESS") or ROOT / "bazel-bin/decompress/decompress").resolve()


def extra(n):
    return b"" if n < 0 else b"\xff" * (n // 255) + bytes([n % 255])


def sequence(literals, length=4, offset=None):
    n = len(literals)
    token = 16 * min(n, 15) + min(length - 4, 15)
    block = bytes([token]) + extra(n - 15) + literals
    if offset is not None:
        block += offset.to_bytes(2, "little") + extra(length - 19)
    return block


def examples(rng):
    # Keep this order. In one window, decode a long block, an empty result,
    # a block that fails after writing literals, a short block and the long one again.
    large = sequence(b"abcdef", 1024, 6) + sequence(b"marker")
    blocks = [
        large, b"\0", b"\x10x\0\0", sequence(b"A"), large, b"", b"\xff", b"\xf0\xff",
        b"\x20x", b"\x10x\x01", b"\x10x\x02\x00\x00", b"\x1fx\x01\x00\xff",
        sequence(b"A", 4, 1), sequence(b"ab", 17, 2) + sequence(b"", 64, 1) + sequence(b"last"),
    ]
    for d in (1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 255, 270):
        literals = rng.randbytes(d)
        blocks.append(sequence(literals))
        for n in (4, 7, 8, 15, 16, 17, 18, 19, 20, 31, 32, 33, 63, 64, 65, 127, 128, 129, 273, 274, 275, 529):
            blocks.append(sequence(literals, n, d) + sequence(b"tail!"))
    for n in (0, 1, 14, 15, 16, 269, 270, 271, 524, 525):
        block = sequence(rng.randbytes(n))
        blocks.extend([block, block[:-1]])
    return blocks


def paired_sequences():
    # Start from an 80-byte dictionary. The long literal run forces the
    # first sequence through the general parser.
    prefix = sequence(bytes(range(64)), 16, 64)
    tail = sequence(b"!" * 85)
    for literals in (b"", b"a" * 14):
        for length in (18, 19):
            # The second token is 3, 4, 17 or 18 bytes past the first.
            first = sequence(literals, length, 64)
            for token in range(256):
                n = token >> 4
                second = sequence(b"b" * n, 4 + (token & 15), length + n)
                yield prefix + first + second + tail

    # The second offset may reach the start of the 112-byte prefix.
    # Overlap and a long extension require fallback. Zero and 113 fail.
    first = sequence(b"", 32, 64)
    for length, offset in ((32, 32), (32, 112), (32, 31), (33, 64), (32, 0), (32, 113)):
        yield prefix + first + sequence(b"", length, offset) + tail

    # Exactly 35, 36 and 37 bytes left. Each suffix produces 92 bytes,
    # so the driver's n+63/64/65 windows leave 155/156/157 bytes free.
    for n in (9, 10, 11):
        yield (prefix + sequence(b"x" * 14, 32, 64) + sequence(b"", 31, 32)
               + sequence(b"", 15 - n, 8) + sequence(b"y" * n))


def check_cli(src, out, expected):
    for args in ([], ["0"], ["1"], ["4096"], ["bad"]):
        out.unlink(missing_ok=True)
        p = subprocess.run([DECOMPRESS, src, out, *args], capture_output=True)
        got = out.read_bytes() if out.exists() else None
        want = (2, None) if expected is None or args == ["bad"] else (0, expected)
        if (p.returncode, got) != want:
            raise AssertionError((src.name, args, p.returncode, p.stderr))


def main():
    sys.setrecursionlimit(5000)
    rng = Random(71221)
    blocks = examples(rng)
    targeted = len(blocks)
    blocks.extend(bytes([i]) for i in range(256))
    blocks.extend(rng.randbytes(rng.randrange(65)) for _ in range(4096))

    blocks.extend(paired_sequences())

    # The maximum offset needs a longer prefix than the recursive model handles.
    prefix = rng.randbytes(65535)
    blocks.append(sequence(prefix, 65, 65535) + sequence(b"tail!"))
    cli = 0
    with TemporaryDirectory() as tmp:
        folder = Path(tmp)
        # Use short relative paths and bound the argument list for each process.
        for start in range(0, len(blocks), 128):
            cmd = [REUSE, "check"]
            for i, block in enumerate(blocks[start:start + 128], start):
                src, ref = folder / f"{i}.in", folder / f"{i}.ref"
                src.write_bytes(block)
                if i == len(blocks) - 1:
                    expected = prefix + prefix[:65] + b"tail!"
                else:
                    result = decode(list(block))
                    expected = None if result is None else bytes(result)
                if expected is not None:
                    ref.write_bytes(expected)
                cmd.extend([src.name, ref.name if expected is not None else "-"])
                if i < 14 or i in (targeted - 1, targeted, targeted + 255):
                    check_cli(src, folder / "out", expected)
                    cli += 5
            subprocess.run(cmd, cwd=folder, check=True)
    print(f"Passed {len(blocks)} blocks and {cli} CLI checks")


if __name__ == "__main__":
    main()
