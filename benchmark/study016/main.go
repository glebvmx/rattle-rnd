// SPDX-License-Identifier: Apache-2.0

// Command study016 verifies raw Blood-format LZ4 observations before rendering
// the v0.1.6 study. No aggregate is read back as a performance measurement.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/glebvmx/rattle-rnd/benchmark/study016/internal/stats"
)

const (
	mib  = 1 << 20
	seed = "5603951536017935917"
)

var (
	kinds   = []string{"zeroes", "repetitive", "random", "json", "logs", "silesia", "literal-heavy", "match-heavy"}
	sizes   = []int{64, 1024, 4096, 65536, mib, 16 * mib}
	primary = []string{"repetitive", "json", "silesia", "logs"}
	modes   = []string{"normal", "strict"}
	phases  = []string{"base", "final"}
)

type block struct {
	kind string
	size int
}

type row map[string]string

func (r row) num(key string) int {
	n, err := strconv.Atoi(r[key])
	if err != nil {
		return -1
	}
	return n
}

func (r row) is(values row) bool {
	for k, v := range values {
		if r[k] != v {
			return false
		}
	}
	return true
}

func number(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
func fixed(v float64) string  { return strconv.FormatFloat(v, 'f', 3, 64) }

func shaOK(s string) bool {
	_, err := hex.DecodeString(s)
	return len(s) == 64 && err == nil && strings.ToLower(s) == s
}

// Hash the complete sorted manifest, including the terminal line feed.
func digest(lines []string) string {
	slices.Sort(lines)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(lines, "\n")+"\n")))
}

type study struct {
	in       string
	partial  bool
	files    map[string][]byte
	env      row
	fixtures map[block]row
	runners  map[string]string
	rates    map[cell]stats.Interval
	pairs    map[string]series
	sweep    map[point]float64
	counters map[counter]string
	pmuCPU   string
	passed   int
}

func (s *study) read(dir, file string) ([]row, error) {
	path := filepath.Join(s.in, dir, file)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(data) < 2 {
		return nil, fmt.Errorf("%s: no observations", path)
	}
	header := data[0]
	seen := map[string]bool{}
	for _, k := range header {
		if k == "" || seen[k] {
			return nil, fmt.Errorf("%s: invalid column %q", path, k)
		}
		seen[k] = true
	}
	records := make([]row, len(data)-1)
	for i, fields := range data[1:] {
		r := make(row, len(fields))
		for j, k := range header {
			r[k] = fields[j]
		}
		records[i] = r
	}
	// Keep CSV fields as strings so no consumer rounds 64-bit seeds or checksums.
	if (file == "raw.csv" && !strings.HasPrefix(dir, "matrix-")) || file == "counts.csv" {
		body, err := json.Marshal(struct {
			Columns []string
			Rows    [][]string
		}{header, data[1:]})
		if err != nil {
			return nil, err
		}
		name := filepath.Join(dir, strings.TrimSuffix(file, ".csv")+".json")
		saved, err := os.ReadFile(filepath.Join(s.in, name))
		if err == nil && !bytes.Equal(bytes.TrimSpace(saved), body) {
			return nil, fmt.Errorf("%s differs from CSV", name)
		}
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		s.files[name] = append(body, '\n')
	}
	return records, nil
}

func (s *study) csv(name string, rows [][]string) error {
	var b bytes.Buffer
	if err := csv.NewWriter(&b).WriteAll(rows); err != nil {
		return err
	}
	s.files[name] = b.Bytes()
	return nil
}

func (s *study) analyze() error {
	entries, err := os.ReadDir(s.in)
	if err != nil {
		return err
	}
	dirs := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			dirs[e.Name()] = true
		}
	}
	for _, phase := range phases {
		if s.partial && phase == "final" && !dirs["matrix-final"] {
			continue
		}
		if err := s.matrix(phase); err != nil {
			return fmt.Errorf("matrix-%s: %w", phase, err)
		}
	}
	for _, phase := range phases {
		if !s.partial || dirs["offsets-"+phase] {
			if err := s.offsets(phase); err != nil {
				return fmt.Errorf("offsets-%s: %w", phase, err)
			}
		}
		if !s.partial || dirs["pmu-"+phase] {
			if err := s.pmu(phase); err != nil {
				return fmt.Errorf("pmu-%s: %w", phase, err)
			}
		}
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() && (strings.HasPrefix(name, "pair-") || strings.HasPrefix(name, "pilot-") || strings.HasPrefix(name, "repeat-") || strings.HasPrefix(name, "vs-")) {
			p, err := s.paired(name)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			s.pairs[name] = p
		}
	}
	if !s.partial {
		for _, name := range []string{"blood", "blood-strict", "cdec", "godec", "rustdec"} {
			p := s.pairs["vs-"+name]
			mode := "normal"
			if name == "blood-strict" {
				mode = "strict"
			}
			if p.mode != mode || p.a != pins[strings.TrimSuffix(name, "-strict")] {
				return fmt.Errorf("missing or mislabeled vs-%s", name)
			}
		}
		for _, mode := range modes {
			for _, prefix := range []string{"pilot-aa-16m-", "pilot-equal-aa-"} {
				p := s.pairs[prefix+mode]
				if p.mode != mode || len(p.cells) != len(kinds) {
					return fmt.Errorf("missing 16 MiB A/A control %s%s", prefix, mode)
				}
				for _, kind := range kinds {
					if len(p.cells[block{kind, 16 * mib}]) != 30 {
						return fmt.Errorf("incomplete %s%s A/A control for %s", prefix, mode, kind)
					}
				}
			}
		}
	}
	return s.report()
}

func run(in, out string, partial, requirePass bool) error {
	if partial && requirePass {
		return fmt.Errorf("-partial cannot be used with -require-pass")
	}
	if in == "" || out == "" {
		return fmt.Errorf("use -in <study directory> -out <new report directory>")
	}
	s := &study{in: in, partial: partial, files: map[string][]byte{}, fixtures: map[block]row{},
		runners: map[string]string{}, rates: map[cell]stats.Interval{}, pairs: map[string]series{},
		sweep: map[point]float64{}, counters: map[counter]string{}}
	if err := s.analyze(); err != nil {
		return err
	}
	if err := os.Mkdir(out, 0755); err != nil {
		return err
	}
	for name, body := range s.files {
		dest := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, body, 0644); err != nil {
			return err
		}
	}
	if requirePass && s.passed != len(modes) {
		return fmt.Errorf("regression checks failed or require another series, see %s/gates.csv", out)
	}
	return nil
}

func main() {
	in := flag.String("in", "", "directory of Blood-format results")
	out := flag.String("out", "", "new directory for verified summaries and charts")
	partial := flag.Bool("partial", false, "preview available series starting with matrix-base")
	requirePass := flag.Bool("require-pass", false, "after writing reports, fail unless both modes passed")
	flag.Parse()
	if err := run(*in, *out, *partial, *requirePass); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
