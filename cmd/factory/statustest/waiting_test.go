package statustest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// waitItem is an item with AC-2 marked [tried], at the status given.
func waitItem(id, status string) string {
	return "---\nid: " + id + "\ntitle: \"" + id + " title\"\nstatus: " + status + "\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 it works\"\n  - \"AC-2 [tried] drive it and say it feels right\"\n---\n\n# " + id + "\n"
}

// waitRepo is a clone whose base holds, all dated relative to now:
// T-2 made done by a --no-ff merge at now-10d-1h (its branch commit older
// still, a later done edit newer), T-1 made done by a direct commit at
// now-3d-1h, both with an open [tried] AC-2; T-3 pending, whose spec judge
// kept it for the owner and whose owner verdict, committed at now-5d-1h,
// is person; and T-4 pending with no verdict. It returns the clone and the
// moments T-2, T-1 and T-3 began to wait.
func waitRepo(t *testing.T) (dir string, t2, t1, t3 time.Time) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	day := 24 * time.Hour
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir = filepath.Join(root, "repo")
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
	write := func(path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(when time.Time, msg string) {
		t.Helper()
		run(when, "add", "-A")
		run(when, "commit", "-qm", msg)
	}
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)

	write(".claude/factory.yml", "forge: none\njudges: [spec, owner]\ntest_globs: [\"*_test.go\"]\n")
	write("docs/work-items/T-1.md", waitItem("T-1", "pending"))
	write("docs/work-items/T-2.md", waitItem("T-2", "pending"))
	t3item := "---\nid: T-3\ntitle: \"T-3 title\"\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n"
	write("docs/work-items/T-3.md", t3item)
	write("docs/work-items/T-4.md", strings.ReplaceAll(t3item, "T-3", "T-4"))
	commit(now.Add(-20*day), "init")

	// T-2 is made done on a branch, merged with --no-ff: the merge commit
	// on main's first-parent line is the moment.
	t2 = now.Add(-10*day - time.Hour)
	run(now, "switch", "-q", "-c", "feat/x")
	write("docs/work-items/T-2.md", waitItem("T-2", "done"))
	commit(now.Add(-12*day), "T-2 done")
	run(now, "switch", "-q", "main")
	run(t2, "merge", "-q", "--no-ff", "-m", "Merge pull request #1 from feat/x", "feat/x")

	// T-3's spec judge kept it for the owner; the owner judge passed it on.
	blob := run(now, "hash-object", "docs/work-items/T-3.md")
	write("docs/work-items/T-3/judgments/spec.md", "---\njudge: spec\nverdict: owner\nsha: "+blob+"\n---\n\n- the owner decides\n")
	commit(now.Add(-8*day), "T-3 spec owner")
	t3 = now.Add(-5*day - time.Hour)
	write("docs/work-items/T-3/judgments/owner.md", "---\njudge: owner\nverdict: person\nsha: "+blob+"\n---\n\n- only a person can sign it\n")
	commit(t3, "T-3 owner person")

	// T-1 is made done later, straight on main.
	t1 = now.Add(-3*day - time.Hour)
	write("docs/work-items/T-1.md", waitItem("T-1", "done"))
	commit(t1, "T-1 done")

	// A later edit that keeps T-2 done does not restart its wait.
	write("docs/work-items/T-2.md", strings.Replace(waitItem("T-2", "done"), "T-2 title", "T-2 retitled", 1))
	commit(now.Add(-2*day), "T-2 retitled")
	run(now, "push", "-q", "origin", "main")
	return dir, t2, t1, t3
}

// lineOf is the first line of out that starts with id and holds part.
func lineOf(out, id, part string) (int, string) {
	for i, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, id+" ") && strings.Contains(l, part) {
			return i, l
		}
	}
	return -1, ""
}

func TestWaiting(t *testing.T) {
	t.Parallel()
	t.Run("T-089 AC-1: factory status prints each try row's age from the commit that made its item done, the older row first", func(t *testing.T) {
		t.Parallel()
		dir, _, _, _ := waitRepo(t)
		out := factory(t, dir, "status")
		i2, row2 := lineOf(out, "T-2", "try: ")
		i1, row1 := lineOf(out, "T-1", "try: ")
		if i2 < 0 || i1 < 0 {
			t.Fatalf("no try rows for T-1 and T-2:\n%s", out)
		}
		if !strings.Contains(row2, "waiting: 10d") {
			t.Errorf("T-2's try row does not read waiting: 10d (the merge that made it done):\n%s", row2)
		}
		if !strings.Contains(row1, "waiting: 3d") {
			t.Errorf("T-1's try row does not read waiting: 3d:\n%s", row1)
		}
		if i2 > i1 {
			t.Errorf("T-2, waiting longer, comes after T-1:\n%s", out)
		}
	})

	t.Run("T-089 AC-2: a needs-person row's age is from the commit that wrote its verdict, and --json carries waiting_since on person rows only", func(t *testing.T) {
		t.Parallel()
		dir, t2, _, t3 := waitRepo(t)
		out := factory(t, dir, "status")
		i3, row3 := lineOf(out, "T-3", "")
		if i3 < 0 || !strings.Contains(row3, "needs-person") || !strings.Contains(row3, "waiting: 5d") {
			t.Fatalf("T-3 does not read needs-person with waiting: 5d:\n%s", out)
		}
		// The needs-person row sits among the person's rows by age:
		// after T-2 (10d), before T-1 (3d).
		if i2, _ := lineOf(out, "T-2", "try: "); i2 > i3 {
			t.Errorf("T-3 (5d) comes before T-2 (10d):\n%s", out)
		}
		if i1, _ := lineOf(out, "T-1", "try: "); i1 < i3 {
			t.Errorf("T-1 (3d) comes before T-3 (5d):\n%s", out)
		}

		js := factory(t, dir, "--json", "status", "--all")
		if strings.HasPrefix(strings.TrimSpace(js), "{") {
			js = "[" + js + "]"
		}
		var rows []map[string]any
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, js)
		}
		seen := map[string]bool{}
		for _, r := range rows {
			id, st := r["id"].(string), r["state"].(string)
			raw, has := r["waiting_since"]
			var want time.Time
			switch {
			case id == "T-3" && st == "needs-person":
				want = t3
			case id == "T-2" && st == "try":
				want = t2
			case st == "try" || st == "needs-person":
				continue
			default:
				if has {
					t.Errorf("%s (%s) waits on no person but carries waiting_since %v", id, st, raw)
				}
				seen[st] = true
				continue
			}
			got, err := time.Parse(time.RFC3339, func() string { s, _ := raw.(string); return s }())
			if !has || err != nil || !got.Equal(want) {
				t.Errorf("%s (%s) waiting_since %v, want %s", id, st, raw, want.Format(time.RFC3339))
			}
			seen[id+" "+st] = true
		}
		for _, k := range []string{"T-3 needs-person", "T-2 try", "done", "ready"} {
			if !seen[k] {
				t.Errorf("--json status --all has no %s row:\n%s", k, js)
			}
		}
	})
}
