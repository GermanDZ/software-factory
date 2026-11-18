package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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

// logBinary is the binary TestMain built (main_test.go).
func logBinary(t *testing.T) string {
	t.Helper()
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

// logClone makes a fresh clone of a bare origin, with no run log, and says
// where the runner would write one: <git common dir>/factory/runs.jsonl.
func logClone(t *testing.T) (dir, path string) {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "origin.git"), filepath.Join(root, "work")
	logGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	logGit(t, root, "clone", "-q", up, dir)
	common := logGit(t, dir, "rev-parse", "--git-common-dir")
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	return dir, filepath.Join(common, "factory", "runs.jsonl")
}

// logRepo makes a clone of a bare origin and writes body as its run log,
// where the runner writes it.
func logRepo(t *testing.T, body []byte) (dir, path string) {
	t.Helper()
	dir, path = logClone(t)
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
	stdout, stderr, err := logExec(bin, dir, args...)
	if err != nil {
		t.Fatalf("factory %v: %v\nstdout:\n%s\nstderr:\n%s", args, err, stdout, stderr)
	}
	return stdout, stderr
}

// logExec runs the binary on dir and returns how it exited.
func logExec(bin, dir string, args ...string) (stdout, stderr string, err error) {
	cmd := exec.Command(bin, append([]string{"--repo", dir}, args...)...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return o.String(), e.String(), err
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
	t.Parallel()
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
			{"ITEM", "STEPS", "FIRST", "RETRIES", "REFUSED", "COST", "IN", "CACHED", "OUT", "SECONDS", "CYCLE"},
			{"-", "1", "1", "0", "0", "$3.00", "-", "-", "-", "1800", "-"},
			{"T-1", "4", "3", "1", "0", "$4.90", "-", "-", "-", "2641", "50h12m0s"},
			{"BUG-2", "2", "0", "2", "0", "$1.00", "-", "-", "-", "360", "-"},
			{"total", "7", "4/7", "3", "0", "$8.90", "-", "-", "-", "4801"},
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
	t.Parallel()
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

// logJSONRow is a row as a script reads factory log --json: the field names
// are spelled here, so a renamed tag breaks the test.
type logJSONRow struct {
	Item         string     `json:"item"`
	Steps        int        `json:"steps"`
	First        int        `json:"first"`
	Retries      int        `json:"retries"`
	Refused      int        `json:"refused"`
	CostUSD      float64    `json:"cost_usd"`
	Seconds      float64    `json:"seconds"`
	Start        time.Time  `json:"start"`
	Shipped      *time.Time `json:"shipped"`
	CycleSeconds *float64   `json:"cycle_seconds"`
}

func TestLogJSON(t *testing.T) {
	t.Parallel()
	bin := logBinary(t)

	t.Run("T-004 AC-3: factory log --json prints the same rows, and no run log prints an empty table or list", func(t *testing.T) {
		dir, _ := logRepo(t, logSample(t))
		out, errOut := logRun(t, bin, dir, "log", "--json")
		if errOut != "" {
			t.Errorf("factory log --json wrote to stderr: %q", errOut)
		}
		global, _ := logRun(t, bin, dir, "--json", "log")
		if global != out {
			t.Errorf("factory --json log printed\n%s\nfactory log --json printed\n%s", global, out)
		}
		var rows []logJSONRow
		if err := json.Unmarshal([]byte(out), &rows); err != nil {
			t.Fatalf("factory log --json is not a JSON array of rows: %v\n%s", err, out)
		}

		t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
		shipped := t0.Add(50*time.Hour + 720300*time.Millisecond)
		cycle := shipped.Sub(t0).Seconds()
		want := []logJSONRow{
			{Item: "-", Steps: 1, First: 1, Retries: 0, CostUSD: 3.00, Seconds: 1800, Start: t0.Add(-time.Hour)},
			{Item: "T-1", Steps: 4, First: 3, Retries: 1, CostUSD: 4.90, Seconds: 2640.6, Start: t0, Shipped: &shipped, CycleSeconds: &cycle},
			{Item: "BUG-2", Steps: 2, First: 0, Retries: 2, CostUSD: 1.00, Seconds: 360, Start: t0.Add(30 * time.Minute)},
		}
		if len(rows) != len(want) {
			t.Fatalf("factory log --json printed %d rows, want %d:\n%s", len(rows), len(want), out)
		}
		near := func(a, b float64) bool { return a-b < 1e-6 && b-a < 1e-6 }
		for i, w := range want {
			g := rows[i]
			if g.Item != w.Item || g.Steps != w.Steps || g.First != w.First || g.Retries != w.Retries ||
				!near(g.CostUSD, w.CostUSD) || !near(g.Seconds, w.Seconds) || !g.Start.Equal(w.Start) {
				t.Errorf("row %d: %+v, want %+v", i, g, w)
			}
			if (g.Shipped == nil) != (w.Shipped == nil) || (g.Shipped != nil && !g.Shipped.Equal(*w.Shipped)) {
				t.Errorf("row %d (%s): shipped %v, want %v", i, g.Item, g.Shipped, w.Shipped)
			}
			if (g.CycleSeconds == nil) != (w.CycleSeconds == nil) || (g.CycleSeconds != nil && !near(*g.CycleSeconds, *w.CycleSeconds)) {
				t.Errorf("row %d (%s): cycle_seconds %v, want %v", i, g.Item, g.CycleSeconds, w.CycleSeconds)
			}
		}

		// The same rows the table printed, formatted the table's way.
		table, _ := logRun(t, bin, dir, "log")
		lines := strings.Split(strings.TrimSpace(table), "\n")
		if len(lines) != len(rows)+2 {
			t.Fatalf("the table has %d lines for %d JSON rows:\n%s", len(lines), len(rows), table)
		}
		for i, r := range rows {
			cyc := "-"
			if r.CycleSeconds != nil {
				cyc = time.Duration(*r.CycleSeconds * float64(time.Second)).Round(time.Minute).String()
			}
			fromJSON := fmt.Sprintf("%s %d %d %d %d $%.2f - - - %.0f %s", r.Item, r.Steps, r.First, r.Retries, r.Refused, r.CostUSD, r.Seconds, cyc) // the sample has no tokens
			if fromTable := strings.Join(strings.Fields(lines[i+1]), " "); fromTable != fromJSON {
				t.Errorf("table row %q, JSON row %q", fromTable, fromJSON)
			}
		}

		// A fresh clone has no run log: an empty report, not an error.
		fresh, path := logClone(t)
		empty := map[string]string{"log": "", "log --json": "[]", "--json log": "[]", "log --raw": ""}
		for args, wantOut := range empty {
			out, errOut := logRun(t, bin, fresh, strings.Fields(args)...)
			if errOut != "" {
				t.Errorf("factory %s with no run log wrote to stderr: %q", args, errOut)
			}
			if args == "log" {
				got := strings.Split(strings.TrimSpace(out), "\n")
				wantTable := []string{"ITEM STEPS FIRST RETRIES REFUSED COST IN CACHED OUT SECONDS CYCLE", "total 0 0/0 0 0 $0.00 - - - 0"}
				if len(got) != len(wantTable) || strings.Join(strings.Fields(got[0]), " ") != wantTable[0] ||
					strings.Join(strings.Fields(got[1]), " ") != wantTable[1] {
					t.Errorf("factory log with no run log printed\n%s\nwant the header and a zero totals line", out)
				}
				continue
			}
			if strings.TrimSpace(out) != wantOut {
				t.Errorf("factory %s with no run log printed %q, want %q", args, out, wantOut)
			}
		}
		if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
			t.Errorf("factory log made %s (stat: %v); it must stay read-only", filepath.Dir(path), err)
		}
	})

	t.Run("--raw with --json is a usage error", func(t *testing.T) {
		dir, _ := logRepo(t, logSample(t))
		for _, args := range [][]string{{"log", "--raw", "--json"}, {"--json", "log", "--raw"}} {
			out, errOut, err := logExec(bin, dir, args...)
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Errorf("factory %v: exit %v, want 1", args, err)
			}
			if out != "" || !strings.Contains(errOut, "usage: factory log") {
				t.Errorf("factory %v printed %q, stderr %q; want nothing and a usage line", args, out, errOut)
			}
		}
	})
}
