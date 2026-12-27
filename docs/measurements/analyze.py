"""Recalculate the public results from saved durations. No decoder executes."""
import csv
import json
from itertools import permutations
from pathlib import Path
from random import Random
from statistics import geometric_mean, median

root = Path(__file__).resolve().parent
for row in json.loads((root / "r1.json").read_text()):
    speeds = {k: 1000 * row["bytes"] / median(ns) for k, ns in row["ns"].items()}
    print(row["file"], {k: round(v, 2) for k, v in speeds.items()},
          "gain %", round(100 * (speeds["into"] / speeds["capacity"] - 1), 2))

cells = {}
with (root / "pairs.csv").open() as stream:
    for p in csv.DictReader(stream):
        cell = cells.setdefault((p["family"], int(p["size"])), [])
        cell.append((p["order"], int(p["c_ns"]) / int(p["rattle_ns"])))
families = sorted({name for name, size in cells})
sizes = (4096, 65536, 1048576)
assert len(families) == 6 and len(cells) == 18
for key, cell in sorted(cells.items()):
    assert sorted(o for o, x in cell) == ["CR"] * 15 + ["RC"] * 15
    cells[key] = [x for o, x in cell]
    print(*key, median(cells[key]))

rng = Random(5900)
samples = []
for _ in range(10000):
    draw = rng.choices(families, k=6)
    samples.append(geometric_mean(
        median(rng.choices(cells[f, n], k=30)) for f in draw for n in sizes
    ))
samples.sort()
print("ratio, low, high", geometric_mean(map(median, cells.values())),
      samples[250], samples[9749])

# Direct comparison with the published decoder, limited to 64 KiB blocks.
with (root / "v012-r10.csv").open() as stream:
    rounds = list(csv.DictReader(stream))
assert len(rounds) == 36
ratios = []
for name in ("source", "numbers", "elf"):
    rows = [p for p in rounds if p["input"] == name]
    orders = ["".join(o) for o in permutations("BCT")]
    assert sorted(p["order"] for p in rows) == sorted(orders * 2)
    assert all(int(p["bytes"]) == 2**31 for p in rows)
    speeds = {k: 1000 * 2**31 / median(int(p[k]) for p in rows)
              for k in ("v012_ns", "r10_ns", "liblz4_ns")}
    ratios.append(median(int(p["v012_ns"]) / int(p["r10_ns"]) for p in rows))
    print(name, speeds, "gain %", round(100 * (ratios[-1] - 1), 2))
print("r10 vs v0.1.2, gain %", round(100 * (geometric_mean(ratios) - 1), 2))
