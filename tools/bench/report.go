package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/runner"
)

// Report is report.json: what the factory shipped and spent, folded from the
// generated repository's run log by runner.Report, beside the result's own
// tests and the holdout's checks (D-019 §3). Nothing in the engine reads it.
type Report struct {
	Benchmark      string              `json:"benchmark"`
	FactoryVersion string              `json:"factory_version"`
	Started        time.Time           `json:"started"`
	Finished       time.Time           `json:"finished"`
	BudgetUSD      float64             `json:"budget_usd"`
	Models         map[string][]string `json:"models"` // each step's distinct models, from the log
	Items          []runner.Row        `json:"items"`
	Total          runner.Row          `json:"total"`
	OwnTests       *OwnTests           `json:"own_tests"`
	Holdout        *Holdout            `json:"holdout"`
	Error          string              `json:"error,omitempty"`
}

// OwnTests is the result's gate command and, for a Go module, its test
// count from go test -json (D-031). Passed and Total are nil with no count.
type OwnTests struct {
	Command string `json:"command"`
	Exit    int    `json:"exit"`
	Passed  *int   `json:"passed"`
	Total   *int   `json:"total"`
	Tail    string `json:"tail"`
}

// Check is one of the holdout's checks, by its TAP number.
type Check struct {
	N    int    `json:"n"`
	Name string `json:"name"`
	Pass bool   `json:"pass"`
}

// Holdout is what the holdout's TAP said: Total is its plan's N, and a
// check it never reported is a failed one (D-030 §5).
type Holdout struct {
	Passed int     `json:"passed"`
	Total  int     `json:"total"`
	Checks []Check `json:"checks"`
	Exit   int     `json:"exit"`
	Error  string  `json:"error,omitempty"`
}

var (
	planRe = regexp.MustCompile(`^1\.\.(\d+)`)
	tapRe  = regexp.MustCompile(`^(not )?ok\b\s*(\d+)?\s*(?:-\s*)?(.*)$`)
)

// parseTAP reads a holdout's stdout: the plan line 1..N and its ok and not
// ok lines; comments, other lines and numbers outside the plan are ignored.
func parseTAP(out string) Holdout {
	var h Holdout
	got := map[int]Check{}
	plan, next := -1, 1
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if m := planRe.FindStringSubmatch(line); m != nil && plan < 0 {
			plan, _ = strconv.Atoi(m[1])
			continue
		}
		m := tapRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n := next
		if m[2] != "" {
			n, _ = strconv.Atoi(m[2])
		}
		next = n + 1
		if _, seen := got[n]; !seen {
			got[n] = Check{N: n, Name: strings.TrimSpace(m[3]), Pass: m[1] == ""}
		}
	}
	if plan < 0 {
		h.Error = "no TAP plan line (1..N)"
		return h
	}
	h.Total = plan
	var missing []string
	for n := 1; n <= plan; n++ {
		c, ok := got[n]
		if !ok {
			c = Check{N: n, Name: "(not reported)"}
			missing = append(missing, strconv.Itoa(n))
		}
		if c.Pass {
			h.Passed++
		}
		h.Checks = append(h.Checks, c)
	}
	if len(missing) > 0 {
		h.Error = "checks not reported, counted as failed: " + strings.Join(missing, ", ")
	}
	return h
}

// runHoldout runs <dir>/run <result> from dir, with BENCH_SCRATCH outside the
// result, and kills its whole process group at the timeout.
func runHoldout(env []string, dir, result, scratch string, timeout time.Duration, stderr io.Writer) *Holdout {
	run := filepath.Join(dir, "run")
	if fi, err := os.Stat(run); err != nil || fi.Mode()&0o111 == 0 {
		return &Holdout{Exit: -1, Error: "no executable " + run}
	}
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		return &Holdout{Exit: -1, Error: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, run, result)
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(environ.Of(env)), "BENCH_SCRATCH="+scratch)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, stderr
	err := cmd.Run()
	h := parseTAP(out.String())
	h.Exit = exitCode(err)
	if ctx.Err() != nil {
		h.Error = strings.TrimSpace(fmt.Sprintf("timed out after %s; %s", timeout, h.Error))
	} else if err != nil && h.Exit < 0 {
		h.Error = strings.TrimSpace(err.Error() + "; " + h.Error)
	}
	return &h
}

// ownTests runs the result's gate command, and counts go test -json's
// results when the result is a Go module (D-031).
func ownTests(env []string, result string) *OwnTests {
	o := &OwnTests{Exit: -1}
	b, err := os.ReadFile(filepath.Join(result, adapter.DefaultPath))
	if err != nil {
		o.Tail = "no " + adapter.DefaultPath + " in the result"
		return o
	}
	a, err := adapter.Parse(b, adapter.DefaultPath)
	if err != nil {
		o.Tail = err.Error()
		return o
	}
	if o.Command = a.Commands["gate"]; o.Command == "" {
		o.Tail = "no gate command in the result's adapter"
		return o
	}
	cmd := environ.Command(env, "sh", "-c", o.Command)
	cmd.Dir = result
	out, err := cmd.CombinedOutput()
	o.Exit, o.Tail = exitCode(err), tail(string(out), 20)
	if _, err := os.Stat(filepath.Join(result, "go.mod")); err == nil {
		cmd := environ.Command(env, "go", "test", "-json", "./...")
		cmd.Dir = result
		js, _ := cmd.Output()
		passed, total := 0, 0
		dec := json.NewDecoder(bytes.NewReader(js))
		for {
			var ev struct{ Action, Test string }
			if dec.Decode(&ev) != nil {
				break
			}
			if ev.Test != "" && (ev.Action == "pass" || ev.Action == "fail") {
				total++
				if ev.Action == "pass" {
					passed++
				}
			}
		}
		o.Passed, o.Total = &passed, &total
	}
	return o
}

func exitCode(err error) int {
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee) && ee.ExitCode() >= 0:
		return ee.ExitCode()
	}
	return -1
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// fold fills the report's rows, totals and models from the run log.
func (r *Report) fold(entries []runner.Entry) {
	r.Items = runner.Report(entries)
	r.Total = runCycle(runner.Totals(r.Items), r.Items)
	r.Models = map[string][]string{}
	for _, e := range entries {
		if e.Model != "" && !contains(r.Models[e.Step], e.Model) {
			r.Models[e.Step] = append(r.Models[e.Step], e.Model)
		}
	}
}

// runCycle gives the total the run's cycle time: from its first session to
// the end of its last ship that advanced, none when nothing shipped. Rows are
// ordered by first session, so the first row's start is the run's.
func runCycle(t runner.Row, rows []runner.Row) runner.Row {
	for _, r := range rows {
		if r.Shipped != nil && (t.Shipped == nil || r.Shipped.After(*t.Shipped)) {
			s := *r.Shipped
			t.Shipped = &s
		}
	}
	if len(rows) > 0 {
		t.Start = rows[0].Start
	}
	if t.Shipped != nil {
		c := t.Shipped.Sub(t.Start).Seconds()
		t.CycleSeconds = &c
	}
	return t
}

// cycle prints a cycle time to the second, or a dash when there is none.
func cycle(s *float64) string {
	if s == nil {
		return "-"
	}
	return time.Duration(*s * float64(time.Second)).Round(time.Second).String()
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// write is report.json in out.
func (r *Report) write(out string) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "report.json"), append(b, '\n'), 0o644)
}

// print is the table: factory log's columns per item and in total, then
// the version, the models, and own tests beside the holdout on one line.
func (r *Report) print(w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ITEM\tSTEPS\tFIRST\tRETRIES\tREFUSED\tCOST\tCYCLE")
	for _, row := range r.Items {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t$%.2f\t%s\n", row.Item, row.Steps, row.First, row.Retries, row.Refused, row.CostUSD, cycle(row.CycleSeconds))
	}
	t := r.Total
	fmt.Fprintf(tw, "%s\t%d\t%d/%d\t%d\t%d\t$%.2f\t%s\n", t.Item, t.Steps, t.First, t.Steps, t.Retries, t.Refused, t.CostUSD, cycle(t.CycleSeconds))
	if err := tw.Flush(); err != nil {
		return err
	}
	bw := bufio.NewWriter(w)
	if t.Retries > 0 {
		fmt.Fprintln(bw, "* an item with retries reads high in cost until BUG-009 lands in the factory measured")
	}
	fmt.Fprintf(bw, "factory %s\n", r.FactoryVersion)
	var names []string
	for s := range r.Models {
		names = append(names, s)
	}
	sort.Strings(names)
	var ms []string
	for _, s := range names {
		ms = append(ms, s+" "+strings.Join(r.Models[s], "+"))
	}
	fmt.Fprintf(bw, "models: %s\n", strings.Join(ms, ", "))
	own, hold := "-", "-"
	if o := r.OwnTests; o != nil {
		switch {
		case o.Total != nil:
			own = fmt.Sprintf("%d/%d", *o.Passed, *o.Total)
		case o.Exit == 0:
			own = "pass"
		case o.Command != "":
			own = "fail"
		}
	}
	if h := r.Holdout; h != nil {
		hold = fmt.Sprintf("%d/%d", h.Passed, h.Total)
	}
	fmt.Fprintf(bw, "own tests  %s  holdout  %s\n", own, hold)
	if r.Error != "" {
		fmt.Fprintf(bw, "error: %s\n", r.Error)
	}
	return bw.Flush()
}
