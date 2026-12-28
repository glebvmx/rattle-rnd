"""Run the nine modes serially on one Linux CPU, checking every batch."""
import argparse
import csv
import datetime
import hashlib
import json
import os
from pathlib import Path
import platform
import random
import subprocess


if not __debug__:
    raise RuntimeError("Run without -O, assertions check all driver responses")

MODES = "ABSPIJTQC"


def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def balanced_orders(rng):
    # Odd-order Williams design. Each directed adjacency occurs twice.
    names = rng.sample(MODES, 9)
    rows = ["".join(names[(k + shift) % 9] for k in (0, 1, 8, 2, 7, 3, 6, 4, 5))
            for shift in range(9)]
    rows += [row[::-1] for row in rows]
    rng.shuffle(rows)
    return rows


def read(proc, tag):
    reply = proc.stdout.readline().split()
    if not reply or reply[0] != tag:
        raise ValueError((proc.args, tag, reply, proc.poll()))
    return [int(field) for field in reply[1:]]


def sample(procs, passes, order, expected):
    durations = {}
    for code in order:
        proc = procs[code]
        print(passes, file=proc.stdin, flush=True)
        count, ns, total = read(proc, "ok")
        assert count == passes and ns > 0 and total == expected * passes
        durations[code] = ns
    return durations


def measure(args, row, commands, writer, rng):
    raw = args.control / row["raw"]
    pack = args.control / row["file"]
    assert sha(raw) == row["raw_sha256"] and sha(pack) == row["pack_sha256"]
    procs = {}
    expected = None
    peaks = {}
    try:
        for code, (program, arg) in commands.items():
            p = subprocess.Popen([program, pack, raw, arg], stdin=subprocess.PIPE,
                                 stdout=subprocess.PIPE, text=True)
            procs[code] = p
            blocks, n, _, _, checksum = read(p, "ready")
            assert blocks == row["blocks"] and n == row["n"] == blocks * row["block_size"]
            if expected is None:
                expected = checksum
            assert checksum == expected
        for order in (MODES, MODES[::-1]):
            sample(procs, 1, order, expected)
        for i, order in enumerate(balanced_orders(rng), 1):
            ns = sample(procs, args.passes, order, expected)
            writer.writerow([raw.name, row["block_size"], i, order, args.passes,
                             row["blocks"], row["n"], *(ns[k] for k in MODES)])
        for code, proc in procs.items():
            status = Path(f"/proc/{proc.pid}/status").read_text().splitlines()
            peaks[code] = next(int(s.split()[1]) for s in status if s.startswith("VmHWM:"))
            print(0, file=proc.stdin, flush=True)
            assert len(read(proc, "free")) == 1 and proc.wait(timeout=10) == 0
        return peaks
    finally:
        for proc in procs.values():
            if proc.poll() is None:
                proc.kill()
            proc.wait()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("baseline", "candidate", "strict", "scan", "liblz4", "control", "manifest", "result"):
        parser.add_argument(name, type=Path)
    parser.add_argument("--cpu", type=int, default=4)
    parser.add_argument("--passes", type=int, default=4)
    args = parser.parse_args()
    assert 0 < args.passes <= 4096
    os.sched_setaffinity(0, {args.cpu})
    programs = [args.baseline, args.candidate, args.strict, args.scan]
    commands = dict(zip(MODES[:-1], [(p.resolve(), arg) for arg in ("owned", "into")
                                     for p in programs], strict=True))
    commands["C"] = (args.liblz4.resolve(), "0")
    rows = [json.loads(line) for line in args.manifest.read_text().splitlines()]
    assert len(rows) == len({(row["raw"], row["block_size"]) for row in rows}) == 18
    rng = random.Random(5900)
    rng.shuffle(rows)
    cpu = Path(f"/sys/devices/system/cpu/cpu{args.cpu}")
    meta = dict(start=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                cpu=args.cpu, kernel=platform.release(), python=platform.python_version(),
                model=next(line.split(":")[1].strip() for line in Path("/proc/cpuinfo")
                           .read_text().splitlines() if line.startswith("model name")),
                siblings=(cpu / "topology/thread_siblings_list").read_text().strip(),
                governor=(cpu / "cpufreq/scaling_governor").read_text().strip(),
                thp=Path("/sys/kernel/mm/transparent_hugepage/enabled").read_text().strip(),
                executable_sha256={k: sha(p) for k, (p, _) in commands.items()},
                control_sha256=sha(args.manifest), script_sha256=sha(Path(__file__)), peak_KiB={})
    args.result.mkdir()
    with (args.result / "strict.csv").open("x") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(["family", "size", "round", "order", "passes", "blocks", "bytes", *MODES])
        for row in rows:
            print(row["file"], flush=True)
            meta["peak_KiB"][row["file"]] = measure(args, row, commands, writer, rng)
            f.flush()
    meta["end"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    (args.result / "strict.json").write_text(json.dumps(meta, indent=2) + "\n")


if __name__ == "__main__":
    main()
