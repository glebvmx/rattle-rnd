#!/usr/bin/env python3
"""Checks the built decompress binary against liblz4.

Two checks:
  * well-formed: liblz4 compresses random input, the binary decodes it back to the same bytes.
  * malformed: on random bytes, check the permissive result against the Python oracle.
"""
import os, random, subprocess, sys, tempfile
from model import decode

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
BINARY = os.environ.get('DECOMPRESS') or os.path.join(ROOT, 'bazel-bin', 'decompress', 'decompress')
LZ4_REF = os.path.join(HERE, 'lz4_ref')

def gen(rnd, kind, n):
    if kind == 'random':
        return bytes(rnd.randrange(256) for _ in range(n))
    if kind == 'repeat':
        unit = bytes(rnd.randrange(256) for _ in range(rnd.randrange(1, 40)))
        return (unit * (n // len(unit) + 1))[:n]
    words = [b'lorem', b'ipsum', b'dolor', b'sit', b'amet', b'a', b'']
    out = bytearray()
    while len(out) < n:
        out += rnd.choice(words) + b' '
    return bytes(out[:n])

def decode_with_binary(block_path, out_path):
    if os.path.exists(out_path):
        os.remove(out_path)
    r = subprocess.run([BINARY, block_path, out_path], capture_output=True)
    if r.returncode == 0 and os.path.exists(out_path):
        with open(out_path, 'rb') as f:
            return True, f.read()
    if r.returncode != 2 or os.path.exists(out_path):
        raise AssertionError((r.returncode, r.stderr))
    return False, None

def check_well_formed(rounds, tmp):
    rnd = random.Random(7)
    ok = fail = 0
    for i in range(rounds):
        kind = rnd.choice(['random', 'repeat', 'text'])
        size = rnd.randrange(1, 6000) if i % 4 else rnd.randrange(100000, 400000)
        data = gen(rnd, kind, size)
        in_path = os.path.join(tmp, 'in.bin')
        lz4_path = os.path.join(tmp, 'in.lz4')
        out_path = os.path.join(tmp, 'out.bin')
        with open(in_path, 'wb') as f:
            f.write(data)
        r = subprocess.run([LZ4_REF, in_path, lz4_path, '1'], capture_output=True)
        accepted, got = decode_with_binary(lz4_path, out_path) if r.returncode == 0 else (False, None)
        if accepted and got == data:
            ok += 1
        else:
            fail += 1
            print(f'  fail: {kind}, {len(data)} bytes: accepted {accepted}')
    print(f'well-formed through the binary: ok {ok}, fail {fail}')
    return fail

def check_malformed(rounds, tmp):
    rnd = random.Random(11)
    agree = disagree = 0
    for _ in range(rounds):
        block = [rnd.randrange(256) for _ in range(rnd.randrange(0, 30))]
        if block and rnd.random() < 0.5:
            block[0] = rnd.choice([0x00, 0x10, 0x20, 0x30, 0x40, 0xF0, 0x0F, 0x1F])
        fz_path = os.path.join(tmp, 'fz.bin')
        out_path = os.path.join(tmp, 'fz.out')
        with open(fz_path, 'wb') as f:
            f.write(bytes(block))
        expected = decode(block)
        accepted, got = decode_with_binary(fz_path, out_path)
        if (accepted, got) == (expected is not None, expected):
            agree += 1
        else:
            disagree += 1
            print(f'  disagree: input {bytes(block).hex()}, expected {expected}, got {got}')
    print(f'malformed fuzz through the binary: agree {agree}, disagree {disagree}')
    return disagree

if __name__ == '__main__':
    for tool in (BINARY, LZ4_REF):
        if not os.access(tool, os.X_OK):
            sys.exit(f'error: no executable at {tool}')
    rounds = int(sys.argv[1]) if len(sys.argv) > 1 else 40
    with tempfile.TemporaryDirectory(prefix='lz4bin-') as tmp:
        bad = check_well_formed(rounds, tmp) + check_malformed(rounds * 3, tmp)
    sys.exit(1 if bad else 0)
