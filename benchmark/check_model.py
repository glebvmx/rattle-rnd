#!/usr/bin/env python3
"""Compare the independent Python oracle with the pinned liblz4.

Two checks:
  * well-formed: liblz4 compresses, the model decodes back to the same bytes.
  * malformed: compare bytes on mutual success and report policy differences.
"""
import os, random, subprocess, sys, tempfile
from model import decode

HERE = os.path.dirname(os.path.abspath(__file__))

def run_model_check(rounds: int, tmp) -> int:
    random.seed(7)
    def gen(kind, n):
        if kind == 'random':
            return bytes(random.randrange(256) for _ in range(n))
        if kind == 'repeat':
            unit = bytes(random.randrange(256) for _ in range(random.randrange(1, 40)))
            return (unit * (n // len(unit) + 1))[:n]
        words = [b'lorem', b'ipsum', b'dolor', b'sit', b'amet', b'a', b'']
        out = bytearray()
        while len(out) < n: out += random.choice(words) + b' '
        return bytes(out[:n])
    ok = fail = 0
    for _ in range(rounds):
        kind = random.choice(['random', 'repeat', 'text'])
        data = gen(kind, random.randrange(1, 6000))
        open(f'{tmp}/in.bin', 'wb').write(data)
        r = subprocess.run([f'{HERE}/lz4_ref', f'{tmp}/in.bin', f'{tmp}/in.lz4', '1'], capture_output=True)
        if r.returncode != 0:
            fail += 1; continue
        got = decode(open(f'{tmp}/in.lz4', 'rb').read())
        if got == data: ok += 1
        else: fail += 1
    print(f'well-formed: ok {ok}, fail {fail}')
    return fail

def run_fuzz_check(rounds: int, tmp) -> int:
    random.seed(11)
    agree = policies = failures = 0
    for _ in range(rounds):
        block = [random.randrange(256) for _ in range(random.randrange(0, 30))]
        if block and random.random() < 0.5:
            block[0] = random.choice([0x00, 0x10, 0x20, 0x30, 0x40, 0xF0, 0x0F, 0x1F])
        open(f'{tmp}/fz.bin', 'wb').write(bytes(block))
        c = subprocess.run([f'{HERE}/lz4_safe_check', f'{tmp}/fz.bin'], capture_output=True, text=True, check=True).stdout.strip()
        m = decode(block)
        if c != 'REJECT' and not c.startswith('ACCEPT '):
            raise ValueError(c)
        if (c == 'REJECT') != (m is None):
            policies += 1
        elif m is not None and c != f'ACCEPT {len(m)} {m.hex()}'.rstrip():
            failures += 1
        else:
            agree += 1
    print(f'fuzz: agree {agree}, policy differences {policies}, byte mismatches {failures}')
    return failures

if __name__ == '__main__':
    rounds = int(sys.argv[1]) if len(sys.argv) > 1 else 60
    with tempfile.TemporaryDirectory() as tmp:
        bad = run_model_check(rounds, tmp) + run_fuzz_check(rounds * 5, tmp)
    sys.exit(1 if bad else 0)
