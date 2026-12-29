// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLatest(t *testing.T) {
	r := request{strings.Repeat("1", 40), "rattle/stand", "proofs=test"}
	good := status{Context: r.context, State: "success", Description: r.description}
	good.Creator.ID = 40228716
	good.Creator.Login = "glebvmx"
	good.Creator.Type = "User"
	for _, tc := range []struct {
		name       string
		change     func(*status)
		want, fail bool
	}{
		{"success", func(*status) {}, true, false},
		{"mixed-case rejection", func(s *status) { s.Context, s.State = "Rattle/Stand", "failure" }, false, true},
		{"failure", func(s *status) { s.State = "failure" }, false, true},
		{"pending", func(s *status) { s.State = "pending" }, false, false},
		{"error", func(s *status) { s.State = "error" }, false, true},
		{"app", func(s *status) { s.Creator.Type = "Bot" }, false, true},
		{"other login", func(s *status) { s.Creator.Login = "else" }, false, true},
		{"other owner", func(s *status) { s.Creator.ID++ }, false, true},
		{"other digest", func(s *status) { s.Description += "x" }, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newest := good
			tc.change(&newest)
			got, e := r.check(func(int) ([]status, error) { return []status{newest, good}, nil })
			if got != tc.want || (e != nil) != tc.fail {
				t.Fatalf("ok=%v err=%v", got, e)
			}
		})
	}
	ok, e := r.check(func(page int) ([]status, error) {
		if page == 1 {
			return make([]status, 100), nil
		}
		return []status{good}, nil
	})
	if !ok || e != nil {
		t.Fatal("missed second page")
	}
	ok, e = r.check(func(int) ([]status, error) { return []status{{Context: "other"}}, nil })
	if ok || e != nil {
		t.Fatal("missing context")
	}
	ok, e = r.check(func(int) ([]status, error) { return nil, errors.New("offline") })
	if ok || e == nil {
		t.Fatal("accepted failed request")
	}
}
func TestArchive(t *testing.T) {
	file := filepath.Join(t.TempDir(), "archive")
	if e := os.WriteFile(file, []byte("example"), 0600); e != nil {
		t.Fatal(e)
	}
	pin, e := digest(file)
	if e != nil {
		t.Fatal(e)
	}
	sha := strings.Repeat("2", 40)
	r, e := wanted(sha, file, pin, "123")
	if e != nil || r.sha != sha || r.context != "rattle/consumer" || r.description != "run=123 sha256="+pin {
		t.Fatal(r, e)
	}
	for _, bad := range [][]string{{"main", file, pin, "123"}, {sha, file, pin, ""}, {sha, file, pin, "-3"}, {sha, file, "bad", "123"}, {sha, "", pin, "123"}} {
		if _, e := wanted(bad[0], bad[1], bad[2], bad[3]); e == nil {
			t.Fatal("bad archive claim", bad)
		}
	}
}
