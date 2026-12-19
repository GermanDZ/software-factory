package dashboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

const boardAdapter = `items_dir: docs/work-items
base: origin/main
test_globs: ["*_test.go"]
decisions: docs/decisions
judges: [spec, owner, questions, tests]
forge: github
merge: self
order: [milestone, priority, id]
`

func boardItem(id, status, ms, prio, deps string) string {
	return "---\nid: " + id + "\ntitle: item " + id + "\nstatus: " + status + "\nkind: chore\npriority: " + prio + "\nmilestone: " + ms + "\ndepends_on: [" + deps + "]\nacceptance: [\"AC-1 works\"]\n---\n\n# " + id + "\n"
}

func boardDecision(id, status string) string {
	return "# " + id + " — call " + id + "\n\n**Date**: 2026-10-01\n\n**status**: " + status + "\n\n**Accepted by**: nobody yet.\n\n**Context**: x\n\n**Decision**: y\n\n**Supersedes**: nothing.\n"
}

// boardFix is the board's fixture: the clone, and what the test expects of
// it, decided from what the fixture wrote.
type boardFix struct {
	dir   string
	marks map[string]string // id: mark
	ms    map[string]string // id: milestone
	// spend is the run log's cost_usd per UTC day.
	spend map[string]float64
	total float64
	log   string
}

var (
	day1 = time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	day2 = time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
)

// boardRepo builds a bare origin and its clone, every commit dated:
//   - T-10..T-21 (M3) each filed done on 2026-10-01..12, one commit each;
//   - on day 1, T-1 (M1, later done), T-2 (M1, in flight on a pushed branch),
//     T-3 (M2 medium, ready), T-5 (M2, needs-person), T-6 (M1, parked),
//     T-7 (M1 low, ready), T-8 (M2 high, ready) filed;
//   - on day 2, T-4 (M2, blocked on T-3) filed, a nested file under an
//     item's directory added, and T-1 made done by a merged pull request #5;
//   - D-1..D-12 accepted by the owner judge, each verdict its own commit on
//     2026-10-15..26, and D-13 proposed;
//   - a run log with sessions on day 1 and day 2 and a start line.
func boardRepo(t *testing.T) *boardFix {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	f := &boardFix{dir: dir, marks: map[string]string{}, ms: map[string]string{}, spend: map[string]float64{}}
	run := func(when time.Time, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if args[0] == "init" || args[0] == "clone" {
			cmd.Dir = root
		}
		d := when.Format(time.RFC3339)
		cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+d, "GIT_AUTHOR_DATE="+d,
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func(when time.Time, msg string) {
		t.Helper()
		run(when, "add", "-A")
		run(when, "commit", "-qm", msg)
	}
	item := func(id, status, ms, prio, deps, mark string) {
		write(t, dir, "docs/work-items/"+id+".md", boardItem(id, status, ms, prio, deps))
		f.marks[id], f.ms[id] = mark, ms
	}
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	write(t, dir, ".claude/factory.yml", boardAdapter)
	write(t, dir, "README.md", "x\n")
	commit(time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC), "init")
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("T-%d", 10+i)
		item(id, "done", "M3", "medium", "", "done")
		commit(time.Date(2026, 10, 1+i, 10, 0, 0, 0, time.UTC), id+" done")
	}
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("D-%d", 1+i)
		when := time.Date(2026, 10, 15+i, 10, 0, 0, 0, time.UTC)
		write(t, dir, "docs/decisions/"+id+".md", strings.Replace(boardDecision(id, "accepted"), "nobody yet.", "owner judge, "+when.Format("2006-01-02")+", verdict docs/decisions/judgments/"+id+".md", 1))
		blob := run(when, "hash-object", "docs/decisions/"+id+".md")
		write(t, dir, "docs/decisions/judgments/"+id+".md", "---\njudge: owner\nverdict: accept\nsha: "+blob+"\n---\n\n## Reasons\n\n- fine\n")
		commit(when, id+" judged")
	}
	// T-22 was made done, then reopened and parked: no merged row, no done.
	item("T-22", "done", "M3", "medium", "", "parked")
	commit(time.Date(2026, 10, 13, 10, 0, 0, 0, time.UTC), "T-22 done")
	item("T-22", "parked", "M3", "medium", "", "parked")
	commit(time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC), "T-22 reopened")
	write(t, dir, "docs/decisions/D-13.md", boardDecision("D-13", "proposed"))
	item("T-1", "pending", "M1", "medium", "", "done")
	item("T-2", "pending", "M1", "medium", "", "flight")
	item("T-3", "pending", "M2", "medium", "", "ready")
	item("T-5", "pending", "M2", "high", "", "person")
	item("T-6", "parked", "M1", "medium", "", "parked")
	item("T-7", "pending", "M1", "low", "", "ready")
	item("T-8", "pending", "M2", "high", "", "ready")
	commit(day1, "file")
	// T-5: the spec judge kept it for the owner, the owner judge passed it to a person.
	blob := run(day1, "hash-object", "docs/work-items/T-5.md")
	write(t, dir, "docs/work-items/T-5/judgments/spec.md", "---\njudge: spec\nverdict: owner\nsha: "+blob+"\n---\n\n- the owner decides\n")
	write(t, dir, "docs/work-items/T-5/judgments/owner.md", "---\njudge: owner\nverdict: person\nsha: "+blob+"\n---\n\n- only a person can sign it\n")
	commit(day1, "T-5 person")
	run(day1, "push", "-q", "origin", "main")
	// T-2 is claimed and has work on a pushed branch.
	run(day1, "switch", "-q", "-c", "feat/T-2-y")
	write(t, dir, "docs/work-items/T-2.md", boardItem("T-2", "in-progress", "M1", "medium", ""))
	write(t, dir, "y.go", "package y\n")
	commit(day1, "feat(T-2): y")
	run(day1, "push", "-q", "-u", "origin", "feat/T-2-y")
	run(day1, "switch", "-q", "main")
	// Day 2: T-4 filed, a nested file, T-1 done through pull request #5.
	item("T-4", "pending", "M2", "medium", "T-3", "blocked")
	write(t, dir, "docs/work-items/T-10/notes.md", "# notes\n")
	commit(day2, "file T-4")
	run(day2, "switch", "-q", "-c", "feat/T-1-x")
	write(t, dir, "docs/work-items/T-1.md", boardItem("T-1", "done", "M1", "medium", ""))
	write(t, dir, "x.go", "package x\n")
	commit(day2.Add(-time.Hour), "feat(T-1): x")
	run(day2, "switch", "-q", "main")
	run(day2, "merge", "-q", "--no-ff", "-m", "Merge pull request #5 from o/feat/T-1-x", "feat/T-1-x")
	run(day2, "branch", "-qD", "feat/T-1-x")
	run(day2, "push", "-q", "origin", "main")

	// The run log: sessions on two days, a start line with no cost.
	type line struct {
		When time.Time
		Item string
		Cost float64
	}
	var b strings.Builder
	for _, l := range []line{{day1, "T-2", 1.25}, {day1.Add(3 * time.Hour), "T-2", 0.5}, {day2, "T-1", 2.0}, {day2.Add(time.Hour), "D-1", 0.75}} {
		fmt.Fprintf(&b, `{"time":%q,"item":%q,"step":"sf-build","attempt":1,"model":"opus","turns":3,"cost_usd":%v,"seconds":60,"outcome":"built"}`+"\n", l.When.Format(time.RFC3339), l.Item, l.Cost)
		f.spend[l.When.Format("2006-01-02")] += l.Cost
		f.total += l.Cost
	}
	fmt.Fprintf(&b, `{"time":%q,"item":"T-2","step":"sf-build","attempt":2,"model":"opus","outcome":"started","pid":1}`+"\n", day2.Add(2*time.Hour).Format(time.RFC3339))
	f.log = filepath.Join(dir, ".git", "factory", "runs.jsonl")
	write(t, dir, ".git/factory/runs.jsonl", b.String())
	return f
}

// boardRun runs the real binary in the fixture with env added, under a
// timeout, and returns its stdout.
func boardRun(t *testing.T, f *boardFix, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command(factoryBinary(t), append([]string{"--repo", f.dir}, args...)...)
	cmd.Dir = f.dir
	cmd.Env = append(append(dashEnv(f.dir), "TZ=UTC"), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("factory %v: %v\n%s", args, err, errb.String())
		}
	case <-time.After(60 * time.Second):
		cmd.Process.Kill()
		t.Fatalf("factory %v did not return within 60s", args)
	}
	return out.String()
}

var (
	groupRe     = regexp.MustCompile(`data-milestone="([^"]+)"`)
	tableRe     = regexp.MustCompile(`(?s)<table data-list="([a-z]+)">(.*?)</table>`)
	rowIDRe     = regexp.MustCompile(`<tr data-id="([^"]+)"`)
	rowCostRe   = regexp.MustCompile(`<tr data-id="([^"]+)" data-cost="([^"]+)"`)
	countRe     = regexp.MustCompile(`data-count="([a-z]+)"><b>(\d+)<`)
	spendRe     = regexp.MustCompile(`data-spend="([^"]+)"`)
	svgRe       = regexp.MustCompile(`(?s)<svg[^>]*data-chart="([a-z]+)".*?</svg>`)
	dayTotalsRe = regexp.MustCompile(`data-day="([0-9-]+)" data-filed="(\d+)" data-done="(\d+)"`)
	dayUSDRe    = regexp.MustCompile(`data-day="([0-9-]+)" data-usd="([0-9.]+)"`)
)

// tables are the page's lists by name, each its rows' ids in order.
func tables(page string) map[string][]string {
	out := map[string][]string{}
	for _, m := range tableRe.FindAllStringSubmatch(page, -1) {
		out[m[1]] = []string{}
		for _, r := range rowIDRe.FindAllStringSubmatch(m[2], -1) {
			out[m[1]] = append(out[m[1]], r[1])
		}
	}
	return out
}

func TestBoard(t *testing.T) {
	t.Parallel()
	t.Run("T-132 AC-1: factory board --out writes one HTML file where every item is one square in its milestone's group with its state's mark, and without --out writes the same page to stdout", func(t *testing.T) {
		t.Parallel()
		f := boardRepo(t)
		out := filepath.Join(t.TempDir(), "board.html")
		var file []byte
		var stdout string
		for try := 0; try < 2; try++ {
			if s := boardRun(t, f, nil, "board", "--out", out); s != "" {
				t.Fatalf("board --out printed on stdout: %q", s)
			}
			var err error
			if file, err = os.ReadFile(out); err != nil {
				t.Fatal(err)
			}
			stdout = boardRun(t, f, nil, "board")
			if string(file) == stdout || !strings.Contains(stdout, "read "+time.Now().UTC().Format("2006-01-02")) {
				break // a run across midnight reads again, once
			}
		}
		page := string(file)
		if !strings.HasPrefix(page, "<!doctype html>") || !strings.Contains(page, "</html>") {
			t.Fatalf("not one HTML page:\n%.300s", page)
		}
		if stdout != page {
			t.Errorf("stdout differs from the --out file")
		}
		// Each item's entry sits in the group opened last before it, under
		// the heading its mark reads as since D-203 §3 (T-133).
		groups := groupRe.FindAllStringSubmatchIndex(page, -1)
		seen := map[string]int{}
		sectionOf := map[string]string{"done": "ready", "flight": "progress", "ready": "coming", "blocked": "held", "person": "held", "parked": "held", "unready": "coming"}
		for _, m := range entryRe.FindAllStringSubmatchIndex(page, -1) {
			id, section := page[m[2]:m[3]], page[m[4]:m[5]]
			seen[id]++
			group := ""
			for _, g := range groups {
				if g[0] < m[0] {
					group = page[g[2]:g[3]]
				}
			}
			if want := sectionOf[f.marks[id]]; section != want {
				t.Errorf("%s: under %q, want %q (its mark %s)", id, section, want, f.marks[id])
			}
			if want := f.ms[id]; group != want {
				t.Errorf("%s: in group %q, want %q", id, group, want)
			}
		}
		for id := range f.marks {
			if seen[id] != 1 {
				t.Errorf("%s: %d entries, want 1", id, seen[id])
			}
		}
		for id := range seen {
			if _, ok := f.marks[id]; !ok {
				t.Errorf("an entry for %s, which is no item", id)
			}
		}
		if got := len(groups); got != 3 {
			t.Errorf("%d milestone groups, want 3 (M1, M2, M3)", got)
		}
	})

	t.Run("T-132 AC-2: the page holds the counts by state, the session spend summed from the run log, the running totals of items filed and done per day and the spend per day, each day's sum equal to the run log's cost_usd that day, as inline svg", func(t *testing.T) {
		t.Parallel()
		f := boardRepo(t)
		page := boardRun(t, f, nil, "board")
		want := map[string]int{}
		for _, m := range f.marks {
			want[m]++
		}
		counts := map[string]int{}
		for _, m := range countRe.FindAllStringSubmatch(page, -1) {
			var n int
			fmt.Sscan(m[2], &n)
			counts[m[1]] = n
		}
		for _, m := range []string{"done", "flight", "ready", "blocked", "person", "parked"} {
			if counts[m] != want[m] {
				t.Errorf("count %s = %d, want %d", m, counts[m], want[m])
			}
		}
		if m := spendRe.FindStringSubmatch(page); m == nil || m[1] != fmt.Sprintf("%.2f", f.total) {
			t.Errorf("spend %v, want %.2f", m, f.total)
		}
		charts := map[string]string{}
		for _, m := range svgRe.FindAllStringSubmatch(page, -1) {
			charts[m[1]] = m[0]
		}
		if charts["totals"] == "" || charts["spend"] == "" {
			t.Fatalf("the two charts are not inline <svg> elements: %d found", len(charts))
		}
		totals := map[string][2]string{}
		for _, m := range dayTotalsRe.FindAllStringSubmatch(charts["totals"], -1) {
			totals[m[1]] = [2]string{m[2], m[3]}
		}
		// 12 items filed done in October, T-22 filed done and reopened (filed,
		// not done); 7 filed on day 1 (the nested
		// file and the branch's are no filing), T-4 on day 2, T-1 done on
		// day 2 by its merge.
		for d, w := range map[string][2]string{
			"2026-10-01": {"1", "1"}, "2026-10-12": {"12", "12"}, "2026-10-31": {"13", "12"},
			"2026-11-01": {"20", "12"}, "2026-11-02": {"21", "13"},
		} {
			if totals[d] != w {
				t.Errorf("totals on %s = %v, want filed %s done %s", d, totals[d], w[0], w[1])
			}
		}
		if _, ok := totals["2026-09-30"]; ok {
			t.Errorf("the chart starts before the first filing")
		}
		usd := map[string]string{}
		for _, m := range dayUSDRe.FindAllStringSubmatch(charts["spend"], -1) {
			usd[m[1]] = m[2]
		}
		if len(usd) != len(totals) {
			t.Errorf("%d spend days, %d total days", len(usd), len(totals))
		}
		for d, got := range usd {
			if want := fmt.Sprintf("%.2f", f.spend[d]); got != want {
				t.Errorf("spend on %s = %s, want %s (the run log's)", d, got, want)
			}
		}
		if usd["2026-11-01"] != "1.75" || usd["2026-11-02"] != "2.75" {
			t.Errorf("spend by day: %v", usd)
		}
	})

	t.Run("T-132 AC-3: the page lists the open queue in factory next's order with status --json's estimates, the 10 latest merged items newest first, and the 10 latest decisions in factory decisions' order", func(t *testing.T) {
		t.Parallel()
		f := boardRepo(t)
		page := boardRun(t, f, nil, "board")
		lists := tables(page)
		// D-13 proposed, then the ready items by milestone, priority, id.
		if want := []string{"D-13", "T-7", "T-8", "T-3"}; !slices.Equal(lists["open"], want) {
			t.Errorf("open queue %v, want %v", lists["open"], want)
		}
		next := strings.TrimSpace(boardRun(t, f, nil, "--offline", "next"))
		if len(lists["open"]) == 0 || lists["open"][0] != next {
			t.Errorf("queue's first %v, factory next %q", lists["open"], next)
		}
		var rows []struct {
			ID       string `json:"id"`
			Estimate *struct {
				CostUSD float64 `json:"cost_usd"`
			} `json:"estimate"`
		}
		if err := json.Unmarshal([]byte(boardRun(t, f, nil, "--offline", "--json", "status", "--all")), &rows); err != nil {
			t.Fatal(err)
		}
		est := map[string]string{}
		for _, r := range rows {
			if r.Estimate != nil {
				est[r.ID] = fmt.Sprintf("%.2f", r.Estimate.CostUSD)
			}
		}
		_, open, _ := strings.Cut(page, `data-list="open"`)
		open, _, _ = strings.Cut(open, "</table>")
		costs := rowCostRe.FindAllStringSubmatch(open, -1)
		if len(costs) != len(lists["open"]) {
			t.Fatalf("queue rows with a cost: %d of %d", len(costs), len(lists["open"]))
		}
		for _, m := range costs {
			want, ok := est[m[1]]
			if !ok {
				want = "-"
			}
			if m[2] != want {
				t.Errorf("%s: cost %s, status --json says %s", m[1], m[2], want)
			}
		}
		if est["T-7"] == "" {
			t.Errorf("status --json gives T-7 no estimate: %v", est)
		}
		if want := []string{"T-1", "T-21", "T-20", "T-19", "T-18", "T-17", "T-16", "T-15", "T-14", "T-13"}; !slices.Equal(lists["merged"], want) {
			t.Errorf("merged %v, want %v", lists["merged"], want)
		}
		if !strings.Contains(page, "T-1 <span class=\"muted\">#5</span>") {
			t.Errorf("T-1's row does not name pull request #5")
		}
		var calls []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(boardRun(t, f, nil, "--offline", "decisions", "--json")), &calls); err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, c := range calls[:10] {
			want = append(want, c.ID)
		}
		if !slices.Equal(lists["decisions"], want) || want[0] != "D-12" {
			t.Errorf("decisions %v, factory decisions' first 10 %v", lists["decisions"], want)
		}
	})

	t.Run("T-132 AC-4: the page loads nothing from outside itself and defines light and dark colours", func(t *testing.T) {
		t.Parallel()
		f := boardRepo(t)
		selfContained(t, boardRun(t, f, nil, "board"))
	})

	t.Run("T-132 AC-4: factory board starts no server, writes no run log line and asks no forge", func(t *testing.T) {
		t.Parallel()
		f := boardRepo(t)
		bin := filepath.Join(filepath.Dir(f.dir), "bin")
		marker := filepath.Join(filepath.Dir(f.dir), "marker")
		script := "#!/bin/sh\necho \"$0 $*\" >> " + marker + "\nexit 1\n"
		write(t, bin, "gh", script)
		write(t, bin, "usage", script)
		for _, p := range []string{"gh", "usage"} {
			os.Chmod(filepath.Join(bin, p), 0o755)
		}
		before, err := os.ReadFile(f.log)
		if err != nil {
			t.Fatal(err)
		}
		// Prove the fake gh is the one a forge read would run.
		boardRun(t, f, []string{"FACTORY_BLOCK_USD=1", "FACTORY_USAGE_COMMAND=" + filepath.Join(bin, "usage")}, "status")
		if _, err := os.Stat(marker); err != nil {
			t.Fatalf("the fixture's gh is not reached by an online status: %v", err)
		}
		os.Remove(marker)
		page := boardRun(t, f, []string{"FACTORY_BLOCK_USD=1", "FACTORY_USAGE_COMMAND=" + filepath.Join(bin, "usage")}, "board", "--out", filepath.Join(t.TempDir(), "b.html"))
		if page != "" {
			t.Errorf("board --out printed %q", page)
		}
		if b, err := os.ReadFile(marker); err == nil {
			t.Errorf("board ran the forge or the usage command:\n%s", b)
		}
		after, err := os.ReadFile(f.log)
		if err != nil || !bytes.Equal(before, after) {
			t.Errorf("the run log changed (%v)", err)
		}
	})
}

// selfContained fails when page loads anything from outside itself or
// lacks light and dark colours (T-132 AC-4, and T-133 AC-4 on its page).
func selfContained(t *testing.T, page string) {
	t.Helper()
	for _, re := range []string{`(?i)<script[^>]*\bsrc`, `(?i)<link\b`, `(?i)@import`, `(?i)url\(\s*['"]?\s*(https?:|//)`} {
		if m := regexp.MustCompile(re).FindString(page); m != "" {
			t.Errorf("the page loads from outside: %q", m)
		}
	}
	for _, s := range []string{"prefers-color-scheme: light", "prefers-color-scheme: dark"} {
		if !strings.Contains(page, s) {
			t.Errorf("no %q", s)
		}
	}
}

func TestBoardMarks(t *testing.T) {
	t.Parallel()
	t.Run("T-132 AC-1: every item state has a mark and the six named states theirs", func(t *testing.T) {
		t.Parallel()
		for _, n := range state.Names() {
			m := markOf(state.State{State: n, Next: "sf-build"})
			none := n == state.Try || n == state.Proposed || n == state.Judged || n == state.Decided
			if none != (m == "") {
				t.Errorf("%s: mark %q", n, m)
			}
			if m != "" && !slices.Contains(Marks, m) {
				t.Errorf("%s: mark %q is not in the legend", n, m)
			}
		}
		for n, want := range map[state.Name]string{state.Done: "done", state.Building: "flight", state.Shipped: "flight", state.Ready: "ready", state.Blocked: "blocked", state.NeedsPerson: "person", state.Parked: "parked", state.Unready: "unready"} {
			if got := markOf(state.State{State: n}); got != want {
				t.Errorf("%s: %q, want %q", n, got, want)
			}
		}
		if got := markOf(state.State{State: state.NeedsOwner, Next: "owner"}); got != "person" {
			t.Errorf("needs-owner with no owner judge: %q, want person", got)
		}
	})
}
