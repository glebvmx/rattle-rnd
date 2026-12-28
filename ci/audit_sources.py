"""Report matching Git blobs and four-line groups for human review.

Run with the usual vendor/rattle link or supply the Rattle Bazel module path.
"""
from collections import defaultdict
from pathlib import Path
import re
import subprocess
import sys

PIN = '3237c1496bb7566637d2bacf51c67d8c984d4e56'
ROOT = Path(__file__).resolve().parents[1]
WIDTH = 4


def normalized(text):
    lines = []
    for number, line in enumerate(text.splitlines(), 1):
        code = re.split(r'//|--', line, maxsplit=1)[0].strip()
        # Ignore punctuation-only lines. Keep declarations and imports visible.
        if any(c.isalnum() for c in code):
            lines.append((number, ''.join(code.split())))
    for index in range(len(lines) - WIDTH + 1):
        yield lines[index][0], tuple(s for _, s in lines[index:index + WIDTH])


def inspect(toolchain):
    def git(*args):
        return subprocess.check_output(['git', '-C', toolchain, *args])

    source = defaultdict(list)
    blobs = defaultdict(list)
    for folder in ('src', 'specs', 'proofs', 'decompress', 'reuse', 'ci', 'migration', 'benchmark'):
        for path in sorted((ROOT / folder).rglob('*')):
            if path.suffix in {'.rt', '.antt'}:
                name = str(path.relative_to(ROOT))
                content = path.read_bytes()
                blobs[content].append(name)
                for line, key in normalized(content.decode()):
                    source[key].append((name, line))

    paths = git('ls-tree', '-r', '-z', PIN, 'rattle').split(b'\0')
    seen = 0
    with subprocess.Popen(['git', '-C', toolchain, 'cat-file', '--batch'],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE) as proc:
        for entry in paths:
            if not entry.endswith((b'.rt', b'.antt')) or not entry.startswith(b'100'):
                continue
            info, filename = entry.split(b'\t', 1)
            proc.stdin.write(info.split()[-1] + b'\n')
            proc.stdin.flush()
            size = int(proc.stdout.readline().split()[-1])
            data = proc.stdout.read(size)
            if len(data) != size or proc.stdout.read(1) != b'\n':
                raise ValueError('incomplete git blob')
            seen += 1
            if data in blobs:
                print('identical', ','.join(blobs[data]), filename.decode())
            for line, key in normalized(data.decode(errors='replace')):
                for local, start in source.get(key, ()):
                    print(f'{local}:{start} {filename.decode()}:{line}')
        proc.stdin.close()
    if proc.returncode or not seen:
        raise RuntimeError('could not read the pinned tree')
    print(f'Compared {sum(map(len, blobs.values()))} files with {seen} upstream sources at {PIN}')


if __name__ == '__main__':
    inspect(Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / 'vendor/rattle').resolve().parent)
