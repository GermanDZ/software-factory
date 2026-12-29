package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// mjForge is a forge that logs every call to $GH_LOG, holds no pull
// request until pr create (the lookup in mjRepo reads the log), copies
// each created body to $GH_LOG.body-<branch>, answers pr view with BUG-1's
// as 1 and BUG-2's as 2, open, mergeable, at the pushed head, and
// factory/gate green.
const mjForge = `#!/bin/sh
printf '%s\n' "$*" >> "$GH_LOG"
case "$*" in
"pr list"*) echo '[]' ;;
"repo view"*) echo 'https://github.example/o/r' ;;
"pr create"*)
  while [ $# -gt 0 ]; do [ "$1" = --head ] && h="$2"; [ "$1" = --body-file ] && b="$2"; shift; done
  cp "$b" "$GH_LOG.body-$(echo "$h" | tr / _)"
  echo 'https://github.example/o/r/pull/1' ;;
"pr view"*) n=1; case "$3" in *BUG-2*) n=2 ;; esac
  printf '{"number":%d,"state":"OPEN","isDraft":false,"mergeable":"MERGEABLE","headRefOid":"%s","files":[],"statusCheckRollup":[]}\n' "$n" "$(git rev-parse "refs/remotes/origin/$3")" ;;
"api repos/{owner}/{repo}/commits/"*) echo '{"statuses":[{"context":"factory/gate","state":"success"}]}' ;;
esac
exit 0
`

// mjClaude serves the ship and the merge judge, by the prompt's first
// line. The ship writes ship notes ticking High risk and the item's done,
// once; the merge judge holds a branch whose own diff touches db/migrate/
// and passes any other as Low risk. Each prompt is kept as
// $Q/prompt-<step>-<id>-<n>, each session logged to $Q/log.
const mjClaude = `#!/bin/sh
cat > "$Q/prompt"
first=$(head -1 "$Q/prompt")
step=$(echo "$first" | sed 's/^# \(sf-[a-z-]*\) .*/\1/')
id=$(echo "$first" | sed 's/^# sf-[a-z-]* \([A-Z0-9-]*\):.*/\1/')
n=$(grep -c . "$Q/log" 2>/dev/null)
cp "$Q/prompt" "$Q/prompt-$step-$id-$n"
echo "$step $id" >> "$Q/log"
case "$step" in
sf-ship)
  if [ ! -f docs/work-items/$id/ship-notes.md ]; then
    mkdir -p docs/work-items/$id
    printf '## Summary\n\nSHIP-NOTES-%s\n\n## Risk classification\n\n- [ ] **Low risk** — additive\n- [x] **High risk** — a migration\n' "$id" > docs/work-items/$id/ship-notes.md
  fi
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/$id.md && rm docs/work-items/$id.md.bak
  git add -A
  git diff --cached --quiet || git commit -qm "docs($id): ship notes, done" ;;
sf-judge-merge)
  head=$(git rev-parse HEAD)
  if git diff --name-only origin/main...HEAD | grep -q '^db/migrate/'; then
    v=hold; box="High risk"; r="R-2 Migrations: it adds a migration"
  else
    v=merge; box="Low risk"; r="R-1 Additive: it only adds code"
  fi
  mkdir -p docs/work-items/$id/judgments
  printf -- '---\njudge: merge\nverdict: %s\nsha: %s\nbox: %s\nreason: "%s"\n---\n\n| Rule | Applies |\n|---|---|\n| R-1 | yes |\n\n- %s\n' "$v" "$head" "$box" "$r" "$r" > docs/work-items/$id/judgments/merge.md
  git add -A && git commit -qm "docs($id): merge judged" ;;
esac
echo '{"session_id":"","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

const mjRubric = "# Merge rubric\n\nRUBRIC-AT-BASE\n\n## R-1 Additive\n\nA change that only adds code merges: Low risk.\n\n## R-2 Migrations\n\nA change under db/migrate/ is held for the owner: High risk.\n"

// mjRepo is mergeQueueRepo with a merge rubric on the base, named by the
// adapter (merge self, github, no judges, gate true), a migration on
// BUG-2's branch and an edit of the rubric on BUG-1's (never read). It
// returns the runner, the root holding the fake's files and the forge's
// log.
func mjRepo(t *testing.T) (r *Runner, root, dir, ghLog string) {
	t.Helper()
	root, dir = mergeQueueRepo(t)
	sh(t, dir, "git", "switch", "-q", "-C", "main", "origin/main")
	if err := os.WriteFile(filepath.Join(dir, "docs/merge-rubric.md"), []byte(mjRubric), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "rubric")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	for br, f := range map[string][2]string{
		"fix/BUG-2-thing": {"db/migrate/1.sql", "create table t (id int);\n"},
		"fix/BUG-1-thing": {"docs/merge-rubric.md", "RUBRIC-ON-BRANCH\n"},
	} {
		sh(t, dir, "git", "switch", "-q", br)
		sh(t, dir, "git", "merge", "-q", "--no-edit", "main")
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, f[0])), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f[0]), []byte(f[1]), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "more")
		sh(t, dir, "git", "push", "-q", "origin", br)
	}
	sh(t, dir, "git", "switch", "-q", "--detach", "main")
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(mjClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	genv, ghLog := ghEnv(t, mjForge)
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self", MergeRubric: "docs/merge-rubric.md", Judges: []string{},
		Commands: map[string]string{"gate": "true", "test": "true {paths}"}}
	a.Defaults()
	lookup := func(branch string) (*state.PR, error) {
		b, _ := os.ReadFile(ghLog)
		if !strings.Contains(string(b), "pr create --head "+branch+" ") {
			return nil, nil
		}
		n := 1
		if strings.Contains(branch, "BUG-2") {
			n = 2
		}
		st := "OPEN"
		if strings.Contains(string(b), fmt.Sprintf("pr merge %d --merge", n)) {
			st = "MERGED"
		}
		return &state.PR{Number: n, State: st, URL: fmt.Sprintf("https://github.example/o/r/pull/%d", n)}, nil
	}
	r = &Runner{Environ: genv, Env: []string{"Q=" + root}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, lookup) }}
	return r, root, dir, ghLog
}

func mjRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMergeJudgeStep(t *testing.T) {
	t.Parallel()
	t.Run("T-087 AC-1: after the first ship a shipped item reads next sf-judge-merge; the judge's brief carries the item, the branch's diff, ship-notes.md and the rubric read from the base, and its verdict file is merge.md with the box and the rule", func(t *testing.T) {
		t.Parallel()
		r, root, _, _ := mjRepo(t)
		res, err := r.Step("BUG-1", "ship")
		if err != nil {
			t.Fatal(err)
		}
		now, err := r.reread("BUG-1")
		if err != nil {
			t.Fatal(err)
		}
		// Advanced, not Held: the ship's own skill is no longer next.
		if now.State != state.Shipped || now.Next != "sf-judge-merge" || !res.Advanced || res.Held {
			t.Fatalf("after the first ship BUG-1 reads %s → %s (result %+v, notes %q); want shipped → sf-judge-merge, advanced, not held", now.State, now.Next, res, now.Notes)
		}
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		p := mjRead(t, filepath.Join(root, "prompt-sf-judge-merge-BUG-1-1"))
		for _, want := range []string{
			"## The item (`docs/work-items/BUG-1.md`",
			"## The merge rubric (`docs/merge-rubric.md` at `origin/main`)", "RUBRIC-AT-BASE",
			"## The diff (`git diff origin/main...", "bug-1_test.go", `t.Run("BUG-1 AC-1: fixed")`,
			"## The ship notes (`docs/work-items/BUG-1/ship-notes.md`", "SHIP-NOTES-BUG-1",
			"judgments/merge.md",
		} {
			if !strings.Contains(p, want) {
				t.Errorf("the merge judge's brief lacks %q:\n%s", want, p)
			}
		}
		rub, _, _ := strings.Cut(p[strings.Index(p, "\n## The merge rubric ("):], "\n## The diff")
		if strings.Contains(rub, "RUBRIC-ON-BRANCH") || !strings.Contains(rub, "RUBRIC-AT-BASE") {
			t.Errorf("the brief carries the branch's rubric, not the base's")
		}
		now, err = r.reread("BUG-1")
		if err != nil {
			t.Fatal(err)
		}
		var v *state.Verdict
		for i := range now.Verdicts {
			if now.Verdicts[i].Judge == "merge" {
				v = &now.Verdicts[i]
			}
		}
		if now.Next != "sf-ship" || v == nil || v.Verdict != "merge" || v.Box != "Low risk" || !strings.HasPrefix(v.Reason, "R-1 Additive") {
			t.Errorf("after the judge BUG-1 reads %s → %s with merge verdict %+v; want sf-ship, merge, Low risk, R-1", now.State, now.Next, v)
		}
	})

	t.Run("T-087 AC-4: the ship after a merge verdict runs pr, which re-ticks the body, then merge, the gate not run again; the merge judge's commits change only judgments/merge.md", func(t *testing.T) {
		t.Parallel()
		r, _, dir, ghLog := mjRepo(t)
		if _, err := r.Step("BUG-1", "ship"); err != nil {
			t.Fatal(err)
		}
		wt := filepath.Join(filepath.Dir(dir), "repo-worktrees", "BUG-1")
		before, err := gitOut(wt, "rev-parse", "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.Step("BUG-1", "judge-merge"); err != nil {
			t.Fatal(err)
		}
		after, _ := gitOut(wt, "rev-parse", "HEAD")
		changed, _ := gitOut(wt, "diff", "--name-only", strings.TrimSpace(string(before)), strings.TrimSpace(string(after)))
		if got := strings.TrimSpace(string(changed)); got != "docs/work-items/BUG-1/judgments/merge.md" {
			t.Errorf("the merge judge's commits change %q, want only docs/work-items/BUG-1/judgments/merge.md", got)
		}
		gateBlob, _ := gitOut(wt, "rev-parse", "HEAD:docs/work-items/BUG-1/gate.md")
		_ = os.Truncate(ghLog, 0)
		if _, err := r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		var ship Entry
		for _, e := range logEntries(t, r) {
			if e.Item == "BUG-1" && e.Step == "ship" && e.Outcome != OutcomeStarted {
				ship = e
			}
		}
		if got := strings.Join(toolNames(ship), ","); got != "gate ok,pr ok,merge ok" {
			t.Errorf("the second ship's tools %s, want gate ok,pr ok,merge ok (error %q)", got, ship.Error)
		}
		if g, _ := gitOut(wt, "rev-parse", "HEAD:docs/work-items/BUG-1/gate.md"); string(g) != string(gateBlob) {
			t.Errorf("gate.md changed: the gate ran again")
		}
		log := mjRead(t, ghLog)
		c, m := strings.Index(log, "pr create --head fix/BUG-1-thing"), strings.Index(log, "pr merge 1 --merge")
		if c < 0 || m < 0 || m < c {
			t.Errorf("the forge's log does not hold pr then merge:\n%s", log)
		}
		body := mjRead(t, ghLog+".body-fix_BUG-1-thing")
		if !strings.Contains(body, "- [x] **Low risk** — additive\n- [ ] **High risk** — a migration\n\nRe-ticked by the merge judge (`docs/work-items/BUG-1/judgments/merge.md`): R-1 Additive: it only adds code") {
			t.Errorf("the body is not re-ticked Low risk with the judge's reason:\n%s", body)
		}
		if now, _ := r.reread("BUG-1"); now.State != state.Done {
			t.Errorf("after the merge BUG-1 reads %s → %s, want done (notes %q)", now.State, now.Next, now.Notes)
		}
	})
}

func TestMergeJudgeRun(t *testing.T) {
	t.Parallel()
	t.Run("T-087 AC-5: one factory run merges the pull request the rubric passes, re-ticked Low risk, and leaves the held one open, with no second ship or merge judge session on it in that run or the next", func(t *testing.T) {
		t.Parallel()
		r, root, _, ghLog := mjRepo(t)
		if _, err := r.Run(context.Background(), 12, 0); err != nil {
			t.Fatal(err)
		}
		sessions := strings.TrimSpace(mjRead(t, filepath.Join(root, "log")))
		want := "sf-ship BUG-1\nsf-judge-merge BUG-1\nsf-ship BUG-1\nsf-ship BUG-2\nsf-judge-merge BUG-2"
		if sessions != want {
			t.Fatalf("sessions:\n%s\nwant:\n%s", sessions, want)
		}
		log := mjRead(t, ghLog)
		if strings.Count(log, "pr merge 1 --merge") != 1 || strings.Contains(log, "pr merge 2") {
			t.Errorf("the forge's merges, want BUG-1's once and not BUG-2's:\n%s", log)
		}
		if body := mjRead(t, ghLog+".body-fix_BUG-1-thing"); !strings.Contains(body, "- [x] **Low risk**") || !strings.Contains(body, "Re-ticked by the merge judge") {
			t.Errorf("BUG-1's body is not re-ticked Low risk:\n%s", body)
		}
		if s, _ := r.reread("BUG-1"); s.State != state.Done {
			t.Errorf("BUG-1 reads %s, want done", s.State)
		}
		s, _ := r.reread("BUG-2")
		if s.State != state.Shipped || s.Next != "none" || !s.MergeHeld {
			t.Errorf("BUG-2 reads %s → %s, held %v; want shipped → none, held (notes %q)", s.State, s.Next, s.MergeHeld, s.Notes)
		}
		res, err := r.Run(context.Background(), 12, 0)
		if err != nil {
			t.Fatal(err)
		}
		if again := strings.TrimSpace(mjRead(t, filepath.Join(root, "log"))); again != want || len(res) != 0 {
			t.Errorf("a second run started sessions %+v:\n%s", res, again)
		}
	})
}
