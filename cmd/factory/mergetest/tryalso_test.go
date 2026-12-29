package mergetest

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// alsoRepo is a clone whose base holds T-1 (AC-2 [tried]) and T-2 (AC-3
// [tried]), both done, and T-1's record of AC-2 with the frontmatter extra
// given (an also line, or none).
func alsoRepo(t *testing.T, extra string) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	plugGit(t, dir, "config", "user.name", "t")
	plugGit(t, dir, "config", "user.email", "t@example.com")
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), "---\nid: T-1\ntitle: T-1\nstatus: done\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 x\"\n  - \"AC-2 [tried] make test under 60s\"\n---\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-2.md"), "---\nid: T-2\ntitle: T-2\nstatus: done\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 x\"\n  - \"AC-2 y\"\n  - \"AC-3 [tried] make test under 60s too\"\n---\n")
	plugWrite(t, filepath.Join(dir, "a/one_test.go"), "# T-1 AC-1: x T-2 AC-1: x T-2 AC-2: y\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1/tried/AC-2.md"), "---\nverdict: accepted\nby: a person\ndate: 2026-12-06\n"+extra+"---\n\nit ran in 41s\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

func TestTryAlso(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	t.Run("T-091 AC-4: one try record with also closes the same try of another done item; without also the other's try row stays; an also entry that is not an open [tried] criterion closes nothing and is a note on the record's item's done row", func(t *testing.T) {
		t.Parallel()
		status := func(repo string, json bool) string {
			t.Helper()
			args := []string{"--repo", repo, "--offline"}
			if json {
				args = append(args, "--json")
			}
			out, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), t.TempDir()), append(args, "status", "--all")...)
			if err != nil {
				t.Fatalf("status: %v\n%s", err, stderr)
			}
			return out
		}
		tryRow := func(out, id string) bool {
			for _, l := range strings.Split(out, "\n") {
				if f := strings.Fields(l); len(f) > 1 && f[0] == id && f[1] == "try" {
					return true
				}
			}
			return false
		}

		out := status(alsoRepo(t, "also: [T-2/AC-3]\n"), false)
		if tryRow(out, "T-1") || tryRow(out, "T-2") {
			t.Errorf("the record with also: [T-2/AC-3] left a try row:\n%s", out)
		}

		out = status(alsoRepo(t, ""), false)
		if tryRow(out, "T-1") || !tryRow(out, "T-2") {
			t.Errorf("without also, T-2 AC-3's try row should stay and T-1's close:\n%s", out)
		}

		repo := alsoRepo(t, "also: [T-2/AC-1]\n")
		out = status(repo, false)
		if tryRow(out, "T-1") || !tryRow(out, "T-2") {
			t.Errorf("also naming an unmarked T-2/AC-1 closed T-2 AC-3, or the record its own:\n%s", out)
		}
		const note = "docs/work-items/T-1/tried/AC-2.md also names T-2/AC-1, which is not an open [tried] criterion, so it closes nothing there"
		var done1 string
		for _, l := range strings.Split(out, "\n") {
			if f := strings.Fields(l); len(f) > 1 && f[0] == "T-1" && f[1] == "done" {
				done1 = l
			}
		}
		if !strings.Contains(done1, note) {
			t.Errorf("T-1's done row lacks the note %q:\n%s", note, out)
		}
		var rows []struct {
			ID    string   `json:"id"`
			State string   `json:"state"`
			Notes []string `json:"notes"`
		}
		js := status(repo, true)
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, js)
		}
		found := false
		for _, r := range rows {
			has := strings.Contains(strings.Join(r.Notes, "\n"), note)
			if r.ID == "T-1" && r.State == "done" {
				found = has
			} else if has {
				t.Errorf("the note sits on %s's %s row too", r.ID, r.State)
			}
		}
		if !found {
			t.Errorf("--json's T-1 done row lacks the note:\n%s", js)
		}
	})
}
