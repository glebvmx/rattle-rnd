// SPDX-License-Identifier: Apache-2.0

// Command holdout compares all four Rattle entry points on independent blocks.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const manifestSHA = "c31d958290ccf8364cd83423fc293f9e06cd1ee8288daceeb571f4887fd22e1a"

// independent2.json N/R and X/U are each a single owned/into driver.
var baseline = map[string]string{
	"perf/perf":               "fb26afbe642d4b2054735bf4b22a889a6ea198c75cf19d045bc88871f35fc9d8",
	"perf_strict/perf_strict": "2666141a6f8cb6e1e212b873a28e635f5494fab76068d5adbca4575db6e69e1f",
}

type policy struct{ name, binary, arg string }

var policies = []policy{
	{"decode", "perf/perf", "owned"},
	{"decode_strict", "perf_strict/perf_strict", "owned"},
	{"decode_into", "perf/perf", "into"},
	{"decode_strict_into", "perf_strict/perf_strict", "into"},
}

type config struct {
	in, out, manifest, control, base, candidate string
	cpu                                         int
	require                                     bool
}

type fixture struct {
	Raw, File string
	RawSHA    string `json:"raw_sha256"`
	PackSHA   string `json:"pack_sha256"`
	Size      int    `json:"block_size"`
	Blocks, N int
	checksum  int64
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// A pinned manifest fixes the 18 cells as well as every raw and packed digest.
func fixtures(manifest, control string) ([]fixture, error) {
	body, err := os.ReadFile(manifest)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(body)) != manifestSHA {
		return nil, fmt.Errorf("wrong control manifest SHA-256")
	}
	var all []fixture
	scanner := bufio.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		var f fixture
		if err := json.Unmarshal(scanner.Bytes(), &f); err != nil {
			return nil, err
		}
		if control != "" {
			data, err := os.ReadFile(filepath.Join(control, f.Raw))
			if err != nil {
				return nil, err
			}
			if len(data) != f.N || fmt.Sprintf("%x", sha256.Sum256(data)) != f.RawSHA {
				return nil, fmt.Errorf("invalid raw fixture %s", f.Raw)
			}
			packed, err := hashFile(filepath.Join(control, f.File))
			if err != nil {
				return nil, err
			}
			if packed != f.PackSHA {
				return nil, fmt.Errorf("invalid packed fixture %s", f.File)
			}
			for i := 0; i < f.N; i += f.Size {
				f.checksum += int64(data[i]) + int64(data[i+f.Size-1])
			}
		}
		all = append(all, f)
	}
	return all, scanner.Err()
}

type identity struct {
	Base, Candidate                            map[string]string
	Manifest                                   string
	CPU                                        int
	Model, Kernel, Siblings, Governor, THP, Go string
}

func identify(cfg config) (identity, error) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			return "N/A"
		}
		return strings.TrimSpace(string(b))
	}
	cpu := "/sys/devices/system/cpu/cpu" + strconv.Itoa(cfg.cpu)
	id := identity{Base: baseline, Candidate: map[string]string{}, Manifest: manifestSHA, CPU: cfg.cpu, Go: runtime.Version(),
		Kernel: read("/proc/sys/kernel/osrelease"), Siblings: read(cpu + "/topology/thread_siblings_list"),
		Governor: read(cpu + "/cpufreq/scaling_governor"), THP: read("/sys/kernel/mm/transparent_hugepage/enabled")}
	for _, line := range strings.Split(read("/proc/cpuinfo"), "\n") {
		if strings.HasPrefix(line, "model name") {
			_, model, _ := strings.Cut(line, ":")
			id.Model = strings.TrimSpace(model)
			break
		}
	}
	for name, pin := range baseline {
		hash, err := hashFile(filepath.Join(cfg.base, name))
		if err != nil {
			return id, err
		}
		if hash != pin {
			return id, fmt.Errorf("v0.1.5 pin mismatch for %s", name)
		}
		hash, err = hashFile(filepath.Join(cfg.candidate, name))
		if err != nil {
			return id, err
		}
		id.Candidate[name] = hash
	}
	return id, id.check()
}

func (id identity) check() error {
	if id.CPU < 0 || id.Manifest != manifestSHA || len(id.Base) != 2 || len(id.Candidate) != 2 || id.Model == "" || id.Kernel == "" || id.Siblings == "" {
		return fmt.Errorf("incomplete environment or wrong manifest")
	}
	if id.Candidate["perf/perf"] == id.Candidate["perf_strict/perf_strict"] {
		return fmt.Errorf("candidate uses the same driver for Normal and Strict")
	}
	for name, pin := range baseline {
		candidate, err := hex.DecodeString(id.Candidate[name])
		if id.Base[name] != pin || err != nil || len(candidate) != sha256.Size || id.Candidate[name] == pin {
			return fmt.Errorf("wrong baseline or candidate identity for %s", name)
		}
	}
	return nil
}

type run struct {
	Environment       identity
	Started, Finished time.Time
	Series            []series
}

func execute(cfg config) error {
	if cfg.out == "" || cfg.cpu < 0 || cfg.in == "" && (cfg.base == "" || cfg.candidate == "" || cfg.control == "") {
		return fmt.Errorf("supply -out and either -in for replay or -base -candidate -control for measurement")
	}
	if cfg.in != "" && (cfg.base != "" || cfg.candidate != "" || cfg.control != "") {
		return fmt.Errorf("replay requires only -in, -out and the manifest")
	}
	fs, err := fixtures(cfg.manifest, cfg.control)
	if err != nil {
		return err
	}
	var r run
	if cfg.in != "" {
		saved, err := os.ReadFile(filepath.Join(cfg.in, "raw.json"))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(saved, &r); err != nil {
			return err
		}
		if err := r.Environment.check(); err != nil {
			return err
		}
		if r.Started.IsZero() || !r.Finished.After(r.Started) {
			return fmt.Errorf("invalid collection time")
		}
	} else {
		r.Environment, err = identify(cfg)
		if err != nil {
			return err
		}
	}
	if err := os.Mkdir(cfg.out, 0755); err != nil {
		return err
	}
	if cfg.in == "" {
		r.Started = time.Now().UTC()
	}
	tables, err := r.analyze(cfg, fs)
	if err != nil {
		return err
	}
	if cfg.in == "" {
		r.Finished = time.Now().UTC()
		check, err := identify(cfg)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(check, r.Environment) {
			return fmt.Errorf("host or executable changed during measurement")
		}
	}
	if err := tables.save(cfg, r); err != nil {
		return err
	}
	if cfg.require && !tables.pass {
		return fmt.Errorf("holdout regression in %s/gates.csv", cfg.out)
	}
	return nil
}

func main() {
	var cfg config
	flag.StringVar(&cfg.in, "in", "", "replay a previous raw.json and raw.csv directory")
	flag.StringVar(&cfg.manifest, "manifest", "../../docs/measurements/control.jsonl", "pinned control manifest")
	flag.StringVar(&cfg.control, "control", "", "directory of raw and packed fixtures")
	flag.StringVar(&cfg.base, "base", "", "v0.1.5 bazel-bin directory")
	flag.StringVar(&cfg.candidate, "candidate", "", "candidate bazel-bin directory")
	flag.StringVar(&cfg.out, "out", "", "new output directory")
	flag.IntVar(&cfg.cpu, "cpu", 21, "Linux logical CPU for both drivers")
	flag.BoolVar(&cfg.require, "require-pass", false, "fail after writing evidence if any API fails")
	flag.Parse()
	if err := execute(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
