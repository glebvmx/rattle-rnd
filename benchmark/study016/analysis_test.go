// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

func TestOrderStatistics(t *testing.T) {
	for _, n := range []int{30, 60} {
		values := make([]float64, n)
		for i := range values {
			values[i] = float64(n - i)
		}
		ci := stats.PairedCI(values)
		if ci.Mid != float64(n+1)/2 || ci.Lo+ci.Hi != float64(n+1) {
			t.Fatalf("n=%d: %+v", n, ci)
		}
		// Independent binomial check that moving one rank inward loses 95%.
		p, tail := math.Exp2(-float64(n)), 0.0
		for i := 0; i < int(ci.Lo); i++ {
			tail += p
			p *= float64(n-i) / float64(i+1)
		}
		if 1-2*tail < .95 || 1-2*(tail+p) >= .95 {
			t.Fatalf("n=%d: rank %.0f", n, ci.Lo)
		}
	}
	// Pairing must be retained even when the latency scales differ sharply.
	var v samples
	for range 10 {
		v = append(v, sample{10, 1}, sample{2, 2}, sample{3, 4})
	}
	if x := stats.PairedCI(v.ratios()); x.Mid != 1 || x.Lo != .75 || x.Hi != 10 {
		t.Fatal(x)
	}
}

func TestAARawValidation(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "pilot-aa")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	hash := pins["rattle"]
	fixture := row{"packed_bytes": "23", "packed_sha256": strings.Repeat("0", 64), "decoded_sha256": strings.Repeat("1", 64)}
	s := study{in: dir, env: row{"cpu": "21"}, files: map[string][]byte{}, fixtures: map[block]row{{"zeroes", 64}: fixture}, runners: map[string]string{"base": hash}}
	head := "workload,decoded_bytes,packed_bytes,packed_sha256,decoded_sha256,runner_a,runner_a_sha256,runner_b,runner_b_sha256,decoder_mode,measurement_mode,cpu,cache_state,target_batch_ns,order_seed,order_stream,"
	common := "zeroes,64,23," + fixture["packed_sha256"] + "," + fixture["decoded_sha256"] + ",a," + hash + ",b," + hash + ",normal,warmed-batch,21,uncontrolled,8000000,5603951536017935917,7,"
	raw := head + "pair,first_runner,a_warmup_iterations,a_timed_iterations,a_elapsed_ns,a_checksum,a_ns_per_block,a_mib_per_s,b_warmup_iterations,b_timed_iterations,b_elapsed_ns,b_checksum,b_ns_per_block,b_mib_per_s,a_over_b_ns_ratio\n"
	for i, c := range "BBAABBABBAAAABBBBBAABAAAAAABBB" {
		raw += fmt.Sprintf("%s%d,%c,50000,200000,8000000,12800000,40,1525.87890625,50000,200000,8000000,12800000,40,1525.87890625,1\n", common, i+1, c)
	}
	summary := head + "pairs,pairs_a_first,pairs_b_first,a_median_ns_per_block,b_median_ns_per_block,a_median_mib_per_s,b_median_mib_per_s,median_paired_a_over_b_ns_ratio,paired_ratio_ci95_lower,paired_ratio_ci95_upper,paired_ratio_ci_lower_rank,paired_ratio_ci_upper_rank,paired_ratio_ci_binomial_coverage\n" + common + "30,15,15,40,40,1525.87890625,1525.87890625,1,1,1,10,21,0.9572260547429323\n"
	put := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(sub, name), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	put("summary.csv", summary)
	put("raw.csv", raw)
	if _, err := s.paired("pilot-aa"); err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{",1,B,": ",1,A,", ",21,": ",22,", hash: strings.Repeat("c", 64), fixture["packed_sha256"]: strings.Repeat("4", 64),
		",50000,": ",0,", ",12800000,": ",12800001,", ",40,": ",41,", ",1525.87890625,": ",NaN,", ",23,": ",24,"} {
		put("raw.csv", strings.Replace(raw, from, to, 1))
		if _, err := s.paired("pilot-aa"); err == nil {
			t.Errorf("accepted modified %s", from)
		}
	}
	put("raw.csv", raw)
	put("raw.json", "{}")
	if _, err := s.paired("pilot-aa"); err == nil {
		t.Fatal("accepted inconsistent exported JSON")
	}
	sub = filepath.Join(dir, "pilot-equal-aa-normal")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	s.fixtures[block{"zeroes", 16 * mib}] = fixture
	large := strings.NewReplacer("zeroes,64,", "zeroes,16777216,", "warmed-batch", "warmed-equal-16",
		",8000000,560395", ",N/A,560395", "50000,200000,8000000,12800000", "4,16,640,268435456",
		"1525.87890625", "4e+08")
	put("summary.csv", large.Replace(summary))
	put("raw.csv", large.Replace(raw))
	if _, err := s.paired("pilot-equal-aa-normal"); err != nil {
		t.Fatal(err)
	}
	// Still a valid time, ratio, checksum and warmup for the original
	// adaptive method, but the corrected protocol requires 16 passes.
	put("raw.csv", strings.ReplaceAll(large.Replace(raw), "4,16,640,268435456", "3,8,320,134217728"))
	if _, err := s.paired("pilot-equal-aa-normal"); err == nil {
		t.Fatal("accepted wrong number of passes")
	}
}

func TestPMU(t *testing.T) {
	s := study{in: t.TempDir(), counters: map[counter]string{}, files: map[string][]byte{}}
	dir := filepath.Join(s.in, "pmu-base")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	var counts strings.Builder
	counts.WriteString("decoder,workload,repeat,set,cpu,warmup,iterations,elapsed_ns,sink,event,value,runtime_ns,running_pct\n")
	for _, kind := range primary {
		for rep := 1; rep <= 3; rep++ {
			for i, event := range events {
				set := 0
				if i >= 4 {
					set = 1
				}
				value := strconv.Itoa((i + 1) * (512 + 32) * mib)
				if event == "stalled-cycles-backend" && rep == 3 {
					value = "N/A"
				}
				fmt.Fprintf(&counts, "rattle,%s,%d,%d,19,32,512,123456789,536870912,%s:u,%s,100000000,100.00\n", kind, rep, set, event, value)
			}
		}
	}
	put := func(b string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "counts.csv"), []byte(b), 0644); err != nil {
			t.Fatal(err)
		}
	}
	put(counts.String())
	if err := s.pmu("base"); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"cycles": "1", "IPC": "2", "stalled-cycles-backend": "N/A"} {
		if s.counters[counter{"base", "json", k}] != v {
			t.Fatalf("wrong %s", k)
		}
	}
	put(strings.Replace(counts.String(), "instructions:u", "cycles:u", 1))
	if s.pmu("base") == nil {
		t.Fatal("accepted duplicate PMU counter")
	}
}

func constant(mode string, ratio float64) series {
	p := series{mode, "A", "B", map[block]samples{}}
	for _, k := range kinds {
		for _, size := range sizes {
			v := make(samples, 30)
			for i := range v {
				v[i] = sample{ratio, 1}
			}
			p.cells[block{k, size}] = v
		}
	}
	return p
}

func TestGatesAndCharts(t *testing.T) {
	first := constant("normal", 1)
	for i := 0; i < 15; i++ {
		first.cells[block{"json", mib}][i].a = .94
	}
	if _, err := combine(first, first); err == nil {
		t.Fatal("duplicated batch")
	}
	again := constant("normal", 1.02)
	s := study{files: map[string][]byte{}, runners: map[string]string{"final": "B"},
		pairs: map[string]series{"pair-normal": first, "repeat-normal": again, "pair-strict": constant("strict", .97999999)},
		sweep: map[point]float64{}, rates: map[cell]stats.Interval{}, counters: map[counter]string{}}
	for _, phase := range phases {
		for _, length := range lengths {
			for d := 1; d <= 128; d++ {
				s.sweep[point{phase, d, length}] = float64(d)
			}
		}
		for _, kind := range primary {
			for _, event := range append(events, "IPC") {
				s.counters[counter{phase, kind, event}] = "1"
			}
		}
		for _, kind := range kinds {
			for id := range pins {
				s.rates[cell{phase, id, "normal", block{kind, mib}}] = stats.Interval{Mid: 1, Lo: 1, Hi: 1}
			}
		}
	}
	if err := s.report(); err != nil {
		t.Fatal(err)
	}
	if s.passed != 1 {
		t.Fatalf("expected only one accepted mode, got %d", s.passed)
	}
	if run("in", "out", true, true) == nil {
		t.Fatal("partial report accepted with -require-pass")
	}
	gates := strings.Split(strings.TrimSpace(string(s.files["gates.csv"])), "\n")
	if len(gates) != 4 || !strings.HasSuffix(gates[1], ",repeat") || !strings.HasSuffix(gates[2], ",pass") || !strings.HasSuffix(gates[3], ",fail") {
		t.Fatal(gates)
	}
	if !bytes.Contains(s.files["pairs.csv"], []byte("combined-normal,normal,json,1048576,60,")) {
		t.Fatal("missing pooled estimates")
	}
	for _, name := range []string{"performance", "speedup", "offsets", "pmu"} {
		body := s.files[name+".svg"]
		if err := xml.Unmarshal(body, new(struct{})); err != nil || bytes.Contains(body, []byte("NaN")) {
			t.Fatalf("bad %s graphic: %v", name, err)
		}
	}
}

func TestBootstrap(t *testing.T) {
	v := make([]float64, 30)
	for i := range v {
		v[i] = float64(i + 1)
	}
	draws := [][]float64{v, v}
	a, b := stats.Geometric(draws), stats.Geometric(draws)
	if a != b || math.Abs(a.Mid-15.5) > 1e-12 || a.Lo >= a.Mid || a.Hi <= a.Mid {
		t.Fatal(a, b)
	}
}
