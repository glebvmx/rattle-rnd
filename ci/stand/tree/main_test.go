// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHiddenChanges(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		b, e := c.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	write := func(name, text string) {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); e != nil {
			t.Fatal(e)
		}
	}
	git("init", "-q")
	write("source", "ok")
	write(".gitignore", "extra\n")
	if err := os.Symlink("source", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	tree := git("write-tree")
	if err := verify(dir, tree, true); err != nil {
		t.Fatal(err)
	}
	git("update-index", "--assume-unchanged", "source")
	write("source", "no")
	git("diff", "--exit-code")
	if err := verify(dir, tree, true); err == nil {
		t.Fatal("unseen edit")
	}
	write("source", "ok")
	write("extra", "ignored")
	if err := verify(dir, tree, true); err == nil {
		t.Fatal("ignored file")
	}
	if err := os.Remove(filepath.Join(dir, "extra")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	write("link", "source")
	if err := verify(dir, tree, true); err == nil {
		t.Fatal("symlink replaced by identical text")
	}
}
