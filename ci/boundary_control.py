"""Run the same boundary assertion when a rejected theorem prevents linking.

This supplementary experiment neither invokes nor changes the Rattle build.
The decoder bodies use Rust syntax. Provide Rust equivalents for the two
slice primitives and feed those bodies and the actual test to rustc.
"""
import argparse
import re
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SLICES = """
fn chunk_at_mut<const N: usize>(s: &mut [u8], at: usize) -> &mut [u8; N] {
    (&mut s[at..at+N]).try_into().unwrap()
}
fn copy_chunk_at<const N: usize>(s: &[u8], at: usize) -> [u8; N] {
    s[at..at+N].try_into().unwrap()
}
"""


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('case', nargs='?', default='strict_last_match_boundary',
                        choices=('strict_last_match_boundary', 'periodic_lanes'))
    name = parser.parse_args().case
    lib = (ROOT / 'src/lib.rt').read_text()
    # Function bodies start on a line with a single opening brace.
    lib = lib[lib.index('/// The minimum length'):]
    lib = re.sub(r'^    (?:requires|ensures) .*?(?=^\{$)', '', lib, flags=re.M | re.S)
    tests = (ROOT / 'ci/src/lib.rt').read_text().removeprefix('#![dialect(Rust)]')
    with tempfile.TemporaryDirectory() as tmp:
        src = Path(tmp) / 'boundary.rs'
        src.write_text('mod lz4 {\n' + SLICES + lib + '\n}\n' + tests)
        binary = src.with_suffix('')
        subprocess.run(['rustc', '--edition=2021', '--test', '-Aunused_labels',
                        str(src), '-o', str(binary)], check=True)
        if name + ': test' not in subprocess.check_output([str(binary), '--list'], text=True):
            raise SystemExit(f'Missing test {name}')
        raise SystemExit(subprocess.run([str(binary), '--exact', name]).returncode)


if __name__ == '__main__':
    main()
