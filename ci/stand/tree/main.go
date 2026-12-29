// SPDX-License-Identifier: Apache-2.0
// Check disk against Git blobs without consulting the worktree index,
// ignore rules, clean filters, mtimes, or assume-unchanged bits.
package main

import (
	"bytes"
	"crypto/sha1" // Git's object format in these repositories
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func object(path string, info fs.FileInfo, mode string) (string, error) {
	h := sha1.New()
	switch mode {
	case "120000":
		if info.Mode()&os.ModeSymlink == 0 {
			return "", fmt.Errorf("expected symlink %s", path)
		}
		target, err := os.Readlink(path)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "blob %d\x00%s", len(target), target)
	case "100644", "100755":
		if !info.Mode().IsRegular() || (info.Mode()&0111 != 0) != (mode == "100755") {
			return "", fmt.Errorf("wrong file mode %s", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		fmt.Fprintf(h, "blob %d\x00", info.Size())
		if _, err = io.Copy(h, f); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported mode %s", mode)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func verify(root, sha string, toolchain bool) error {
	raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "ls-tree", "-rtz", "--full-tree", sha).Output()
	if err != nil {
		return err
	}
	entries := map[string]string{}
	for _, row := range bytes.Split(raw, []byte{0}) {
		if len(row) == 0 {
			continue
		}
		meta, name, ok := strings.Cut(string(row), "\t")
		if !ok {
			return fmt.Errorf("bad Git entry")
		}
		entries[name] = meta
	}
	if len(entries) == 0 {
		return fmt.Errorf("missing tree")
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if name == ".git" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		meta, ok := entries[name]
		if !ok {
			if toolchain {
				// The caller pins the only extra executable by SHA-256.
				if (name == "rattle/build" && d.IsDir()) || (name == "rattle/build/rattle" && d.Type().IsRegular()) {
					return nil
				}
			} else {
				if name == "vendor" && d.IsDir() {
					return nil
				}
				if d.Type()&os.ModeSymlink != 0 && (name == "vendor/rattle" || (!strings.Contains(name, "/") && strings.HasPrefix(name, "bazel-"))) {
					return nil
				}
			}
			return fmt.Errorf("unexpected path %q", name)
		}
		delete(entries, name)
		parts := strings.Fields(meta)
		if len(parts) != 3 {
			return fmt.Errorf("invalid metadata for %q", name)
		}
		if parts[0] == "040000" && d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hash, err := object(path, info, parts[0])
		if err != nil {
			return err
		}
		if hash != parts[2] {
			return fmt.Errorf("wrong blob %q", name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("missing %d paths", len(entries))
	}
	return nil
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: tree RATTLE_ROOT RATTLE_COMMIT")
	}
	if err := verify(os.Args[1], os.Args[2], true); err != nil {
		log.Fatal(err)
	}
	if sha := os.Getenv("EXPECTED_SHA"); sha != "" {
		if err := verify(".", sha, false); err != nil {
			log.Fatal(err)
		}
	}
}
