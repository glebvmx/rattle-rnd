"""Reproduce throughput, batch-average latency and paired ratio estimates."""
import argparse
from collections import Counter, defaultdict
import csv
import itertools
import json
from pathlib import Path
import random
from statistics import geometric_mean, median


MODES = "ABSPIJTQC"
SIZES = (4096, 65536, 1048576)
FAMILIES = ("binary", "elf", "log", "numbers", "source", "text")
POLICY_PAIRS = ("BN", "SX", "JR", "TU")
RATIOS = ("AB", "IJ", "SB", "TJ", "CJ", "CT", "PS", "QT")


def load(path, modes=MODES):
    if not __debug__:
        raise RuntimeError("Cannot validate samples with assertions disabled")
    cells = defaultdict(list)
    with path.open() as f:
        for row in csv.DictReader(f):
            size = int(row["size"])
            blocks = int(row["blocks"])
            passes = int(row["passes"])
            assert blocks * size == int(row["bytes"]) == 64 * 1024**2 and passes > 0
            if modes != MODES:
                assert passes == 4
            assert sorted(row["order"]) == sorted(modes)
            latencies = {k: int(row[k]) / (passes * blocks) for k in modes}
            assert min(latencies.values()) > 0
            cell = cells[row["family"], size]
            assert int(row["round"]) == len(cell) + 1
            cell.append((row["order"], latencies))
    assert set(cells) == set(itertools.product(FAMILIES, SIZES))
    for cell in cells.values():
        orders = [order for order, _ in cell]
        assert len(orders) == 18
        for column in zip(*orders):
            assert Counter(column) == Counter(modes * 2)
        edges = Counter(pair for order in orders for pair in itertools.pairwise(order))
        assert edges == Counter({pair: 2 for pair in itertools.permutations(modes, 2)})
    return {key: [values for _, values in rows] for key, rows in sorted(cells.items())}


def ratios(cells, pairs=RATIOS):
    return {key: [[row[a] / row[b] for a, b in pairs] for row in rows]
            for key, rows in cells.items()}


def estimate(groups):
    by_cell = [[median(v) for v in zip(*group)] for group in groups]
    return [geometric_mean(column) for column in zip(*by_cell)]


def bootstrap(groups):
    # Keep all sizes together. A draw at the second level holds the nine
    # measurements in the round together, including the reference decoder.
    rng = random.Random(5900)
    for _ in range(10000):
        yield estimate(rng.choices(groups[family, size], k=len(groups[family, size]))
                       for family in rng.choices(FAMILIES, k=6) for size in SIZES)


def paired_cells(paths):
    from measure import PAIRED, check_baselines, sha
    cells = {}
    for index, path in enumerate(paths):
        meta = json.loads(path.with_suffix(".json").read_text())
        check_baselines(meta)
        assert meta["seed"] == 5900 + index and meta["csv_sha256"] == sha(path)
        settings = {key: meta[key] for key in ("cpu", "kernel", "model", "siblings", "governor",
                                              "thp", "script_sha256", "executable_sha256")}
        if index == 0:
            first = settings
        else:
            assert first == settings, "settings changed between paired runs"
        for key, rows in load(path, PAIRED).items():
            cells.setdefault(key, []).extend(rows)
    return PAIRED, cells


def gate(groups, intervals, final):
    """Gate point estimates, with one extra balanced run for a close call."""
    failed = []
    borderline = []
    for pair, value, (low, high) in zip(POLICY_PAIRS, estimate(groups.values()), intervals):
        if value < .98:
            failed.append(f"{pair} overall")
        if low <= .98 <= high:
            borderline.append(f"{pair} overall")
    for (family, size), rows in groups.items():
        for name, samples in zip(POLICY_PAIRS, zip(*rows)):
            label = f"{name} {family}/{size}"
            if median(samples) < .95:
                failed.append(label)
            # For 18 paired rounds the 5th and 14th order statistics give
            # a conservative two-sided 95% interval for the population median.
            if not final and sorted(samples)[4] <= .95 <= sorted(samples)[13]:
                borderline.append(label)
    if failed:
        print("Below threshold:", ", ".join(failed))
    if borderline and not final:
        print("Run the second balanced series and pool both:", ", ".join(borderline))
        return 2
    print("FAIL" if failed else "PASS")
    return int(bool(failed))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--paired", action="store_true", help="check both policies against v0.1.4")
    parser.add_argument("csv", type=Path, nargs="+")
    args = parser.parse_args()
    if len(args.csv) > (2 if args.paired else 1):
        parser.error("a second CSV is only accepted with --paired")
    if args.paired:
        modes, cells = paired_cells(args.csv)
        pairs = POLICY_PAIRS + ("CN", "CX", "CR", "CU")
    else:
        modes, cells, pairs = MODES, load(args.csv[0]), RATIOS
    print("family  KiB     " + "".join(f"{k:>10}" for k in modes))
    for (family, size), rows in cells.items():
        times = [median(row[k] for row in rows) for k in modes]
        print(f"{family:7} {size//1024:4} MB/s" + "".join(f"{size * 1000 / t:10.1f}" for t in times))
        print("           ns/op" + "".join(f"{t:10.1f}" for t in times))
    if args.paired:
        rates = [geometric_mean(size * 1000 / median(row[k] for row in rows)
                                for (_, size), rows in cells.items()) for k in modes]
        print("all          MB/s" + "".join(f"{v:10.1f}" for v in rates))
        print("\nBN, SX, JR and TU give new throughput vs v0.1.4 in percent.")
        print("CN, CX, CR and CU give new throughput vs liblz4 in percent.")
    else:
        print("\nPaired time ratio minus 1 in %, AB and IJ give permissive throughput change,")
        print("SB and TJ strict time cost, CJ and CT throughput relative to liblz4,")
        print("PS and QT extra time for the unproved prepass compared with strict.")
    groups = ratios(cells, pairs)
    print("family  KiB" + "".join(f"{k:>9}" for k in pairs))
    for (family, size), rows in groups.items():
        values = estimate([rows])
        print(f"{family:7} {size//1024:4}" + "".join(f"{100*(v-1):+9.2f}" for v in values))
    ci = [sorted(col) for col in zip(*bootstrap(groups))]
    print("\nAll cells, geometric mean and 95% bootstrap interval")
    for name, value, draws in zip(pairs, estimate(groups.values()), ci):
        print(f"{name} {100*(value-1):+7.2f}%  [{100*(draws[249]-1):+7.2f}%,"
              f" {100*(draws[9749]-1):+7.2f}%]")
    if args.paired:
        intervals = [(draws[249], draws[9749]) for draws in ci]
        return gate(groups, intervals, len(args.csv) == 2)


if __name__ == "__main__":
    raise SystemExit(main())
