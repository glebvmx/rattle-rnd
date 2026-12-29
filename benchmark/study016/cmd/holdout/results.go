// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

type timing struct {
	Order string
	A, B  int64
}
type cell struct {
	File  string
	Pairs []timing
}
type series struct {
	API   string
	Seed  int64
	Cells []cell
}

type tables struct {
	raw, summary, gates [][]string
	pass                bool
}

func (t tables) save(cfg config, r run) error {
	for name, rows := range map[string][][]string{"raw.csv": t.raw, "summary.csv": t.summary, "gates.csv": t.gates} {
		var buf bytes.Buffer
		if err := csv.NewWriter(&buf).WriteAll(rows); err != nil {
			return err
		}
		if name == "raw.csv" && cfg.in != "" {
			orig, err := os.ReadFile(filepath.Join(cfg.in, name))
			if err != nil {
				return err
			}
			if !bytes.Equal(orig, buf.Bytes()) {
				return fmt.Errorf("raw CSV differs from JSON")
			}
		}
		if err := os.WriteFile(filepath.Join(cfg.out, name), buf.Bytes(), 0644); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(cfg.out, "raw.json"), append(b, '\n'), 0644)
}

func schedule(rng *rand.Rand) []string {
	order := make([]string, 30)
	for i := range order {
		order[i] = []string{"AB", "BA"}[i%2]
	}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	return order
}

// Use the same seeded ordering in collection and replay. Keep cell order
// fixed in the analysis, independent of the order in which the CPU saw it.
func (r *run) round(cfg config, index int, api policy, seed int64, fs []fixture, pooled map[string][]timing, t *tables) error {
	rng := rand.New(rand.NewSource(seed))
	if cfg.in == "" {
		r.Series = append(r.Series, series{api.name, seed, make([]cell, len(fs))})
	}
	if index >= len(r.Series) {
		return fmt.Errorf("missing series for %s seed %d", api.name, seed)
	}
	current := r.Series[index]
	if current.API != api.name || current.Seed != seed || len(current.Cells) != len(fs) {
		return fmt.Errorf("unexpected series, want %s seed %d", api.name, seed)
	}
	for pos, j := range rng.Perm(len(fs)) {
		f := fs[j]
		order := schedule(rng)
		if cfg.in == "" {
			fmt.Fprintf(os.Stderr, "%s %d %d/%d %s\n", api.name, seed, pos+1, len(fs), f.File)
			rows, err := measure(cfg, api, f, order)
			if err != nil {
				return fmt.Errorf("%s: %w", f.File, err)
			}
			current.Cells[pos] = cell{f.File, rows}
		}
		c := current.Cells[pos]
		if c.File != f.File || len(c.Pairs) != 30 || slices.Equal(c.Pairs, pooled[f.File]) {
			return fmt.Errorf("wrong fixture, count or duplicated series for %s", f.File)
		}
		for k, p := range c.Pairs {
			if p.Order != order[k] || p.A <= 0 || p.B <= 0 {
				return fmt.Errorf("invalid observation %s %d", c.File, k+1)
			}
			t.raw = append(t.raw, []string{api.name, fmt.Sprint(seed), f.Raw, strconv.Itoa(f.Size), strconv.Itoa(f.Blocks), strconv.Itoa(f.N), strconv.Itoa(k + 1), p.Order, fmt.Sprint(p.A), fmt.Sprint(p.B)})
		}
		pooled[f.File] = append(pooled[f.File], c.Pairs...)
	}
	return nil
}

func number(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

func (t *tables) summarize(api string, fs []fixture, pooled map[string][]timing) stats.Decision {
	var groups [][]float64
	for _, f := range fs {
		var ratios, base, final []float64
		for _, pair := range pooled[f.File] {
			a, b := float64(pair.A), float64(pair.B)
			ratios = append(ratios, a/b)
			base = append(base, 64e9/a)
			final = append(final, 64e9/b)
		}
		ci := stats.PairedCI(ratios)
		t.summary = append(t.summary, []string{api, f.Raw, strconv.Itoa(f.Size), strconv.Itoa(len(ratios)), number(stats.Median(base)), number(stats.Median(final)),
			number(ci.Mid), number(ci.Lo), number(ci.Hi), strconv.FormatBool(ci.Crosses(.95)), strconv.FormatBool(ci.Mid >= .95)})
		groups = append(groups, ratios)
	}
	d := stats.Evaluate(groups)
	t.gates = append(t.gates, []string{api, strconv.Itoa(len(groups[0])), number(d.Worst), number(d.Geo.Mid), number(d.Geo.Lo), number(d.Geo.Hi), strconv.Itoa(d.Pending), d.Status})
	return d
}

func (r *run) analyze(cfg config, fs []fixture) (tables, error) {
	t := tables{pass: true,
		raw:     [][]string{{"api", "seed", "family", "block_bytes", "blocks", "bytes", "pair", "order", "a_ns", "b_ns"}},
		summary: [][]string{{"api", "family", "block_bytes", "pairs", "base_mib_s", "candidate_mib_s", "median_ratio", "ci_low", "ci_high", "crosses_0.95", "median_ge_0.95"}},
		gates:   [][]string{{"api", "pairs_per_cell", "min_median", "geomean", "geo_ci_low", "geo_ci_high", "cells_crossing_0.95", "decision"}}}
	index := 0
	for _, api := range policies {
		pooled := map[string][]timing{}
		for _, seed := range []int64{5900, 5901} {
			if err := r.round(cfg, index, api, seed, fs, pooled, &t); err != nil {
				return t, err
			}
			index++
			d := t.summarize(api.name, fs, pooled)
			fmt.Fprintf(os.Stderr, "%s seed %d: worst %.6f, geometric mean %.6f [%f, %f], %s\n", api.name, seed, d.Worst, d.Geo.Mid, d.Geo.Lo, d.Geo.Hi, d.Status)
			if d.Status != "repeat" {
				t.pass = t.pass && d.Status == "pass"
				break
			}
		}
	}
	if index != len(r.Series) {
		return t, fmt.Errorf("unexpected extra series")
	}
	return t, nil
}
