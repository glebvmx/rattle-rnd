// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type driver struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	out      *bufio.Scanner
	checksum int64
}

func (d *driver) read(tag string, count int) ([]int64, error) {
	if !d.out.Scan() {
		return nil, fmt.Errorf("missing %s reply (%v)", tag, d.out.Err())
	}
	fields := strings.Fields(d.out.Text())
	if len(fields) != 1+count || fields[0] != tag {
		return nil, fmt.Errorf("malformed %s reply", tag)
	}
	values := make([]int64, count)
	for i, f := range fields[1:] {
		n, err := strconv.ParseInt(f, 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid %s value %q", tag, f)
		}
		values[i] = n
	}
	return values, nil
}

func start(cmd *exec.Cmd, f fixture) (*driver, error) {
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	d := &driver{cmd, in, bufio.NewScanner(out), f.checksum}
	ready, err := d.read("ready", 5)
	if err != nil || ready[0] != int64(f.Blocks) || ready[1] != int64(f.N) || ready[3] == 0 || ready[4] != f.checksum {
		d.stop()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("wrong block count, length, elapsed time or checksum in ready")
	}
	return d, nil
}

func (d *driver) one() (int64, error) {
	if _, err := fmt.Fprintln(d.in, 1); err != nil {
		return 0, err
	}
	values, err := d.read("ok", 3)
	if err != nil {
		return 0, err
	}
	if values[0] != 1 || values[1] <= 0 || values[2] != d.checksum {
		return 0, fmt.Errorf("wrong pass count, time or checksum")
	}
	return values[1], nil
}

func (d *driver) stop() {
	if d.cmd.ProcessState == nil {
		d.in.Close()
		d.cmd.Process.Kill()
		d.cmd.Wait()
	}
}

func (d *driver) finish() error {
	if _, err := fmt.Fprintln(d.in, 0); err != nil {
		return err
	}
	if _, err := d.read("free", 1); err != nil {
		return err
	}
	if d.out.Scan() {
		return fmt.Errorf("unexpected output after free")
	}
	if err := d.out.Err(); err != nil {
		return err
	}
	return d.cmd.Wait()
}

// Both processes stay alive across the cell. Only one receives a request at
// a time, and its reply includes the driver's verification after the timer.
func measure(cfg config, api policy, f fixture, orders []string) ([]timing, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	procs := map[rune]*driver{}
	for i, root := range []string{cfg.base, cfg.candidate} {
		cmd := exec.CommandContext(ctx, "taskset", "-c", strconv.Itoa(cfg.cpu), filepath.Join(root, api.binary), filepath.Join(cfg.control, f.File), filepath.Join(cfg.control, f.Raw), api.arg)
		d, err := start(cmd, f)
		if err != nil {
			return nil, err
		}
		defer d.stop()
		procs[rune("AB"[i])] = d
	}
	var rows []timing
	for i, order := range append([]string{"AB", "BA"}, orders...) {
		var row timing
		row.Order = order
		for _, side := range order {
			ns, err := procs[side].one()
			if err != nil {
				return nil, fmt.Errorf("side %c batch %d: %w", side, i, err)
			}
			if side == 'A' {
				row.A = ns
			} else {
				row.B = ns
			}
		}
		if i >= 2 {
			rows = append(rows, row)
		}
	}
	for _, side := range "AB" {
		if err := procs[side].finish(); err != nil {
			return nil, err
		}
	}
	return rows, nil
}
