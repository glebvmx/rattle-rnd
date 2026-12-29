// SPDX-License-Identifier: Apache-2.0

// Check a separate, untimed invocation of the Rattle runner with GDB.
// Traps at the exposed allocation and Vec growth entries complement the
// pointer, length and capacity assertions in the measured program.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const commands = `set disable-randomization off
set pagination off
set confirm off
set debuginfod enabled off
set print address off
break runner::run
run
rbreak ^alloc::.*resize
rbreak ^alloc::.*replace_with
rbreak ^alloc::.*allocate
rbreak ^heap::alloc::.*grow
rbreak ^heap::alloc::.*allocate
rbreak ^heap::alloc::.*relocate
finish
continue
finish
continue
`

var hit = regexp.MustCompile("(?m)^Breakpoint [0-9]+, ")
var done = regexp.MustCompile("(?m)^runner::main \\(\\)$")

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func digest(file string) string {
	b, e := os.ReadFile(file)
	must(e)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func main() {
	bin := flag.String("runner", "", "measured Rattle executable")
	blocks := flag.String("blocks", "", "directory of the verified 48 packed blocks")
	gdb := flag.String("gdb", "gdb", "path to gdb")
	flag.Parse()
	if *bin == "" || *blocks == "" {
		log.Fatal("expected -runner and -blocks")
	}
	dir, err := os.MkdirTemp("", "rattle-gdb-")
	must(err)
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "window.gdb")
	must(os.WriteFile(script, []byte(commands), 0600))
	files, err := filepath.Glob(filepath.Join(*blocks, "*.lz4"))
	must(err)
	if len(files) != 48 {
		log.Fatal("expected 48 blocks")
	}
	id := digest(*bin)
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	must(w.Write([]string{"runner_sha256", "block", "packed_sha256", "policy", "warmup", "iterations", "breakpoints", "growth_or_allocator_hits"}))
	for _, f := range files {
		name := filepath.Base(f)
		size := strings.TrimSuffix(name[strings.LastIndexByte(name, '-')+1:], ".lz4")
		if n, e := strconv.Atoi(size); e != nil || n <= 0 {
			log.Fatal(name)
		}
		for _, mode := range []string{"normal", "strict"} {
			cmd := exec.Command(*gdb, "-q", "-batch", "-nx", "-iex", "set auto-load off", "-x", script, "--args", *bin, "bench", mode, f, size, "2", "8")
			cmd.Env = append(os.Environ(), "LC_ALL=C", "DEBUGINFOD_URLS=")
			b, e := cmd.CombinedOutput()
			probes := bytes.Count(b, []byte("<function, no debug info>"))
			if e != nil || !valid(b, probes) {
				log.Fatalf("%s %s: %v\n%s", name, mode, e, b)
			}
			must(w.Write([]string{id, name, digest(f), mode, "2", "8", strconv.Itoa(probes), "0"}))
		}
	}
	w.Flush()
	must(w.Error())
	_, err = os.Stdout.Write(out.Bytes())
	must(err)
}

func valid(b []byte, probes int) bool {
	// Do not accept a silent failure to resolve symbols, a premature stop,
	// a trap in either run, or a failure in the program's own assertions.
	if probes < 6 || len(hit.FindAll(b, -1)) != 2 || len(done.FindAll(b, -1)) != 2 ||
		bytes.Count(b, []byte("Breakpoint 1, runner::run ()")) != 2 || !bytes.Contains(b, []byte("exited normally]")) {
		return false
	}
	for _, s := range []string{"::resize", "::allocate;", "::reallocate;", "::grow;", "::allocate_slowly;", "::relocate;"} {
		if !bytes.Contains(b, []byte(s)) {
			return false
		}
	}
	return true
}
