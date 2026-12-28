"""Reproduce throughput, batch-average latency and paired ratio estimates."""
import argparse
from collections import Counter, defaultdict
import csv
import itertools
from pathlib import Path
import random
from statistics import geometric_mean, median


MODES = "ABSPIJTQC"
SIZES = (4096, 65536, 1048576)
FAMILIES = ("binary", "elf", "log", "numbers", "source", "text")
RATIOS = ("AB", "IJ", "SB", "TJ", "CJ", "CT", "PS", "QT")


def load(path):
    if not __debug__:
        raise RuntimeError("Cannot validate samples with assertions disabled")
    cells = defaultdict(list)
    with path.open() as f:
        for row in csv.DictReader(f):
            size = int(row["size"])
            blocks = int(row["blocks"])
            passes = int(row["passes"])
            assert blocks * size == int(row["bytes"]) == 64 * 1024**2 and passes > 0
            assert sorted(row["order"]) == sorted(MODES)
            latencies = {k: int(row[k]) / (passes * blocks) for k in MODES}
            assert min(latencies.values()) > 0
            cell = cells[row["family"], size]
            assert int(row["round"]) == len(cell) + 1
            cell.append((row["order"], latencies))
    assert set(cells) == set(itertools.product(FAMILIES, SIZES))
    for cell in cells.values():
        orders = [order for order, _ in cell]
        assert len(orders) == 18
        for column in zip(*orders):
            assert Counter(column) == Counter(MODES * 2)
        edges = Counter(pair for order in orders for pair in itertools.pairwise(order))
        assert edges == Counter({pair: 2 for pair in itertools.permutations(MODES, 2)})
    return {key: [values for _, values in rows] for key, rows in sorted(cells.items())}


def ratios(cells):
    return {key: [[row[a] / row[b] for a, b in RATIOS] for row in rows]
            for key, rows in cells.items()}


def estimate(groups):
    by_cell = [[median(v) for v in zip(*group)] for group in groups]
    return [geometric_mean(column) for column in zip(*by_cell)]


def bootstrap(groups):
    # Keep all sizes together. A draw at the second level holds the nine
    # measurements in the round together, including the reference decoder.
    rng = random.Random(5900)
    for _ in range(10000):
        yield estimate(rng.choices(groups[family, size], k=18)
                       for family in rng.choices(FAMILIES, k=6) for size in SIZES)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("csv", type=Path)
    cells = load(parser.parse_args().csv)
    print("family  KiB     " + "".join(f"{k:>10}" for k in MODES))
    for (family, size), rows in cells.items():
        times = [median(row[k] for row in rows) for k in MODES]
        print(f"{family:7} {size//1024:4} MB/s" + "".join(f"{size * 1000 / t:10.1f}" for t in times))
        print("           ns/op" + "".join(f"{t:10.1f}" for t in times))
    print("\nPaired time ratio minus 1 in %, AB and IJ give permissive throughput change,")
    print("SB and TJ strict time cost, CJ and CT throughput relative to liblz4,")
    print("PS and QT extra time for the unproved prepass compared with strict.")
    groups = ratios(cells)
    print("family  KiB" + "".join(f"{k:>9}" for k in RATIOS))
    for (family, size), rows in groups.items():
        values = estimate([rows])
        print(f"{family:7} {size//1024:4}" + "".join(f"{100*(v-1):+9.2f}" for v in values))
    ci = [sorted(col) for col in zip(*bootstrap(groups))]
    print("\nAll cells, geometric mean and 95% bootstrap interval")
    for name, value, draws in zip(RATIOS, estimate(groups.values()), ci):
        print(f"{name} {100*(value-1):+7.2f}%  [{100*(draws[249]-1):+7.2f}%,"
              f" {100*(draws[9749]-1):+7.2f}%]")


if __name__ == "__main__":
    main()
