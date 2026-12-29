// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

var lengths = []int{16, 64, 256, 4096, 65536}
var decoders = []struct{ phase, id, label string }{
	{"base", "rattle", "Rattle 0.1.5"}, {"final", "rattle", "Rattle candidate"}, {"final", "blood", "Blood"},
	{"final", "godec", "Go"}, {"final", "cdec", "liblz4"}, {"final", "rustdec", "Rust lz4_flex"},
}

func (s *study) report() error {
	var md strings.Builder
	md.WriteString("# LZ4 Block performance\n\n")
	if s.partial {
		md.WriteString("**Preview from available series.**\n\n")
	}
	fmt.Fprintf(&md, "%s · CPU %s · siblings %s · %s · %s\n\n", s.env["cpu_model"], s.env["cpu"], s.env["thread_siblings"], s.env["frequency_governor"], s.env["kernel"])
	md.WriteString("## Paired regression checks\n\nRatios divide baseline latency by candidate latency inside each pair. Each mode requires all 48 medians ≥ 0.95 and their geometric mean ≥ 0.98. An initial interval touching its threshold triggers one full repeat. Final decisions use unrounded estimates.\n\n")
	md.WriteString("| Series | Pairs per cell | Worst median | Geometric mean [95% CI] | Cells crossing 0.95 | Decision |\n|---|---:|---:|---:|---:|---|\n")
	gates := [][]string{{"series", "pairs_per_cell", "min_median", "geomean", "geo_ci_low", "geo_ci_high", "cells_crossing_0.95", "geo_crosses_0.98", "decision"}}
	selected := map[string]series{}
	for _, mode := range modes {
		name := "pair-" + mode
		current, ok := s.pairs[name]
		repeat, hasRepeat := s.pairs["repeat-"+mode]
		if !ok {
			if !s.partial || hasRepeat {
				return fmt.Errorf("missing %s", name)
			}
			continue
		}
		for n := 30; n <= 60; n += 30 {
			d := evaluate(current)
			fmt.Fprintf(&md, "| %s | %d | %.5f | %.5f [%.5f, %.5f] | %d | %s |\n", name, n, d.Worst, d.Geo.Mid, d.Geo.Lo, d.Geo.Hi, d.Pending, d.Status)
			gates = append(gates, []string{name, strconv.Itoa(n), number(d.Worst), number(d.Geo.Mid), number(d.Geo.Lo), number(d.Geo.Hi),
				strconv.Itoa(d.Pending), strconv.FormatBool(d.Geo.Crosses(.98)), d.Status})
			selected[mode] = current
			if n == 60 || !hasRepeat {
				if d.Status == "pass" {
					s.passed++
				}
				break
			}
			if d.Status != "repeat" {
				return fmt.Errorf("%s: unplanned repeat", mode)
			}
			combined, err := combine(current, repeat)
			if err != nil {
				return err
			}
			current, name = combined, "combined-"+mode
			s.pairs[name] = current
		}
	}
	if err := s.csv("gates.csv", gates); err != nil {
		return err
	}
	pairs := [][]string{{"series", "mode", "workload", "bytes", "n", "a_ns", "b_ns", "a_mib_s", "b_mib_s", "median_ratio", "ci_low", "ci_high",
		"lower_rank", "upper_rank", "crosses_0.95", "median_ge_0.95", "sha_a", "sha_b"}}
	var names []string
	for name := range s.pairs {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		pairs = append(pairs, pairRows(name, s.pairs[name])...)
	}
	if err := s.csv("pairs.csv", pairs); err != nil {
		return err
	}
	md.WriteString("\n## Normal · 1 MiB\n\nMedian decompressed MiB/s from the 12 ms matrix. Paired intervals come from separate 8 ms batches.\n\n| Workload |")
	for _, d := range decoders {
		fmt.Fprintf(&md, " %s |", d.label)
	}
	md.WriteString(" Normal speedup [95% CI] | Strict speedup [95% CI] |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, kind := range kinds {
		k := block{kind, mib}
		fmt.Fprintf(&md, "| %s |", kind)
		for _, d := range decoders {
			if x, ok := s.rates[cell{d.phase, d.id, "normal", k}]; ok {
				fmt.Fprintf(&md, " %.0f |", x.Mid)
			} else {
				md.WriteString(" — |")
			}
		}
		for _, mode := range modes {
			if v := selected[mode].cells[k]; len(v) > 0 {
				x := stats.PairedCI(v.ratios())
				fmt.Fprintf(&md, " %.3f [%.3f, %.3f] |", x.Mid, x.Lo, x.Hi)
			} else {
				md.WriteString(" — |")
			}
		}
		md.WriteString("\n")
	}
	matrix := [][]string{{"matrix", "decoder", "mode", "workload", "bytes", "median_mib_s", "ci_low", "ci_high"}}
	for _, phase := range phases {
		for _, d := range decoders[1:] {
			for _, mode := range modes {
				for _, kind := range kinds {
					for _, size := range sizes {
						if x, ok := s.rates[cell{phase, d.id, mode, block{kind, size}}]; ok {
							matrix = append(matrix, []string{phase, d.id, mode, kind, strconv.Itoa(size), number(x.Mid), number(x.Lo), number(x.Hi)})
						}
					}
				}
			}
		}
	}
	if err := s.csv("matrix.csv", matrix); err != nil {
		return err
	}
	if len(s.sweep) > 0 {
		sweep := [][]string{{"offset", "match_length", "base_mib_s", "final_mib_s"}}
		for _, length := range lengths {
			for offset := 1; offset <= 128; offset++ {
				rec := []string{strconv.Itoa(offset), strconv.Itoa(length)}
				for _, phase := range phases {
					value := "N/A"
					if x, ok := s.sweep[point{phase, offset, length}]; ok {
						value = number(x)
					}
					rec = append(rec, value)
				}
				sweep = append(sweep, rec)
			}
		}
		if err := s.csv("offsets.csv", sweep); err != nil {
			return err
		}
	}
	if len(s.counters) > 0 {
		counts := [][]string{{"phase", "cpu", "workload", "event", "unit", "median"}}
		for _, phase := range phases {
			for _, kind := range primary {
				for _, event := range append(slices.Clone(events), "IPC") {
					if n, ok := s.counters[counter{phase, kind, event}]; ok {
						unit := "per decoded byte"
						if event == "IPC" {
							unit = "instructions per cycle"
						}
						counts = append(counts, []string{phase, s.pmuCPU, kind, event, unit, n})
					}
				}
			}
		}
		if err := s.csv("pmu.csv", counts); err != nil {
			return err
		}
	}
	md.WriteString("\nIndividual median intervals use ranks 10–21 of 30 or 22–39 of 60. Geometric mean intervals use 10,000 within-cell paired bootstrap draws with seed 5900. Intervals have no multiple-comparison or adaptive stopping adjustment.\n")
	s.files["summary.md"] = []byte(md.String())
	if s.runners["final"] != "" {
		s.files["performance.svg"] = s.performanceChart()
	}
	if len(selected) == 2 {
		s.files["speedup.svg"] = speedupChart(selected)
	}
	if len(s.sweep) == 1280 {
		s.files["offsets.svg"] = s.sweepChart()
	}
	if len(s.counters) == 80 {
		s.files["pmu.svg"] = s.pmuChart()
	}
	return nil
}
