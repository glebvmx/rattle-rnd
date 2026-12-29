// SPDX-License-Identifier: Apache-2.0
// The hosted runner reads a maintainer's verdict. It cannot write a status
// and never downloads the compiler or connects to the verification machine.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const repo = "glebvmx/rattle-rnd"

type status struct {
	Context, State, Description string
	Creator                     struct {
		ID          int64
		Login, Type string
	}
}

func digest(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type request struct{ sha, context, description string }

func wanted(sha, archive, expected, run string) (request, error) {
	if !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(sha) {
		return request{}, fmt.Errorf("invalid commit")
	}
	if archive == "" {
		if expected != "" || run != "" {
			return request{}, fmt.Errorf("missing archive")
		}
		h, err := digest("ci/stand/proofs.sha256")
		if err != nil {
			return request{}, err
		}
		return request{sha, "rattle/stand", "proofs=" + h}, nil
	}
	h, err := digest(archive)
	if err != nil {
		return request{}, err
	}
	if expected != h || !regexp.MustCompile("^[1-9][0-9]{0,19}$").MatchString(run) {
		return request{}, fmt.Errorf("wrong archive digest or run")
	}
	return request{sha, "rattle/consumer", "run=" + run + " sha256=" + h}, nil
}

// GitHub returns statuses in reverse chronological order. Only the newest
// record for this context may authorize this commit.
func (r request) check(list func(int) ([]status, error)) (bool, error) {
	for page := 1; page <= 10; page++ {
		rows, err := list(page)
		if err != nil {
			return false, err
		}
		for _, s := range rows {
			if s.Context != r.context {
				continue
			}
			if s.Creator.ID != 40228716 || s.Creator.Type != "User" || s.Creator.Login != "glebvmx" {
				return false, fmt.Errorf("untrusted status creator")
			}
			if s.State == "pending" {
				return false, nil
			}
			if s.State != "success" || s.Description != r.description {
				return false, fmt.Errorf("latest %s is not a matching success", r.context)
			}
			return true, nil
		}
		if len(rows) < 100 {
			return false, nil
		}
	}
	return false, fmt.Errorf("too many statuses")
}

func (r request) wait(token string, limit time.Duration) error {
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	list := func(page int) ([]status, error) {
		url := fmt.Sprintf("https://api.github.com/repos/%s/commits/%s/statuses?per_page=100&page=%d", repo, r.sha, page)
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("GitHub returned %d", resp.StatusCode)
		}
		var rows []status
		err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows)
		return rows, err
	}
	deadline := time.Now().Add(limit)
	for {
		ok, err := r.check(list)
		if err != nil || ok {
			return err
		}
		if time.Until(deadline) < 30*time.Second {
			return fmt.Errorf("missing %s on %s", r.context, r.sha)
		}
		time.Sleep(30 * time.Second)
	}
}

// The operator runs only an independently reviewed checkout without
// credentials. Print a receipt only after the checks and a second tree check.
func (r request) verify(file string) error {
	if os.Getenv("GH_TOKEN") != "" || os.Getenv("GITHUB_TOKEN") != "" {
		return fmt.Errorf("no GitHub tokens on the stand")
	}
	clean := func() error {
		head, err := exec.Command("git", "rev-parse", "HEAD").Output()
		if err != nil || strings.TrimSpace(string(head)) != r.sha {
			return fmt.Errorf("checkout differs from expected SHA")
		}
		state, err := exec.Command("git", "status", "--porcelain", "--untracked-files=all").Output()
		if err != nil || len(state) != 0 {
			return fmt.Errorf("stand needs a clean checkout")
		}
		return nil
	}
	if err := clean(); err != nil {
		return err
	}
	args := []string{"ci/check.sh"}
	if file != "" {
		args = []string{"ci/check_archive.sh", file, os.Getenv("SHA256")}
	}
	cmd := exec.Command("bash", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if err := clean(); err != nil {
		return err
	}
	if file != "" {
		h, err := digest(file)
		if err != nil || h != os.Getenv("SHA256") {
			return fmt.Errorf("archive changed")
		}
	}
	fmt.Println("Verified", r.sha, r.context, r.description)
	return nil
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		log.Fatal("usage: gate (verify|wait|require) [source.tar.gz]")
	}
	var file, pin, run string
	if len(os.Args) == 3 {
		file, pin, run = os.Args[2], os.Getenv("SHA256"), os.Getenv("GITHUB_RUN_ID")
	}
	want, err := wanted(os.Getenv("EXPECTED_SHA"), file, pin, run)
	if err != nil {
		log.Fatal(err)
	}
	if os.Args[1] == "verify" {
		if err = want.verify(file); err != nil {
			log.Fatal(err)
		}
		return
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" || os.Getenv("GITHUB_REPOSITORY") != repo || os.Getenv("GITHUB_REPOSITORY_ID") != "1503308665" {
		log.Fatal("wrong repository or missing token")
	}
	var limit time.Duration
	switch os.Args[1] {
	case "wait":
		limit = 50 * time.Minute
	case "require":
	default:
		log.Fatal("unknown operation")
	}
	fmt.Println("Checking", want.sha, want.context, want.description)
	if err = want.wait(token, limit); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Confirmed", want.sha, want.context)
}
