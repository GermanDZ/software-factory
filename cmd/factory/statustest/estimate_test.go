package statustest

import (
	"encoding/json"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func estItem(id, status, kind, priority string) string {
	return "---\nid: " + id + "\ntitle: " + id + "\nstatus: " + status + "\nkind: " + kind + "\npriority: " + priority + "\nacceptance: [\"AC-1 it works\"]\n---\n"
}

func TestStatusEstimates(t *testing.T) {
	t.Parallel()
	dir := clone(t, map[string]string{
		"docs/work-items/T-1.md":   estItem("T-1", "pending", "feature", "high"),
		"docs/work-items/T-3.md":   estItem("T-3", "pending", "chore", "low"),
		"docs/work-items/BUG-1.md": estItem("BUG-1", "pending", "bug", "medium"),
		"docs/work-items/T-7.md":   estItem("T-7", "done", "feature", "low"),
		"docs/work-items/T-8.md":   estItem("T-8", "done", "feature", "low"),
		"docs/work-items/BUG-8.md": estItem("BUG-8", "done", "bug", "low"),
	})
	sh(t, dir, "git", "switch", "-q", "-c", "fix/BUG-1-claimed")
	write(t, dir, "docs/work-items/BUG-1.md", estItem("BUG-1", "in-progress", "bug", "medium"))
	sh(t, dir, "git", "commit", "-qam", "claim BUG-1")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "fix/BUG-1-claimed")
	sh(t, dir, "git", "switch", "-q", "main")
	cfg := filepath.Join(t.TempDir(), "factory.yml")
	write(t, filepath.Dir(cfg), "factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\njudges: [questions, tests]\nbudget: {hourly_usd: 5, daily_usd: 40}\n")

	old := time.Now().Add(-48 * time.Hour)
	var log strings.Builder
	add := func(min int, item, step string, attempt int, cost float64, extra map[string]any) {
		e := map[string]any{"time": old.Add(time.Duration(min) * time.Minute), "item": item, "step": step, "attempt": attempt, "cost_usd": cost, "seconds": 60, "outcome": "advanced"}
		for k, v := range extra {
			e[k] = v
		}
		b, _ := json.Marshal(e)
		log.Write(append(b, '\n'))
	}
	add(0, "T-8", "plan", 1, 1, nil)
	add(1, "T-7", "plan", 1, 3, nil) // feature plan: median of $1 and $3 is $2
	add(2, "T-8", "build", 1, 1, map[string]any{"outcome": "retry"})
	add(3, "T-8", "build", 2, 0.5, nil) // one run with its retry: $1.50
	add(4, "T-7", "build", 1, 0, map[string]any{"outcome": "stuck", "api_error": 429})
	add(5, "T-7", "build", 1, 4, nil) // feature build: median of $1.50 and $4 is $2.75; the refusal is left out
	add(6, "T-8", "judge-tests", 1, 0.5, nil)
	add(7, "T-8", "ship", 1, 1, nil)
	add(8, "BUG-8", "build", 1, 1, nil)
	add(9, "BUG-8", "judge-tests", 1, 0.25, nil)
	add(10, "BUG-8", "ship", 1, 0.75, nil)
	write(t, dir, ".git/factory/runs.jsonl", log.String())

	t.Run("T-032 AC-4: factory status --json gives each open item the sum of its kind's step medians on its pass path and a due date from the queue order and the budgets; a kind with no entries for a step reads from all kinds and says so", func(t *testing.T) {
		before := time.Now()
		out, errs, code := cliRun(t, dir, cfg, "--json", "status", "--all")
		if code != 0 {
			t.Fatalf("status: exit %d: %s", code, errs)
		}
		var rows []struct {
			ID       string `json:"id"`
			State    string `json:"state"`
			Estimate *struct {
				CostUSD  float64   `json:"cost_usd"`
				Seconds  float64   `json:"seconds"`
				Due      time.Time `json:"due"`
				Steps    []string  `json:"steps"`
				AllKinds []string  `json:"all_kinds"`
			} `json:"estimate"`
		}
		if err := json.Unmarshal([]byte(out), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, out)
		}
		by := map[string]int{}
		for i, r := range rows {
			by[r.ID] = i
		}
		get := func(id string) (float64, time.Time, []string, []string) {
			r := rows[by[id]]
			if r.Estimate == nil {
				t.Fatalf("%s (%s) has no estimate:\n%s", id, r.State, out)
			}
			return r.Estimate.CostUSD, r.Estimate.Due, r.Estimate.Steps, r.Estimate.AllKinds
		}
		near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

		// BUG-1, claimed: build $1 + judge-tests $0.25 + ship $0.75.
		bc, bdue, bsteps, ball := get("BUG-1")
		if !near(bc, 2) || strings.Join(bsteps, ",") != "build,judge-tests,ship" || len(ball) != 0 {
			t.Errorf("BUG-1: $%v %v %v, want $2 over build, judge-tests, ship from bugs", bc, bsteps, ball)
		}
		// T-1, a ready feature: plan $2 + build $2.75 + judge-tests $0.50 + ship $1.
		fc, fdue, fsteps, _ := get("T-1")
		if !near(fc, 6.25) || strings.Join(fsteps, ",") != "plan,build,judge-tests,ship" {
			t.Errorf("T-1: $%v %v, want $6.25 over plan, build, judge-tests, ship", fc, fsteps)
		}
		// T-3, a chore no entry is of: every kind's medians, and it says so.
		cc, cdue, _, call := get("T-3")
		if !near(cc, 1.5+0.375+0.875) || strings.Join(call, ",") != "build,judge-tests,ship" {
			t.Errorf("T-3: $%v from all kinds for %v, want $2.75 and every step listed", cc, call)
		}
		// The queue: BUG-1 in flight first, from now, three minutes of
		// sessions; then T-1, whose build has no room in the hour beside
		// BUG-1's $2 and T-1's plan until BUG-1's first step leaves it; then T-3.
		if bdue.Before(before.Add(3*time.Minute)) || bdue.After(time.Now().Add(3*time.Minute)) {
			t.Errorf("BUG-1 due %v, want three minutes from now", bdue)
		}
		if !fdue.After(before.Add(59*time.Minute)) || !cdue.After(fdue) {
			t.Errorf("T-1 due %v, T-3 due %v: want T-1 an hour out at least (the hourly budget binds), T-3 after it", fdue, cdue)
		}
		if rows[by["T-8"]].Estimate != nil {
			t.Errorf("a done item has an estimate")
		}

		header, trows := cliTable(t, cliOK(t, dir, cfg, "status", "--all"))
		if strings.Join(header, " ") != "ID STATE NEXT BRANCH COST DUE DETAIL" {
			t.Errorf("header %q", header)
		}
		table := cliOK(t, dir, cfg, "status", "--all")
		for _, want := range []string{"$2.00", "$6.25", "$2.75", "estimate from all kinds: build,judge-tests,ship"} {
			if !strings.Contains(table, want) {
				t.Errorf("the table lacks %q:\n%s", want, table)
			}
		}
		for _, r := range trows {
			if r[0] == "BUG-1" && (len(r) < 6 || r[4] != "$2.00") {
				t.Errorf("BUG-1's row %q, want COST $2.00 after its branch", r)
			}
		}
	})

	t.Run("with no run log every estimate is a dash", func(t *testing.T) {
		d2, cfg2 := cliRepo(t, nil)
		_, rows := cliTable(t, cliOK(t, d2, cfg2, "status"))
		if len(rows) != 1 || rows[0][4] != "-" || rows[0][5] != "-" {
			t.Errorf("rows %q, want COST and DUE dashes", rows)
		}
	})
}
