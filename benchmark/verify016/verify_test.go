// Copyright 2026 Gleb Orlioglo (glebvmx)
// SPDX-License-Identifier: Apache-2.0

// Differential tests for the native decoder. Each external tool runs in its
// own process. The production decoder has no dependency on Go or liblz4.
package verify016

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var (
	reuse = flag.String("reuse", "../../bazel-bin/reuse/reuse", "Rattle reuse driver")
	safe  = flag.String("safe", "../lz4_safe_check", "pinned LZ4_decompress_safe driver")
	cases = flag.Int("cases", 4096, "number of deterministic fuzz cases")
	seed  = flag.Int64("seed", 1601, "fuzz seed")
)

// Model one raw block with no padding. Generated inputs are bounded, so
// even a whole input of 255 extension bytes fits comfortably in an int.
func model(block []byte) (out []byte, normal, strict bool) {
	i, last := 0, -1
	length := func(n int) int {
		if n == 15 {
			for {
				if i == len(block) {
					return -1
				}
				b := block[i]
				i++
				n += int(b)
				if b != 255 {
					break
				}
			}
		}
		return n
	}
	for i < len(block) {
		token := block[i]
		i++
		n := length(int(token >> 4))
		if n < 0 || n > len(block)-i {
			break
		}
		out = append(out, block[i:i+n]...)
		i += n
		if i == len(block) {
			return out, true, last < 0 || (n >= 5 && len(out)-last >= 12)
		}
		if len(block)-i < 2 {
			break
		}
		d := int(binary.LittleEndian.Uint16(block[i:]))
		i += 2
		if d == 0 || d > len(out) {
			break
		}
		count := length(int(token & 15))
		if count < 0 {
			break
		}
		last = len(out)
		for j := 0; j < count+4; j++ {
			out = append(out, out[len(out)-d])
		}
	}
	return nil, false, false
}

func extend(dst []byte, n int) []byte {
	if n >= 15 {
		n -= 15
		for n >= 255 {
			dst = append(dst, 255)
			n -= 255
		}
		dst = append(dst, byte(n))
	}
	return dst
}

func match(dst, literals []byte, distance, count int) []byte {
	dst = append(dst, byte(min(len(literals), 15)<<4|min(count-4, 15)))
	dst = append(extend(dst, len(literals)), literals...)
	dst = binary.LittleEndian.AppendUint16(dst, uint16(distance))
	return extend(dst, count-4)
}

// Vary both the history and the position of the first match. A second
// offset can reach bytes freshly written by the first overlapping match.
func generate(r *rand.Rand) []byte {
	prefix := make([]byte, 1+r.Intn(320))
	r.Read(prefix)
	d := 1 + r.Intn(len(prefix))
	run := 4 + r.Intn(4096)
	b := match(nil, prefix, d, run)
	if r.Intn(2) == 0 {
		b = match(b, nil, 1+r.Intn(len(prefix)+run), 4+r.Intn(320))
	}
	return append(b, "\x80lastbyte"...)
}

func mutate(r *rand.Rand, i int) []byte {
	b := generate(r)
	switch i % 5 {
	case 1:
		b = b[:r.Intn(len(b))]
	case 2:
		b[r.Intn(len(b))] ^= 1 << r.Intn(8)
	case 3:
		b = append(b[:r.Intn(len(b))], b[r.Intn(len(b)):]...)
	case 4:
		b = make([]byte, r.Intn(256))
		r.Read(b)
	}
	return b
}

func TestModel(t *testing.T) {
	for _, tc := range []struct {
		block, want    string
		normal, strict bool
	}{
		{"", "", false, false},
		{"\x00", "", true, true},
		{"\x23ab\x02\x00\x50tail!", "ababababa" + "tail!", true, true},
		{"\x10A\x01\x00\x00", "AAAAA", true, false},
		{"\x12A\x01\x00\x50tail!", "AAAAAAA" + "tail!", true, false},
		{"\x1fA\x01\x00\xff", "", false, false},
		{"\x13A\x00\x00\x50tail!", "", false, false},
	} {
		got, n, s := model([]byte(tc.block))
		if string(got) != tc.want || n != tc.normal || s != tc.strict {
			t.Fatalf("block %x gave %x, normal=%v strict=%v", tc.block, got, n, s)
		}
	}
}

// Reuse checks the three public calls for one policy per invocation. Pass
// short relative names in batches, overwriting old fixtures to bound disk use.
func TestDifferential(t *testing.T) {
	if *cases < 1 {
		t.Fatal("cases must be positive")
	}
	work := t.TempDir()
	driver, err := filepath.Abs(*reuse)
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewSource(*seed))
	var total, valid, permissive, malformed, checked int
	var normalArgs, strictArgs []string
	flush := func() {
		for _, args := range [][]string{normalArgs, strictArgs} {
			cmd := exec.Command(driver, args...)
			cmd.Dir = work
			if log, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("seed=%d batch ending at %d, %v: %v\n%s", *seed, total, args[:2], err, log)
			}
		}
		normalArgs, strictArgs = nil, nil
	}
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(work, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	add := func(b []byte, conforming bool) {
		if normalArgs == nil {
			normalArgs, strictArgs = []string{"check"}, []string{"check", "--strict"}
		}
		src, dst := fmt.Sprintf("%d.in", total%128), fmt.Sprintf("%d.out", total%128)
		write(src, b)
		raw, normal, strict := model(b)
		// The C driver has a fixed 1 MiB output buffer. Compare every
		// generated conforming block. For corrupt inputs the model decides.
		if conforming {
			if !strict || len(raw) > 1<<20 {
				t.Fatalf("invalid test generator at %d", total)
			}
			got, err := exec.Command(*safe, filepath.Join(work, src)).Output()
			if err != nil || !bytes.Equal(got, []byte(fmt.Sprintf("ACCEPT %d %x\n", len(raw), raw))) {
				t.Fatalf("liblz4 mismatch at %d, seed=%d, size=%d: %v", total, *seed, len(raw), err)
			}
			checked++
		}
		if normal {
			write(dst, raw)
		} else {
			dst = "-"
		}
		normalArgs = append(normalArgs, src, dst)
		if strict {
			valid++
		} else {
			dst = "-"
			if normal {
				permissive++
			} else {
				malformed++
			}
		}
		strictArgs = append(strictArgs, src, dst)
		total++
		if total%128 == 0 {
			flush()
		}
	}

	for _, b := range []string{
		"", "\xf0", "\xf0\xff\xff", "\x20a", "\x10a\x01", "\x1fa\x01\x00\xff",
		"\x13a\x01\x00", "\x13a\x00\x00\x50tail!", "\x13a\x02\x00\x50tail!",
		"\x12a\x01\x00\x50tail!", "\x14a\x01\x00\x40tail", "\x10a\x01\x00\x00",
	} {
		add([]byte(b), false)
	}
	for _, d := range []int{1, 2, 3, 7, 15, 16, 17, 31, 32, 33, 55, 56, 57, 63, 64, 65, 127, 128, 129, 255, 256, 257, 65535} {
		prefix := make([]byte, d)
		r.Read(prefix)
		for _, n := range []int{7, 18, 19, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 273, 274, 275, 511, 512, 513, 4097, (1 << 20) - d - 5} {
			b := match(nil, prefix, d, n)
			add(append(b, "\x50tail!"...), true)
		}
	}
	for i := 0; i < *cases; i++ {
		add(mutate(r, i), i%5 == 0)
	}
	// Bracket the first two bulk iterations for every widened period.
	// Use the displacement schedule for case selection only. The oracle
	// still copies one byte at a time, independent of the decoder lanes.
	for d := 2; d < 128; d++ {
		history := make([]byte, d)
		r.Read(history)
		pos := 0
		for back := d; back < 512; {
			pos += min(back, 32)
			if d+pos >= 2*back {
				back *= 2
			}
		}
		for _, n := range []int{pos - 1, pos, pos + 1, pos + 63, pos + 64, pos + 65} {
			add(append(match(nil, history, d, n), "\x50tail!"...), true)
		}
		// Corrupt the next offset after a long match and then decode again.
		b := match(nil, history, d, pos+65)
		good := append(bytes.Clone(b), "\x50tail!"...)
		add(good, true)
		add(append(b, "\x03\x00\x00\x50tail!"...), false)
		add(good, true)
	}
	if normalArgs != nil {
		flush()
	}
	t.Logf("seed=%d fuzz=%d total=%d strict=%d normal-only=%d rejected=%d liblz4=%d", *seed, *cases, total, valid, permissive, malformed, checked)
}
