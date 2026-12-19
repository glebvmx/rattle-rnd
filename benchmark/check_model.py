#!/usr/bin/env python3
"""Checks the model of specs/Lz4.antt (transcribed in model.py) against liblz4.

Two checks:
  * well-formed: liblz4 compresses, the model decodes back to the same bytes.
  * malformed: on random bytes the model accepts exactly what LZ4_decompress_safe accepts.
"""
import os, random, subprocess, sys
sys.setrecursionlimit(200000)
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from model import decode

HERE = os.path.dirname(os.path.abspath(__file__))
TMP = '/tmp/lz4check'
os.makedirs(TMP, exist_ok=True)

def run_model_check(rounds: int) -> int:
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
        open(f'{TMP}/in.bin', 'wb').write(data)
        r = subprocess.run([f'{HERE}/lz4_ref', f'{TMP}/in.bin', f'{TMP}/in.lz4', '1'], capture_output=True)
        if r.returncode != 0:
            fail += 1; continue
        got = decode(list(open(f'{TMP}/in.lz4', 'rb').read()))
        if got is not None and bytes(got) == data: ok += 1
        else: fail += 1
    print(f'well-formed: ok {ok}, fail {fail}')
    return fail

def run_fuzz_check(rounds: int) -> int:
    random.seed(11)
    agree = disagree = 0
    for _ in range(rounds):
        block = [random.randrange(256) for _ in range(random.randrange(0, 30))]
        if block and random.random() < 0.5:
            block[0] = random.choice([0x00, 0x10, 0x20, 0x30, 0x40, 0xF0, 0x0F, 0x1F])
        open(f'{TMP}/fz.bin', 'wb').write(bytes(block))
        c = subprocess.run([f'{HERE}/lz4_safe_check', f'{TMP}/fz.bin'], capture_output=True, text=True).stdout.strip()
        m = decode(block)
        c_ok = c.startswith('ACCEPT')
        m_ok = m is not None
        if c_ok and m_ok:
            parts = c.split(' ', 2)
            hexed = parts[2] if len(parts) > 2 else ''
            same = parts[1] == str(len(m)) and hexed == bytes(m).hex()
        else:
            same = c_ok == m_ok
        if same: agree += 1
        else: disagree += 1
    print(f'malformed fuzz: agree {agree}, disagree {disagree}')
    return disagree

if __name__ == '__main__':
    rounds = int(sys.argv[1]) if len(sys.argv) > 1 else 60
    bad = run_model_check(rounds) + run_fuzz_check(rounds * 5)
    sys.exit(1 if bad else 0)
