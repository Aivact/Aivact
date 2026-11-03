package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func docsOnly(paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if p != "LICENSE" && !strings.HasSuffix(p, ".md") {
			return false
		}
	}
	return true
}

type job struct {
	Result  string            `json:"result"`
	Outputs map[string]string `json:"outputs"`
}

func verify(data []byte) error {
	var needs map[string]job
	if err := json.Unmarshal(data, &needs); err != nil {
		return err
	}
	if len(needs) != 7 {
		return fmt.Errorf("expected all seven prerequisite results")
	}
	if needs["scope"].Result != "success" || needs["publication"].Result != "success" {
		return fmt.Errorf("scope and publication must succeed")
	}
	full := needs["scope"].Outputs["full"]
	if full != "true" && full != "false" {
		return fmt.Errorf("invalid test scope")
	}
	want := "success"
	if full == "false" {
		want = "skipped"
	}
	for _, name := range []string{"portable-tests", "postgres", "security-and-fuzz", "distribution", "container-smoke"} {
		if needs[name].Result != want {
			return fmt.Errorf("%s: expected %s, got %s", name, want, needs[name].Result)
		}
	}
	return nil
}
func scope() error {
	full := true
	event, err := os.ReadFile(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		return err
	}
	var e struct {
		Before      string `json:"before"`
		After       string `json:"after"`
		PullRequest struct {
			Base struct {
				SHA string `json:"sha"`
			} `json:"base"`
			Head struct {
				SHA string `json:"sha"`
			} `json:"head"`
		} `json:"pull_request"`
	}
	if err = json.Unmarshal(event, &e); err != nil {
		return err
	}
	base, head := e.Before, e.After
	if os.Getenv("GITHUB_EVENT_NAME") == "pull_request" {
		base, head = e.PullRequest.Base.SHA, e.PullRequest.Head.SHA
	}
	// Unavailable or invalid diffs conservatively select the full suite.
	valid := func(s string) bool {
		if len(s) != 40 {
			return false
		}
		for _, c := range s {
			if !strings.ContainsRune("0123456789abcdef", c) {
				return false
			}
		}
		return true
	}
	if valid(base) && valid(head) {
		if b, err := exec.Command("git", "diff", "--no-renames", "--name-only", "-z", base, head).Output(); err == nil {
			paths := strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
			full = !docsOnly(paths)
		}
	}
	f, err := os.OpenFile(os.Getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "full=%t\n", full)
	return err
}
func main() {
	mode := flag.String("mode", "verify", "scope or verify")
	flag.Parse()
	var err error
	switch *mode {
	case "scope":
		err = scope()
	case "verify":
		err = verify([]byte(os.Getenv("CI_NEEDS")))
	default:
		err = fmt.Errorf("invalid mode")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
