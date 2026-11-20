package mergetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mergeFakeGH answers pr list with T-1's pull request in $GH_PR_STATE
// (OPEN when the file is missing), api graphql with no review threads, and
// logs every call to $GH_LOG; anything else fails, so the engine is seen
// to ask the forge nothing more (it reads no draft flag and no status).
const mergeFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
st=OPEN
[ -f "$GH_PR_STATE" ] && st=$(cat "$GH_PR_STATE")
case "$1 $2" in
"pr list") echo '[{"number":7,"state":"'"$st"'","url":"https://forge.test/pr/7","body":"","isDraft":false}]' ;;
"api graphql") echo '{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false,"endCursor":""},"nodes":[]}}}}}' ;;
*) echo "fake gh: unknown call: $*" >&2; exit 1 ;;
esac
`

// mergeGH is the environment that puts mergeFakeGH first on PATH, and the
// file its pull request's state is read from.
func mergeGH(t *testing.T) (env []string, stateFile string) {
	t.Helper()
	d := toolsPathDir(t, map[string]string{"gh": mergeFakeGH})
	s := t.TempDir()
	stateFile = filepath.Join(s, "state")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + filepath.Join(s, "log"), "GH_PR_STATE=" + stateFile}, stateFile
}

// mergeShipped is a T-1 shipped with an open pull request: its work and
// gate record pushed, under the given merge and no judge (so no tests
// verdict has to name the head in the body), plus extra adapter lines.
func mergeShipped(t *testing.T, merge, extra string) (w, wt, branch string) {
	t.Helper()
	return mergeShippedFiles(t, "merge: "+merge+"\njudges: []\n"+extra, nil)
}

// mergeShippedFiles is mergeShipped with the adapter lines given whole
// (forge github added) and files the branch's work commit writes.
func mergeShippedFiles(t *testing.T, lines string, onBranch map[string]string) (w, wt, branch string) {
	t.Helper()
	w, wt, branch = shipPRRepoFiles(t, "true", "forge: github\n"+lines, nil, onBranch)
	toolsGit(t, wt, "push", "-q", "origin", branch)
	return w, wt, branch
}

// mergeDecision is a proposed decision D-9 as an item's branch adds it.
const mergeDecision = "# D-9 — Name the thing\n\n**Date**: 2026-11-15\n\n**status**: proposed\n\n**Context**: T-1 needs it.\n\n**Decision**: name it.\n"

// mergeOwnerLines is an adapter under merge self that runs the owner
// judge and no tests judge, with a decisions directory.
const mergeOwnerLines = "merge: self\njudges: [owner]\ndecisions: docs/decisions\n"

// mergeVerdict commits and pushes, on the item's branch, an owner verdict
// for D-9 pinning its blob as the worktree holds it after status is set
// (left alone when status is ""), as the judge does on an item's branch.
func mergeVerdict(t *testing.T, wt, branch, status, verdict string) string {
	t.Helper()
	p := filepath.Join(wt, "docs/decisions/D-9.md")
	if status != "" {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		toolsWrite(t, wt, "docs/decisions/D-9.md", strings.Replace(string(b), "**status**: proposed", "**status**: "+status, 1), 0o644)
	}
	blob := claimGit(wt, "hash-object", p)
	toolsWrite(t, wt, "docs/decisions/judgments/D-9.md", "---\njudge: owner\nverdict: "+verdict+"\nsha: "+blob+"\n---\n\nReasons.\n\n- the finding\n", 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "docs(T-1): owner judged D-9")
	toolsGit(t, wt, "push", "-q", "origin", branch)
	return blob
}

// mergeRows decodes factory's --json stream (status or next).
func mergeRows(t *testing.T, out string) map[string]map[string]any {
	t.Helper()
	rows := map[string]map[string]any{}
	dec := json.NewDecoder(strings.NewReader(out))
	for dec.More() {
		var r map[string]any
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("--json: %v\n%s", err, out)
		}
		id, _ := r["id"].(string)
		rows[id] = r
	}
	return rows
}

// mergeRow is id's row of factory --json <args>, run from w with env.
func mergeRow(t *testing.T, w string, env []string, id string, args ...string) map[string]any {
	t.Helper()
	out, errs, code := shipRun(t, w, env, append([]string{"--json"}, args...)...)
	if code != 0 {
		t.Fatalf("factory --json %v exited %d:\n%s%s", args, code, out, errs)
	}
	return mergeRows(t, out)[id]
}

func TestMergeSelfShipped(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-4: under merge self a shipped pull request reads next sf-ship in status and next, and under merge owner next merge, not named by next", func(t *testing.T) {
		w, _, _ := mergeShipped(t, "self", "")
		env, _ := mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
			t.Fatalf("merge self: status row %v, want shipped → sf-ship", r)
		}
		if r := mergeRow(t, w, env, "T-1", "next"); r == nil || r["next"] != "sf-ship" {
			t.Fatalf("merge self: factory next does not take the shipped T-1: %v", r)
		}

		w, _, _ = mergeShipped(t, "owner", "")
		env, _ = mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "merge" {
			t.Fatalf("merge owner: status row %v, want shipped → merge", r)
		}
		out, _, _ := shipRun(t, w, env, "next")
		if strings.Contains(out, "T-1") {
			t.Errorf("merge owner: factory next names the shipped T-1: %q", out)
		}
	})

	t.Run("T-035 AC-4: under merge self with forge none a shipped item is not read, so nothing changes there", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "merge: self\nforge: none\njudges: []\n")
		out, errs, code := shipRun(t, w, nil, "--json", "state", "T-1")
		if code != 0 || strings.Contains(out, `"shipped"`) {
			t.Fatalf("forge none: state %d %s%s", code, out, errs)
		}
	})

	t.Run("T-035 AC-3: once the forge reports the pull request merged, status reads the item done from the base, never shipped or next merge", func(t *testing.T) {
		w, wt, branch := mergeShipped(t, "self", "")
		env, stateFile := mergeGH(t)
		if out, errs, err := toolsRun(bin, w, "--offline", "done", "T-1"); err != nil {
			t.Fatalf("factory done T-1: %v\n%s%s", err, out, errs)
		}
		toolsGit(t, wt, "push", "-q", "origin", branch)
		// The merge as gh pr merge --merge leaves it: a merge commit on the
		// base, the branch left in place.
		toolsGit(t, w, "fetch", "-q", "origin")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge pull request #7", "origin/"+branch)
		toolsGit(t, w, "push", "-q", "origin", "main")
		if err := os.WriteFile(stateFile, []byte("MERGED"), 0o644); err != nil {
			t.Fatal(err)
		}
		r := mergeRow(t, w, env, "T-1", "status", "--all")
		if r == nil || r["state"] != "done" {
			t.Fatalf("after the merge: row %v, want done", r)
		}
		if r["next"] == "merge" || r["next"] == "sf-ship" {
			t.Errorf("a merged item reads next %v", r["next"])
		}
		out, _, _ := shipRun(t, w, env, "status")
		if strings.Contains(out, "T-1 ") {
			t.Errorf("factory status still lists the merged T-1:\n%s", out)
		}
	})
}

func TestMergeSelfBranchDecisions(t *testing.T) {
	t.Parallel()
	branchD := map[string]string{"docs/decisions/D-9.md": mergeDecision}

	t.Run("T-035 AC-5: a proposed decision the branch adds with no verdict reads next sf-judge-owner, its brief names the branch and the blob, and an accept verdict for the blob lets it on", func(t *testing.T) {
		w, wt, branch := mergeShippedFiles(t, mergeOwnerLines, branchD)
		env, _ := mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["next"] != "sf-judge-owner" {
			t.Fatalf("status row %v, want next sf-judge-owner", r)
		}
		blob := claimGit(w, "rev-parse", "origin/"+branch+":docs/decisions/D-9.md")
		out, errs, code := shipRun(t, w, env, "brief", "T-1")
		if code != 0 {
			t.Fatalf("factory brief T-1 exited %d:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"# sf-judge-owner T-1", "`" + branch + "`", "docs/decisions/D-9.md", blob, "Name the thing", "docs/decisions/judgments/D-9.md", "on the item's branch"} {
			if !strings.Contains(out, want) {
				t.Errorf("the brief lacks %q:\n%s", want, out)
			}
		}
		mergeVerdict(t, wt, branch, "accepted", "accept")
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
			t.Fatalf("after an accept verdict for the blob: %v, want shipped → sf-ship", r)
		}
	})

	t.Run("T-035 AC-5: a current person verdict on a branch decision reads needs-person, next person, and no brief is given", func(t *testing.T) {
		w, wt, branch := mergeShippedFiles(t, mergeOwnerLines, branchD)
		env, _ := mergeGH(t)
		mergeVerdict(t, wt, branch, "", "person")
		r := mergeRow(t, w, env, "T-1", "status")
		if r == nil || r["state"] != "needs-person" || r["next"] != "person" {
			t.Fatalf("status row %v, want needs-person → person", r)
		}
		out, errs, code := shipRun(t, w, env, "brief", "T-1")
		if code == 0 || strings.Contains(out, "gh pr merge") {
			t.Errorf("factory brief T-1 briefed a needs-person item (exit %d):\n%s%s", code, out, errs)
		}
	})

	t.Run("T-035 AC-1: a green pull request whose added decision has a current supersede verdict reads next sf-ship in status and next, and the engine asks the forge for no draft flag or status", func(t *testing.T) {
		w, wt, branch := mergeShippedFiles(t, mergeOwnerLines, branchD)
		env, _ := mergeGH(t)
		mergeVerdict(t, wt, branch, "superseded", "supersede")
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["state"] != "shipped" || r["next"] != "sf-ship" {
			t.Fatalf("status row %v, want shipped → sf-ship", r)
		}
		if r := mergeRow(t, w, env, "T-1", "next"); r == nil || r["next"] != "sf-ship" {
			t.Fatalf("factory next: %v, want T-1 → sf-ship", r)
		}
		var logFile string
		for _, e := range env {
			if strings.HasPrefix(e, "GH_LOG=") {
				logFile = strings.TrimPrefix(e, "GH_LOG=")
			}
		}
		if log := shipRead(t, logFile); strings.Contains(log, "pr view") || strings.Contains(log, "pr checks") || strings.Contains(log, "isDraft") {
			t.Errorf("the engine read the draft flag or the checks:\n%s", log)
		}
	})

	t.Run("T-035 AC-1: a verdict made stale by an edit to the decision after it reads next sf-judge-owner again", func(t *testing.T) {
		w, wt, branch := mergeShippedFiles(t, mergeOwnerLines, branchD)
		env, _ := mergeGH(t)
		mergeVerdict(t, wt, branch, "accepted", "accept")
		toolsWrite(t, wt, "docs/decisions/D-9.md", strings.Replace(mergeDecision, "**status**: proposed", "**status**: accepted", 1)+"\nOne more line.\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "edit D-9")
		toolsGit(t, wt, "push", "-q", "origin", branch)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["next"] != "sf-judge-owner" {
			t.Fatalf("status row %v, want next sf-judge-owner", r)
		}
	})

	t.Run("T-035 AC-5: under merge owner a branch decision routes nothing", func(t *testing.T) {
		w, _, _ := mergeShippedFiles(t, "merge: owner\njudges: [owner]\ndecisions: docs/decisions\n", branchD)
		env, _ := mergeGH(t)
		if r := mergeRow(t, w, env, "T-1", "status"); r == nil || r["next"] != "merge" {
			t.Fatalf("status row %v, want shipped → merge", r)
		}
	})
}

func TestMergeSelfShipBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-2: under merge self the ship brief says to merge with gh pr merge --merge only once the gate ran on the base's current tip and factory/gate is success", func(t *testing.T) {
		w, _, _ := mergeShipped(t, "self", "")
		env, _ := mergeGH(t)
		out, errs, code := shipRun(t, w, env, "brief", "T-1", "--step", "sf-ship")
		if code != 0 {
			t.Fatalf("factory brief exited %d:\n%s%s", code, out, errs)
		}
		// Since T-041 the runner's merge tool merges, on the same conditions.
		if strings.Contains(out, "gh pr merge") {
			t.Errorf("the ship brief tells the session to run gh pr merge:\n%s", out)
		}
		for _, want := range []string{"The runner's `merge` merges it", "the gate run on the base's tip", "`factory/gate` is `success`", "is not a draft", "git merge origin/main"} {
			if !strings.Contains(out, want) {
				t.Errorf("the ship brief lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "the owner does") {
			t.Errorf("under merge self the brief says the owner merges")
		}
	})

	t.Run("T-035 AC-8: under merge owner no item step's brief on a shipped item names gh pr merge, and the ship brief says the owner merges", func(t *testing.T) {
		w, _, _ := mergeShipped(t, "owner", "")
		env, _ := mergeGH(t)
		for _, step := range []string{"sf-plan", "sf-build", "sf-judge-tests", "sf-ship", "sf-judge-owner", "sf-judge-questions", "sf-judge-spec", "sf-revise-item"} {
			out, errs, code := shipRun(t, w, env, "brief", "T-1", "--step", step)
			if code != 0 {
				t.Fatalf("factory brief --step %s exited %d:\n%s%s", step, code, out, errs)
			}
			if strings.Contains(out, "gh pr merge") {
				t.Errorf("under merge owner the %s brief names gh pr merge", step)
			}
			if step == "sf-ship" && !strings.Contains(out, "The owner merges.") {
				t.Errorf("the ship brief does not say the owner merges:\n%s", out)
			}
		}
	})
}

// mergeJudgedRepo is ownerRepo under the given merge with forge github,
// and D-3 judged accept on a pushed docs/D-3-judge, which also edits
// docs/notes.md so a base commit there conflicts with it.
func mergeJudgedRepo(t *testing.T, merge string) string {
	t.Helper()
	repo := ownerRepo(t)
	plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), strings.Replace(ownerBase, "forge: none", "forge: github\nmerge: "+merge, 1))
	plugGit(t, repo, "commit", "-qam", "merge "+merge)
	plugGit(t, repo, "push", "-q", "origin", "main")
	blob := claimGit(repo, "rev-parse", "main:docs/decisions/D-3.md")
	plugGit(t, repo, "switch", "-q", "-c", "docs/D-3-judge")
	plugWrite(t, filepath.Join(repo, "docs/decisions/D-3.md"), strings.Replace(ownerDecision, "**status**: proposed", "**status**: accepted", 1))
	plugWrite(t, filepath.Join(repo, "docs/decisions/judgments/D-3.md"), "---\njudge: owner\nverdict: accept\nsha: "+blob+"\n---\n\nIt stands.\n")
	plugWrite(t, filepath.Join(repo, "docs/notes.md"), "# Notes\n\nthe judge's\n")
	plugGit(t, repo, "add", "-A")
	plugGit(t, repo, "commit", "-qm", "docs(D-3): owner judged")
	plugGit(t, repo, "push", "-q", "-u", "origin", "docs/D-3-judge")
	plugGit(t, repo, "switch", "-q", "main")
	return repo
}

func TestMergeSelfJudgedDecision(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-6: under merge self a judged decision reads next merge, factory next takes it, and its brief merges docs/D-NNN-judge with gh pr merge --merge once its checks are green", func(t *testing.T) {
		repo := mergeJudgedRepo(t, "self")
		env, _ := mergeGH(t)
		if r := mergeRow(t, repo, env, "D-3", "status"); r == nil || r["state"] != "judged" || r["next"] != "merge" {
			t.Fatalf("status row %v, want judged → merge", r)
		}
		if out, errs, _ := shipRun(t, repo, env, "next"); strings.TrimSpace(out) != "D-3" {
			t.Fatalf("factory next printed %q (%s), want D-3", out, errs)
		}
		out, errs, code := shipRun(t, repo, env, "brief", "D-3")
		if code != 0 {
			t.Fatalf("factory brief D-3 exited %d:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"# sf-merge D-3", "the runner merges `docs/D-3-judge` after this session", "changes only files under `docs/decisions/`", "every check is green"} {
			if !strings.Contains(out, want) {
				t.Errorf("the brief lacks %q:\n%s", want, out)
			}
		}
	})

	t.Run("T-035 AC-6: under merge self a judged decision whose branch no longer merges into the base reads next sf-judge-owner again", func(t *testing.T) {
		repo := mergeJudgedRepo(t, "self")
		env, _ := mergeGH(t)
		plugWrite(t, filepath.Join(repo, "docs/notes.md"), "# Notes\n\nthe base's\n")
		plugGit(t, repo, "commit", "-qam", "notes on main")
		plugGit(t, repo, "push", "-q", "origin", "main")
		r := mergeRow(t, repo, env, "D-3", "status")
		if r == nil || r["next"] != "sf-judge-owner" {
			t.Fatalf("status row %v, want next sf-judge-owner", r)
		}
		if out, _, _ := shipRun(t, repo, env, "brief", "D-3"); !strings.Contains(out, "docs/D-3-judge") || !strings.Contains(out, "# sf-judge-owner D-3") {
			t.Errorf("the judge's brief does not name the existing branch:\n%s", out)
		}
	})

	t.Run("T-035 AC-6: under merge owner factory next skips a judged decision and its brief says the owner merges", func(t *testing.T) {
		repo := mergeJudgedRepo(t, "owner")
		env, _ := mergeGH(t)
		if out, _, _ := shipRun(t, repo, env, "next"); strings.Contains(out, "D-3") {
			t.Errorf("factory next printed %q under merge owner", out)
		}
		out, errs, code := shipRun(t, repo, env, "brief", "D-3")
		if code != 0 || !strings.Contains(out, "Don't merge: the owner does.") || strings.Contains(out, "gh pr merge") {
			t.Errorf("factory brief D-3 (exit %d) under merge owner:\n%s%s", code, out, errs)
		}
	})
}
