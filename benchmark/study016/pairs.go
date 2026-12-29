// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	randv2 "math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

type sample struct{ a, b float64 }

func (p sample) ratio() float64 { return p.a / p.b }

type samples []sample

func (v samples) ratios() []float64 {
	values := make([]float64, len(v))
	for i, p := range v {
		values[i] = p.ratio()
	}
	return values
}

func (v samples) medians(size int) (a, b, ra, rb float64) {
	var la, lb, ratesA, ratesB []float64
	for _, p := range v {
		la, lb = append(la, p.a), append(lb, p.b)
		ratesA, ratesB = append(ratesA, rate(size, p.a)), append(ratesB, rate(size, p.b))
	}
	return stats.Median(la), stats.Median(lb), stats.Median(ratesA), stats.Median(ratesB)
}

type series struct {
	mode, a, b string
	cells      map[block]samples
}

func (s *study) paired(name string) (series, error) {
	raw, err := s.read(name, "raw.csv")
	if err != nil {
		return series{}, err
	}
	summaries, err := s.read(name, "summary.csv")
	if err != nil {
		return series{}, err
	}
	ref := raw[0]
	p := series{ref["decoder_mode"], ref["runner_a_sha256"], ref["runner_b_sha256"], map[block]samples{}}
	if !slices.Contains(modes, p.mode) || !shaOK(p.a) || !shaOK(p.b) {
		return p, fmt.Errorf("invalid mode or SHA")
	}
	switch {
	case name == "pilot-aa", strings.HasPrefix(name, "pilot-aa-"), strings.HasPrefix(name, "pilot-equal-aa-"):
		if p.a != s.runners["base"] || p.b != p.a {
			return p, fmt.Errorf("A/A requires the pinned baseline")
		}
	case strings.HasPrefix(name, "pilot-"):
		// Exploratory series may compare two intermediate candidates.
	case strings.HasPrefix(name, "vs-"):
		control, ok := pinsByDigest(p.a)
		if !ok || control == "rattle" || p.b != s.runners["final"] || p.mode == "strict" && control != "blood" || len(summaries) != 48 {
			return p, fmt.Errorf("expected a pinned control versus the final candidate")
		}
	default:
		if (name != "pair-"+p.mode && name != "repeat-"+p.mode) || p.a != s.runners["base"] || p.b != s.runners["final"] || len(summaries) != 48 {
			return p, fmt.Errorf("expected base vs final, 48 cells, matching mode")
		}
	}
	if len(raw) != 30*len(summaries) {
		return p, fmt.Errorf("expected 30 pairs per cell")
	}
	common := row{"runner_a": ref["runner_a"], "runner_b": ref["runner_b"], "runner_a_sha256": p.a, "runner_b_sha256": p.b,
		"decoder_mode": p.mode, "cpu": s.env["cpu"], "cache_state": "uncontrolled", "order_seed": seed, "order_stream": "7"}
	rng := randv2.New(randv2.NewPCG(5603951536017935917, 7))
	for i, summary := range summaries {
		k := block{summary["workload"], summary.num("decoded_bytes")}
		if !strings.HasPrefix(name, "pilot-") {
			pos := i
			if strings.HasPrefix(name, "repeat-") {
				pos = len(summaries) - 1 - i
			}
			if k.kind != kinds[pos/len(sizes)] || k.size != sizes[pos%len(sizes)] {
				return p, fmt.Errorf("unexpected case order at %v", k)
			}
		}
		common["measurement_mode"], common["target_batch_ns"] = "warmed-batch", "8000000"
		// A/A exposed a calibration bias on the largest blocks. Preserve
		// adaptive pilots, including pre-correction data replayed with -partial.
		equal := k.size == 16*mib && (strings.HasPrefix(name, "pilot-equal-") ||
			(!strings.HasPrefix(name, "pilot-") && (!s.partial || summary["measurement_mode"] == "warmed-equal-16")))
		if equal {
			common["measurement_mode"], common["target_batch_ns"] = "warmed-equal-16", "N/A"
		}
		if s.fixtures[k] == nil || p.cells[k] != nil || !summary.is(common) || !summary.is(s.fixtures[k]) {
			return p, fmt.Errorf("invalid fixture or settings %v", k)
		}
		order := strings.Split(strings.Repeat("AB", 15), "")
		rng.Shuffle(30, func(i, j int) { order[i], order[j] = order[j], order[i] })
		var a0, b0 batch
		var v samples
		for j, r := range raw[i*30 : (i+1)*30] {
			if !r.is(common) || !r.is(s.fixtures[k]) || r["workload"] != k.kind || r.num("decoded_bytes") != k.size ||
				r.num("pair") != j+1 || r["first_runner"] != order[j] {
				return p, fmt.Errorf("%v pair %d: invalid inputs, settings or order", k, j+1)
			}
			a, err := timed(r, "a_", k.size)
			if err != nil {
				return p, fmt.Errorf("%v pair %d: %w", k, j+1, err)
			}
			b, err := timed(r, "b_", k.size)
			if err != nil {
				return p, fmt.Errorf("%v pair %d: %w", k, j+1, err)
			}
			if equal && (a.iterations != 16 || b.iterations != 16 || a.sink != b.sink) {
				return p, fmt.Errorf("%v pair %d: expected equal 16-pass batches with matching checksums", k, j+1)
			}
			if j == 0 {
				a0, b0 = a, b
			}
			if a.iterations != a0.iterations || b.iterations != b0.iterations || a.sink != a0.sink || b.sink != b0.sink ||
				r["a_over_b_ns_ratio"] != number(a.ns/b.ns) {
				return p, fmt.Errorf("%v pair %d: inconsistent calibration, checksum or ratio", k, j+1)
			}
			v = append(v, sample{a.ns, b.ns})
		}
		a, b, ra, rb := v.medians(k.size)
		ci := stats.PairedCI(v.ratios())
		if !summary.is(row{"pairs": "30", "pairs_a_first": "15", "pairs_b_first": "15",
			"a_median_ns_per_block": number(a), "b_median_ns_per_block": number(b), "a_median_mib_per_s": number(ra), "b_median_mib_per_s": number(rb),
			"median_paired_a_over_b_ns_ratio": number(ci.Mid), "paired_ratio_ci95_lower": number(ci.Lo), "paired_ratio_ci95_upper": number(ci.Hi),
			"paired_ratio_ci_lower_rank": "10", "paired_ratio_ci_upper_rank": "21"}) {
			return p, fmt.Errorf("%v: paired summary differs from raw data", k)
		}
		p.cells[k] = v
	}
	return p, nil
}

func pinsByDigest(hash string) (string, bool) {
	for name, pin := range pins {
		if pin == hash {
			return name, true
		}
	}
	return "", false
}

func evaluate(p series) stats.Decision {
	var groups [][]float64
	for _, kind := range kinds {
		for _, size := range sizes {
			groups = append(groups, p.cells[block{kind, size}].ratios())
		}
	}
	return stats.Evaluate(groups)
}

func combine(first, second series) (series, error) {
	merged := series{first.mode, first.a, first.b, map[block]samples{}}
	if first.mode != second.mode || first.a != second.a || first.b != second.b || len(first.cells) != 48 || len(second.cells) != 48 {
		return series{}, fmt.Errorf("incompatible repeat")
	}
	for k, v := range first.cells {
		w := second.cells[k]
		if len(v) != 30 || len(w) != 30 || slices.Equal(v, w) {
			return series{}, fmt.Errorf("%v: incomplete or duplicated repeat", k)
		}
		merged.cells[k] = append(slices.Clone(v), w...)
	}
	return merged, nil
}

func pairRows(name string, p series) [][]string {
	var rows [][]string
	for _, kind := range kinds {
		for _, size := range sizes {
			v := p.cells[block{kind, size}]
			if len(v) == 0 {
				continue
			}
			ci := stats.PairedCI(v.ratios())
			lo, hi := stats.Ranks(len(v))
			a, b, ra, rb := v.medians(size)
			rows = append(rows, []string{name, p.mode, kind, strconv.Itoa(size), strconv.Itoa(len(v)), number(a), number(b), number(ra), number(rb),
				number(ci.Mid), number(ci.Lo), number(ci.Hi), strconv.Itoa(lo), strconv.Itoa(hi), strconv.FormatBool(ci.Crosses(.95)),
				strconv.FormatBool(ci.Mid >= .95), p.a, p.b})
		}
	}
	return rows
}
