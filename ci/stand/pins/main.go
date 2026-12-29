// SPDX-License-Identifier: Apache-2.0
// Validate the whole manifest before sha256sum reads any of its paths.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"regexp"
)

var record = regexp.MustCompile(`^[0-9a-f]{64}  bazel-bin/lz4\.(contracts|theorem|typing)$`)

func validate(data []byte) error {
	lines := bytes.Split(data, []byte{'\n'})
	if len(lines) != 4 || len(lines[3]) != 0 {
		return fmt.Errorf("expected three newline-terminated proof digests")
	}
	seen := make(map[string]bool)
	for i, line := range lines[:3] {
		m := record.FindSubmatch(line)
		if m == nil || seen[string(m[1])] {
			return fmt.Errorf("invalid or duplicate proof record at line %d", i+1)
		}
		seen[string(m[1])] = true
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: pins proof-manifest")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if err := validate(data); err != nil {
		log.Fatal(err)
	}
}
