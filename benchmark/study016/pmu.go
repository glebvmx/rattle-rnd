// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

type counter struct{ phase, kind, event string }

var events = []string{"cycles", "instructions", "branches", "branch-misses", "cache-references", "cache-misses",
	"stalled-cycles-frontend", "stalled-cycles-backend", "ls_bad_status2.stli_other"}

// Like Blood's cmd/counters, normalize whole-process user-space counts by
// warmup plus timed bytes. Do not derive latency from these separate trials.
func (s *study) pmu(phase string) error {
	rows, err := s.read("pmu-"+phase, "counts.csv")
	if err != nil {
		return err
	}
	if len(rows) != 3*len(events)*len(primary) {
		return fmt.Errorf("expected 3 counts per event per workload")
	}
	if s.pmuCPU == "" {
		s.pmuCPU = rows[0]["cpu"]
	}
	type trial struct {
		kind   string
		repeat int
	}
	measurements := map[trial]map[string]float64{}
	setup := map[string]row{}
	durations := map[trial][2]int{}
	for _, r := range rows {
		kind, event := r["workload"], strings.TrimSuffix(r["event"], ":u")
		i := slices.Index(events, event)
		set := 0
		if i >= 4 {
			set = 1
		}
		t := trial{kind, r.num("repeat")}
		n := r.num("iterations")
		if !slices.Contains(primary, kind) || i < 0 || r["event"] != event+":u" || r.num("set") != set ||
			t.repeat < 1 || t.repeat > 3 || r["decoder"] != "rattle" || r["cpu"] != s.pmuCPU || r.num("cpu") < 0 ||
			n < 512 || n > 30000 || r.num("warmup") != 32 || r.num("sink") < n*mib || r.num("sink") > n*(mib+255) ||
			!r.is(setup[kind]) {
			return fmt.Errorf("%v: wrong event, CPU, warmup or calibration", t)
		}
		setup[kind] = row{"sink": r["sink"], "iterations": r["iterations"]}
		elapsed := r.num("elapsed_ns")
		times := durations[t]
		if elapsed <= 0 || times[set] != 0 && times[set] != elapsed {
			return fmt.Errorf("%v: inconsistent timing in event group", t)
		}
		times[set] = elapsed
		durations[t] = times
		if measurements[t] == nil {
			measurements[t] = map[string]float64{}
		}
		if _, found := measurements[t][event]; found {
			return fmt.Errorf("%v: repeated event %s", t, event)
		}
		x := math.NaN()
		if r["value"] != "N/A" {
			pct, err := strconv.ParseFloat(r["running_pct"], 64)
			if err != nil || !(pct > 0 && pct <= 100) || r.num("runtime_ns") <= 0 || r.num("value") < 0 {
				return fmt.Errorf("%v: invalid counter %s", t, event)
			}
			x = float64(r.num("value")) / float64((n+32)*mib)
		}
		measurements[t][event] = x
	}
	for _, kind := range primary {
		for _, event := range append(slices.Clone(events), "IPC") {
			var v []float64
			for rep := 1; rep <= 3; rep++ {
				m := measurements[trial{kind, rep}]
				value := m[event]
				if event == "IPC" {
					value = m["instructions"] / m["cycles"]
				}
				if !math.IsNaN(value) && !math.IsInf(value, 0) {
					v = append(v, value)
				}
			}
			result := "N/A"
			if len(v) == 3 {
				result = number(stats.Median(v))
			}
			s.counters[counter{phase, kind, event}] = result
		}
	}
	return nil
}
