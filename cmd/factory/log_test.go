package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/runner"
)

// These tests run the real binary. Their helpers are named log* so they never
// collide with the package's other test files.

// logBinary builds the factory binary into a temp dir the test removes.
func logBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "factory")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func logGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// logRepo makes a clone of a bare origin and writes body as its run log,
// where the runner writes it: <git common dir>/factory/runs.jsonl.
func logRepo(t *testing.T, body []byte) (dir, path string) {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "origin.git"), filepath.Join(root, "work")
	logGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	logGit(t, root, "clone", "-q", up, dir)
	common := logGit(t, dir, "rev-parse", "--git-common-dir")
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	path = filepath.Join(common, "factory", "runs.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

// logLines marshals entries the way the runner records them, one per line.
func logLines(t *testing.T, entries ...runner.Entry) []byte {
	t.Helper()
	var b bytes.Buffer
	for _, e := range entries {
		j, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(append(j, '\n'))
	}
	return b.Bytes()
}

// logRun runs the binary on dir; a non-zero exit fails the test.
func logRun(t *testing.T, bin, dir string, args ...string) (stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--repo", dir}, args...)...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	if err := cmd.Run(); err != nil {
		t.Fatalf("factory %v: %v\nstdout:\n%s\nstderr:\n%s", args, err, o.String(), e.String())
	}
	return o.String(), e.String()
}

// logSample is three rows' worth of entries, out of order: T-1 planned,
// built on a retry and shipped twice (the later ship ends its cycle);
// BUG-2 stuck after two retries, with a ship that did not advance; and
// inception's "-".
func logSample(t *testing.T) []byte {
	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }
	e := func(when time.Time, item, step string, attempt int, outcome string, cost, secs float64) runner.Entry {
		return runner.Entry{Time: when, Item: item, Step: step, Attempt: attempt, Model: "sonnet",
			Session: "s-" + item, Turns: 3, CostUSD: cost, Seconds: secs, Outcome: outcome}
	}
	return logLines(t,
		e(at(50*time.Hour), "T-1", "ship", 1, "advanced", 0.40, 720.3),
		e(at(30*time.Minute), "BUG-2", "build", 1, "retry", 0.30, 100),
		e(at(0), "T-1", "plan", 1, "advanced", 1.20, 600.3),
		e(at(3*time.Hour), "BUG-2", "ship", 1, "stuck", 0.10, 60),
		e(at(24*time.Hour), "T-1", "ship", 1, "advanced", 0.50, 120),
		e(at(-time.Hour), "-", "inception", 1, "advanced", 3.00, 1800),
		e(at(2*time.Hour), "T-1", "build", 2, "advanced", 0.80, 300),
		e(at(50*time.Minute), "BUG-2", "build", 3, "stuck", 0.30, 100),
		e(at(time.Hour), "T-1", "build", 1, "retry", 2.00, 900),
		e(at(40*time.Minute), "BUG-2", "build", 2, "retry", 0.30, 100),
	)
}

func TestLogReportsPerItem(t *testing.T) {
	t.Run("T-004 AC-1: factory log prints one row per item with steps, retries, cost, seconds and cycle time", func(t *testing.T) {
		// A partial last line, as a kill mid-write leaves, is skipped, not an error.
		body := append(logSample(t), []byte(`{"time":"2026-11-03T10:00:00Z","item":"T-1","st`)...)
		dir, path := logRepo(t, body)
		out, errOut := logRun(t, logBinary(t), dir, "log")

		var got [][]string
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			got = append(got, strings.Fields(l))
		}
		want := [][]string{
			{"ITEM", "STEPS", "FIRST", "RETRIES", "COST", "SECONDS", "CYCLE"},
			{"-", "1", "1", "0", "$3.00", "1800", "-"},
			{"T-1", "4", "3", "1", "$4.90", "2641", "50h12m0s"},
			{"BUG-2", "2", "0", "2", "$1.00", "360", "-"},
			{"total", "7", "4/7", "3", "$8.90", "4801"},
		}
		if len(got) != len(want) {
			t.Fatalf("factory log printed %d lines, want %d:\n%s", len(got), len(want), out)
		}
		for i := range want {
			if strings.Join(got[i], " ") != strings.Join(want[i], " ") {
				t.Errorf("line %d: %q, want %q\n%s", i, got[i], want[i], out)
			}
		}
		if wantErr := "factory: skipped 1 unreadable lines in " + path; !strings.Contains(errOut, wantErr) {
			t.Errorf("stderr %q does not say %q", errOut, wantErr)
		}
	})
}

func TestLogRaw(t *testing.T) {
	t.Run("T-004 AC-2: factory log --raw prints the run log unchanged", func(t *testing.T) {
		body := append(logSample(t), []byte("not json at all\n\n{\"item\":\"T-9\"")...)
		dir, _ := logRepo(t, body)
		out, errOut := logRun(t, logBinary(t), dir, "log", "--raw")
		if out != string(body) {
			t.Errorf("factory log --raw printed\n%s\nwant the file byte for byte:\n%s", out, body)
		}
		if errOut != "" {
			t.Errorf("factory log --raw wrote to stderr: %q", errOut)
		}
	})
}
