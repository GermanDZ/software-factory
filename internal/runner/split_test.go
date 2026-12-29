package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

const splitItem = "---\nid: T-7\ntitle: seventh\nstatus: %s\nkind: feature\npriority: high\nacceptance: [%s]\n---\n\n# T-7\n"

// splitRepo is a clone where T-7 is claimed and built on a pushed branch
// feat/T-7-x, its two criteria named by a test, and the tests judge failed
// it at three commits in a row: needs-owner, next sf-judge-owner (T-055).
// It returns the root, the clone and the last reviewed commit.
func splitRepo(t *testing.T) (root, dir, last string) {
	t.Helper()
	root = t.TempDir()
	_, dir = gitfixture.Copy(t, root, "main", "o.git", "repo")
	put := func(path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(msg string) {
		t.Helper()
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", msg)
	}
	both := `"AC-1 one outcome", "AC-2 another outcome"`
	put("docs/work-items/T-7.md", fmt.Sprintf(splitItem, "pending", both))
	commit("items")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	sh(t, dir, "git", "switch", "-q", "-c", "feat/T-7-x")
	put("docs/work-items/T-7.md", fmt.Sprintf(splitItem, "in-progress", both))
	put("docs/work-items/T-7/plan.md", "# plan\n\n## Owner questions\n\nNone.\n")
	put("x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {\n\tt.Run(\"T-7 AC-1: one\", func(t *testing.T) {})\n\tt.Run(\"T-7 AC-2: another\", func(t *testing.T) {})\n}\n")
	for i := 1; i <= 3; i++ {
		put("x.go", fmt.Sprintf("package x\n\nfunc X() int { return %d }\n", i))
		_ = os.Remove(filepath.Join(dir, "docs/work-items/T-7/judgments/tests.md"))
		commit(fmt.Sprintf("build round %d", i))
		out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		last = strings.TrimSpace(string(out))
		criterion := []string{"AC-1", "AC-2"}[i%2]
		put("docs/work-items/T-7/judgments/tests.md", "---\njudge: tests\nverdict: fail\nsha: "+last+"\n---\n\n## Findings\n\n- Important: x_test.go:5: "+criterion+" asserts nothing\n")
		commit("docs(T-7): tests judged")
	}
	sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-x")
	sh(t, dir, "git", "switch", "-q", "main")
	return root, dir, last
}

// splitEngine is the engine a repository gets with judges unset (the owner
// and tests judges run), without a forge.
func splitEngine(dir string) func() (*state.Engine, error) {
	return func() (*state.Engine, error) {
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		return state.New(dir, a, nil)
	}
}

// A fake owner judge that splits T-7: in the item's worktree it narrows the
// criteria to AC-1 and deletes tests.md in one commit, commits owner.md
// answered, and, from a worktree of its own, files T-8 on docs/T-8-file. It
// pushes nothing: the session holds no credentials (T-041).
const fakeSplit = `#!/bin/sh
cat > /dev/null
cat > docs/work-items/T-7.md <<'ITEM'
---
id: T-7
title: seventh
status: in-progress
kind: feature
priority: high
acceptance: ["AC-1 one outcome"]
---

# T-7

## Notes

- Split: AC-2 moved to T-8.
ITEM
git rm -q docs/work-items/T-7/judgments/tests.md
git add -A && git commit -qm "docs(T-7): split, AC-2 to T-8"
mkdir -p docs/work-items/T-7/judgments
printf -- '---\njudge: owner\nverdict: answered\nsha: %s\n---\n\n## Reasons\n\n- the rounds failed AC-1 and AC-2 in turn: split\n' "$FAKE_SHA" > docs/work-items/T-7/judgments/owner.md
git add -A && git commit -qm "docs(T-7): owner judged"
git worktree add -q --no-track -b docs/T-8-file ../T-8-filing origin/main
cd ../T-8-filing
cat > docs/work-items/T-8.md <<'ITEM'
---
id: T-8
title: another outcome, split from T-7
status: pending
kind: feature
priority: high
acceptance: ["AC-1 another outcome"]
---
ITEM
git add -A && git commit -qm "docs(T-8): file work item"
cd - > /dev/null
git worktree remove ../T-8-filing
echo '{"session_id":"o1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"split"}'
`

// A fake owner judge that keeps T-7 for a person while another clone files
// T-9: the filing reaches origin by the bare repository's path, not through
// the session's locked origin, and the session fetches it in.
const fakeOtherClone = `#!/bin/sh
cat > /dev/null
git worktree add -q --no-track -b docs/T-9-file ../T-9-filing origin/main
cd ../T-9-filing
printf -- '---\nid: T-9\ntitle: nine\nstatus: pending\nkind: feature\npriority: low\nacceptance: ["AC-1 x"]\n---\n' > docs/work-items/T-9.md
git add -A && git commit -qm "docs(T-9): file"
git push -q "$ORIGIN" docs/T-9-file
cd - > /dev/null
git worktree remove ../T-9-filing
git branch -q -D docs/T-9-file
git fetch -q origin
printf -- '---\njudge: owner\nverdict: person\nsha: x\n---\n\n## Reasons\n\n- deploying\n' > docs/work-items/T-7/judgments/owner.md
git add -A && git commit -qm "docs(T-7): owner judged"
echo '{"session_id":"o2","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"kept"}'
`

func TestOwnerJudgeSplit(t *testing.T) {
	t.Parallel()
	t.Run("T-046 AC-3: after an owner answered, a commit narrowing the criteria and deleting tests.md, and a later slice filed on its own docs/<ID>-file branch, factory state reads built, next sf-judge-tests, not needs-owner", func(t *testing.T) {
		t.Parallel()
		root, dir, last := splitRepo(t)
		e, err := splitEngine(dir)()
		if err != nil {
			t.Fatal(err)
		}
		if s, err := e.Of("T-7"); err != nil || s.State != state.NeedsOwner || s.Next != "sf-judge-owner" {
			t.Fatalf("before the owner judge: %+v, %v", s, err)
		}
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeSplit), 0o755); err != nil {
			t.Fatal(err)
		}
		r := &Runner{Env: []string{"FAKE_SHA=" + last}, Root: dir, Claude: fake, Engine: splitEngine(dir)}
		res, err := r.Step("T-7", "")
		if err != nil {
			t.Fatal(err)
		}
		if res.Step != "judge-owner" || !res.Advanced || res.To != state.Built || res.Attempts != 1 {
			t.Fatalf("result %+v, want judge-owner advanced to built in one attempt", res)
		}

		e, err = splitEngine(dir)()
		if err != nil {
			t.Fatal(err)
		}
		s, err := e.Of("T-7")
		if err != nil || s.State != state.Built || s.Next != "sf-judge-tests" {
			t.Fatalf("T-7 after the split: %+v, %v; want built, next sf-judge-tests", s, err)
		}
		if _, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "refs/remotes/origin/docs/T-8-file").Output(); err != nil {
			t.Fatalf("the runner did not push the filing branch the session left: %v", err)
		}
		all, err := e.All(true)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, st := range all {
			if st.ID == "T-8" {
				found = true
				if st.State != state.Claimed {
					t.Errorf("T-8: %+v, want claimed by its filing branch", st)
				}
			}
		}
		if !found {
			t.Errorf("T-8 is not listed: %+v", all)
		}
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		log, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		entries, _, err := readEnded(strings.NewReader(string(log)))
		if err != nil || len(entries) != 1 {
			t.Fatalf("run log: %v\n%s", err, log)
		}
		var names []string
		for _, run := range entries[0].Tools {
			names = append(names, run.Name)
		}
		if strings.Join(names, " ") != "push open-pr push open-pr" || entries[0].Error != "" {
			t.Errorf("the attempt's tools are %v (error %q), want the after list's push and open-pr, then T-8's", names, entries[0].Error)
		}
	})

	t.Run("an item another clone pushed while the session ran is not the session's to push", func(t *testing.T) {
		t.Parallel()
		root, dir, _ := splitRepo(t)
		fake := filepath.Join(root, "claude")
		// The other clone's filing reaches origin by its path, not through
		// the session's locked origin; the after tools' fetch brings it in.
		other := strings.ReplaceAll(fakeOtherClone, "$ORIGIN", filepath.Join(root, "o.git"))
		if err := testbin.WriteFile(fake, []byte(other), 0o755); err != nil {
			t.Fatal(err)
		}
		r := &Runner{Root: dir, Claude: fake, Engine: splitEngine(dir)}
		_, _ = r.Step("T-7", "")
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		entries, _, err := readEnded(f)
		if err != nil || len(entries) == 0 {
			t.Fatalf("run log: %v", err)
		}
		e, err := splitEngine(dir)()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := e.Items["T-9"]; !ok {
			t.Fatalf("the other clone's T-9 did not reach this clone")
		}
		if n := len(entries[0].Tools); n != 2 {
			t.Errorf("the first attempt ran %d tools, want the after list's push and open-pr of T-7 alone: %+v", n, entries[0].Tools)
		}
	})

	t.Run("a new item the session filed broken is named in the attempt's error", func(t *testing.T) {
		t.Parallel()
		root, dir, last := splitRepo(t)
		fake := filepath.Join(root, "claude")
		broken := strings.Replace(fakeSplit, "---\nid: T-8\n", "---\nid: T-8\n\n# never closed\n", 1)
		broken = strings.Replace(broken, "acceptance: [\"AC-1 another outcome\"]\n---\nITEM", "acceptance: [\"AC-1 another outcome\"]\nITEM", 1)
		if err := testbin.WriteFile(fake, []byte(broken), 0o755); err != nil {
			t.Fatal(err)
		}
		r := &Runner{Env: []string{"FAKE_SHA=" + last}, Root: dir, Claude: fake, Engine: splitEngine(dir)}
		if _, err := r.Step("T-7", ""); err != nil {
			t.Fatal(err)
		}
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		entries, _, err := readEnded(f)
		if err != nil || len(entries) != 1 {
			t.Fatalf("run log: %v", err)
		}
		if !strings.Contains(entries[0].Error, "the new item T-8 does not parse") {
			t.Errorf("the attempt's error %q does not name the broken filing", entries[0].Error)
		}
	})

	t.Run("T-046 AC-3: the same split made and pushed by hand reads built, next sf-judge-tests", func(t *testing.T) {
		t.Parallel()
		root, dir, last := splitRepo(t)
		wt := filepath.Join(root, "wt")
		sh(t, dir, "git", "worktree", "add", "-q", wt, "feat/T-7-x")
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeSplit), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(fake)
		cmd.Dir = wt
		cmd.Env = append(os.Environ(), "FAKE_SHA="+last)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("the split by hand: %v\n%s", err, out)
		}
		sh(t, wt, "git", "push", "-q", "origin", "feat/T-7-x", "docs/T-8-file")
		e, err := splitEngine(dir)()
		if err != nil {
			t.Fatal(err)
		}
		if s, err := e.Of("T-7"); err != nil || s.State != state.Built || s.Next != "sf-judge-tests" {
			t.Fatalf("T-7 split by hand: %+v, %v", s, err)
		}
	})
}
