// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

// glebvmx/blood-lz4 v0.1.2, results/v0.1.2/runners.sha256.
// The new Rattle runner is bound by the final matrix and checked across studies.
var pins = map[string]string{
	"rattle":  "4d5d83b97e0ecbd1c9128bffdf15a0d982fa5595cc7d8c49354b0d33defc16f6",
	"blood":   "35866c96dab8d60c68a92400c9111d87eea53258ffcf7ea0defca02aa2e948af",
	"godec":   "fc46ae7d63856faab7e4f2481d6c56ca9c62543dd75a8049ad05c74f7c04fd10",
	"cdec":    "71af24d8c248dc4b3ecee27b0245f501e741cd54e315b32bea150b92d34fb895",
	"rustdec": "6611befd7b3b0c39d07719fe6c1e9e021b2bfa7b6d425fd38153f0bbb36edee6",
}

type cell struct {
	phase, decoder, mode string
	block
}

type batch struct {
	iterations, sink int
	ns               float64
}

func rate(size int, ns float64) float64 { return float64(size) * 1e9 / (mib * ns) }

func timed(r row, prefix string, size int) (batch, error) {
	n, sum, format := "timed_iterations", "checksum", number
	if prefix == "" {
		n, sum, format = "iterations", "sink", fixed
	}
	it, check, elapsed := r.num(prefix+n), r.num(prefix+sum), r.num(prefix+"elapsed_ns")
	if size < 1 || size > 16*mib || it < 1 || it > 1<<28 || elapsed < 1 || check < size*it || check > (size+255)*it ||
		r.num(prefix+"warmup_iterations") != max(3, it/4) {
		return batch{}, fmt.Errorf("invalid time, iterations, warmup or checksum for %q", prefix)
	}
	ns := float64(elapsed) / float64(it)
	if r[prefix+"ns_per_block"] != format(ns) || r[prefix+"mib_per_s"] != format(rate(size, ns)) {
		return batch{}, fmt.Errorf("wrong latency or throughput for %q", prefix)
	}
	return batch{it, check, ns}, nil
}

type observations []batch

func (v observations) appendSample(r row) (observations, error) {
	b, err := timed(r, "", r.num("bytes"))
	if err != nil {
		return nil, err
	}
	if r.num("repeat") != len(v)+1 || (len(v) > 0 && (v[0].iterations != b.iterations || v[0].sink != b.sink)) {
		return nil, fmt.Errorf("wrong repeat number, iteration count or checksum")
	}
	return append(v, b), nil
}

func (v observations) summary(r row, sweep bool) (stats.Interval, error) {
	if len(v) != 30 || r.num("samples") != 30 {
		return stats.Interval{}, fmt.Errorf("expected 30 samples, have %d", len(v))
	}
	ns, rates := make([]float64, 30), make([]float64, 30)
	for i, b := range v {
		ns[i], rates[i] = b.ns, rate(r.num("bytes"), b.ns)
	}
	slices.Sort(ns)
	slices.Sort(rates)
	median := stats.Quantile(ns, .5)
	values := row{"median_ns_per_block": fixed(median), "p95_ns_per_block": fixed(ns[28]),
		"iqr_ns_per_block": fixed(stats.Quantile(ns, .75) - stats.Quantile(ns, .25)), "min_ns_per_block": fixed(ns[0]), "max_ns_per_block": fixed(ns[29])}
	// cmd/offsets inverts the latency median. cmd/bench takes the median of rates.
	med := stats.Quantile(rates, .5)
	if sweep {
		med = rate(r.num("bytes"), median)
	} else {
		values["p95_mib_per_s"] = fixed(rates[28])
	}
	values["median_mib_per_s"] = fixed(med)
	if !r.is(values) {
		return stats.Interval{}, fmt.Errorf("summary differs from raw timings")
	}
	return stats.Interval{Mid: med, Lo: rates[9], Hi: rates[20]}, nil
}

func (s *study) matrix(phase string) error {
	dir := "matrix-" + phase
	data, err := os.Open(filepath.Join(s.in, dir, "raw.json"))
	if err != nil {
		return err
	}
	defer data.Close()
	var report struct {
		Environment       map[string]any
		Fixtures, Samples []map[string]any
	}
	dec := json.NewDecoder(data)
	dec.UseNumber()
	if err := dec.Decode(&report); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing data in matrix JSON")
	}
	env := row{}
	for _, key := range strings.Fields("target_batch_ns samples_per_case seed cpu cpu_model thread_siblings frequency_governor kernel architecture go_driver silesia_sha256") {
		if report.Environment[key] == nil || report.Environment[key] == "" {
			return fmt.Errorf("missing %s", key)
		}
		env[key] = fmt.Sprint(report.Environment[key])
	}
	if env.num("cpu") < 0 || !env.is(row{"target_batch_ns": "12000000", "samples_per_case": "30", "seed": seed,
		"silesia_sha256": "c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae"}) ||
		!env.is(s.env) {
		return fmt.Errorf("unexpected or inconsistent benchmark environment")
	}
	s.env = env
	bins, _ := report.Environment["binaries"].(map[string]any)
	bytes := map[string]int{}
	plans := 0
	for name, val := range bins {
		meta, _ := val.(map[string]any)
		hash := fmt.Sprint(meta["sha256"])
		size, err := strconv.Atoi(fmt.Sprint(meta["bytes"]))
		if pins[name] == "" || err != nil || size <= 0 || meta["file"] != name || !shaOK(hash) ||
			(name != "rattle" || phase == "base") && hash != pins[name] {
			return fmt.Errorf("wrong %s executable identity", name)
		}
		bytes[name] = size
		plans++
		if name == "rattle" || name == "blood" {
			plans++
		}
		if name == "rattle" {
			s.runners[phase] = hash
		}
	}
	if bytes["rattle"] == 0 || phase == "final" && (len(bins) != len(pins) || s.runners["base"] == s.runners["final"]) {
		return fmt.Errorf("expected baseline, distinct candidate and all final controls")
	}
	var manifest []string
	for _, f := range report.Fixtures {
		size, _ := strconv.Atoi(fmt.Sprint(f["bytes"]))
		block := block{fmt.Sprint(f["workload"]), size}
		item := row{"packed_bytes": fmt.Sprint(f["packed_bytes"]), "packed_sha256": fmt.Sprint(f["packed_sha256"]), "decoded_sha256": fmt.Sprint(f["raw_sha256"])}
		s.fixtures[block] = item
		manifest = append(manifest, fmt.Sprintf("%s,%d,%s,%s,%s", block.kind, size, item["packed_bytes"], item["decoded_sha256"], item["packed_sha256"]))
	}
	if len(manifest) != 48 || digest(manifest) != "ae2eefa4ec68cedbe35c847d3a67a6894f4d3a8d1a61ecfccaa63f82bbf3cbdd" {
		return fmt.Errorf("48 fixture digests differ from Blood v0.1.2")
	}
	raw, err := s.read(dir, "raw.csv")
	if err != nil {
		return err
	}
	if len(raw) != len(report.Samples) || len(raw) != plans*48*30 {
		return fmt.Errorf("incomplete CSV or JSON")
	}
	groups := map[cell]observations{}
	key := func(r row) cell { return cell{phase, r["decoder"], r["mode"], block{r["workload"], r.num("bytes")}} }
	for i, r := range raw {
		k := key(r)
		if r.num("sequence") != i+1 || bytes[k.decoder] == 0 || r.num("binary_bytes") != bytes[k.decoder] ||
			s.fixtures[k.block] == nil || r["packed_bytes"] != s.fixtures[k.block]["packed_bytes"] ||
			k.mode != "normal" && (k.mode != "strict" || k.decoder != "rattle" && k.decoder != "blood") {
			return fmt.Errorf("invalid sample #%d", i+1)
		}
		j := report.Samples[i]
		if len(j) != 14 || len(r) != 16 {
			return fmt.Errorf("invalid field count #%d", i+1)
		}
		for field, v := range j {
			expected := fmt.Sprint(v)
			if v == nil {
				expected = "N/A"
			}
			if r[field] != expected {
				return fmt.Errorf("CSV differs from JSON at #%d %s", i+1, field)
			}
		}
		groups[k], err = groups[k].appendSample(r)
		if err != nil {
			return fmt.Errorf("sample #%d: %w", i+1, err)
		}
	}
	summaries, err := s.read(dir, "summary.csv")
	if err != nil {
		return err
	}
	for _, r := range summaries {
		k := key(r)
		s.rates[k], err = groups[k].summary(r, false)
		if err != nil || bytes[k.decoder] != r.num("binary_bytes") {
			return fmt.Errorf("%v: invalid summary or binary size (%v)", k, err)
		}
		delete(groups, k)
	}
	if len(groups) > 0 {
		return fmt.Errorf("missing matrix summary")
	}
	return nil
}

type point struct {
	phase          string
	offset, length int
}

func (s *study) offsets(phase string) error {
	dir := "offsets-" + phase
	raw, err := s.read(dir, "raw.csv")
	if err != nil {
		return err
	}
	sums, err := s.read(dir, "summary.csv")
	if err != nil {
		return err
	}
	groups := map[point]observations{}
	key := func(r row) point { return point{phase, r.num("offset"), r.num("match_length")} }
	expected := row{"decoder": "rattle", "mode": "normal", "history_bytes": "128", "terminal_literal_bytes": "5",
		"cpu": s.env["cpu"], "order_seed": "1280980047", "target_batch_ns": "1000000", "binary_sha256": s.runners[phase]}
	if len(sums) != 640 || len(raw) != 640*30 || s.runners[phase] == "" {
		return fmt.Errorf("incomplete sweep or missing matrix")
	}
	byKey := map[point]row{}
	var manifest []string
	for _, r := range sums {
		p := key(r)
		if !r.is(expected) || byKey[p] != nil || r["overlap"] != strconv.FormatBool(p.length > p.offset) {
			return fmt.Errorf("wrong sweep conditions for %v", p)
		}
		byKey[p] = r
		manifest = append(manifest, strings.Join([]string{r["offset"], r["match_length"], r["bytes"], r["packed_bytes"], r["packed_sha256"], r["raw_sha256"]}, ","))
	}
	if digest(manifest) != "aa3e215dd2d8451c7944ab122da13f9b198ff8ce0ded422bbf598d9833ec2106" {
		return fmt.Errorf("offset inputs differ from Blood v0.1.2")
	}
	for i, r := range raw {
		p := key(r)
		ref := byKey[p]
		if r.num("sequence") != i+1 || ref == nil || !r.is(row{"decoder": "rattle", "mode": "normal", "overlap": ref["overlap"], "bytes": ref["bytes"], "packed_bytes": ref["packed_bytes"]}) {
			return fmt.Errorf("invalid sweep row #%d", i+1)
		}
		groups[p], err = groups[p].appendSample(r)
		if err != nil {
			return fmt.Errorf("%v: %w", p, err)
		}
	}
	for p, r := range byKey {
		summary, err := groups[p].summary(r, true)
		if err != nil {
			return fmt.Errorf("%v: %w", p, err)
		}
		s.sweep[p] = summary.Mid
	}
	return nil
}
