// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The subprocess simulates the driver's protocol with deterministic replies.
// Unit tests never invoke the measured Rattle programs.
func TestDriver(t *testing.T) {
	if mode := os.Getenv("HOLDOUT_TEST_DRIVER"); mode != "" {
		fmt.Println("ready 2 8192 7 40 25")
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			switch sc.Text() {
			case "1":
				if mode == "bad" {
					fmt.Println("ok 1 50 26")
				} else {
					fmt.Println("ok 1 50 25")
				}
			case "0":
				fmt.Println("free 4")
				os.Exit(0)
			default:
				os.Exit(2)
			}
		}
		os.Exit(1)
	}
	for _, mode := range []string{"ok", "bad"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDriver$")
			cmd.Env = append(os.Environ(), "HOLDOUT_TEST_DRIVER="+mode)
			d, err := start(cmd, fixture{Blocks: 2, N: 8192, checksum: 25})
			if err != nil {
				t.Fatal(err)
			}
			defer d.stop()
			ns, err := d.one()
			if mode == "bad" {
				if err == nil {
					t.Fatal("bad checksum accepted")
				}
				return
			}
			if err != nil || ns != 50 {
				t.Fatalf("duration %d, error %v", ns, err)
			}
			if err := d.finish(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReplay(t *testing.T) {
	var fs []fixture
	for i := 0; i < 18; i++ {
		fs = append(fs, fixture{Raw: fmt.Sprint(i), File: fmt.Sprint(i, ".pack"), Size: 4096, Blocks: 16384, N: 64 << 20})
	}
	var r run
	for _, api := range policies {
		for _, seed := range []int64{5900, 5901} {
			if seed == 5901 && api.name != "decode" {
				continue
			}
			rng := rand.New(rand.NewSource(seed))
			current := series{API: api.name, Seed: seed}
			for _, j := range rng.Perm(18) {
				c := cell{File: fs[j].File}
				first := 0
				for i, order := range schedule(rng) {
					if order == "AB" {
						first++
					}
					a := int64(1000)
					if api.name == "decode" && j == 0 && seed == 5900 && i < 15 {
						a = 940
					}
					if seed == 5901 {
						a = 1010
					}
					c.Pairs = append(c.Pairs, timing{order, a, 1000})
				}
				if first != 15 || len(c.Pairs) != 30 {
					t.Fatal("unbalanced schedule")
				}
				current.Cells = append(current.Cells, c)
			}
			r.Series = append(r.Series, current)
		}
	}
	tab, err := r.analyze(config{in: "replay"}, fs)
	if err != nil {
		t.Fatal(err)
	}
	if !tab.pass || len(tab.raw) != 2701 || len(tab.gates) != 6 || tab.gates[1][7] != "repeat" || tab.gates[2][1] != "60" {
		t.Fatal(tab.gates)
	}
	out := t.TempDir()
	if err := tab.save(config{out: out}, r); err != nil {
		t.Fatal(err)
	}
	if err := tab.save(config{in: out, out: t.TempDir()}, r); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "raw.csv"), []byte("damaged"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := tab.save(config{in: out, out: t.TempDir()}, r); err == nil {
		t.Fatal("corrupted CSV accepted")
	}
	r.Series[0].Cells[0].Pairs[0].Order = "XX"
	if _, err := r.analyze(config{in: "replay"}, fs); err == nil {
		t.Fatal("bad AB order accepted")
	}
}

func TestHoldoutPins(t *testing.T) {
	id := identity{Base: baseline, Candidate: map[string]string{"perf/perf": strings.Repeat("1", 64), "perf_strict/perf_strict": strings.Repeat("2", 64)},
		Manifest: manifestSHA, CPU: 21, Model: "test", Kernel: "test", Siblings: "9,21"}
	if err := id.check(); err != nil {
		t.Fatal(err)
	}
	id.Candidate["perf/perf"] = baseline["perf/perf"]
	if id.check() == nil {
		t.Fatal("baseline compared against itself")
	}
	bad := filepath.Join(t.TempDir(), "manifest")
	if err := os.WriteFile(bad, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := fixtures(bad, ""); err == nil {
		t.Fatal("invalid manifest accepted")
	}
}
