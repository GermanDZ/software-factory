package prtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/GermanDZ/software-factory/internal/state"
)

// The helpers here are prefixed ship*, as are factorytest's they reuse
// (shipPRRepo, shipGH, shipRun), so they sit beside the other test files'
// without clashing.

// shipIssueGH is shipFakeGH that also answers an issue's comments from
// $GH_COMMENTS, one page per comment an OWNER posted, and records a POST
// there.
var shipIssueGH = `#!/bin/sh
if [ "$1" = api ] && [ "$2" = --paginate ]; then
  echo "$*" >> "$GH_LOG"
  if [ -f "$GH_COMMENTS" ]; then cat "$GH_COMMENTS"; else echo '[]'; fi
  exit 0
fi
if [ "$1" = api ] && [ "$2" = -X ] && [ "$3" = POST ]; then
  echo "$*" >> "$GH_LOG"
  body=$(printf '%s' "$6" | sed 's/^body=//' | awk 'BEGIN{ORS="\\n"}1' | sed 's/\\n$//')
  printf '[{"id":1,"body":"%s","author_association":"OWNER"}]\n' "$body" >> "$GH_COMMENTS"
  echo '{}'
  exit 0
fi
` + shipFakeGH[len("#!/bin/sh\n"):]

// shipCodeOnMain commits a file on main in w and pushes it: code the
// branch has not merged yet.
func shipCodeOnMain(t *testing.T, w, file, msg string) {
	t.Helper()
	toolsGit(t, w, "switch", "-q", "main")
	toolsWrite(t, w, file, msg+"\n", 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", msg)
	toolsGit(t, w, "push", "-q", "origin", "main")
}

// shipNotCheckedJudge is the Not checked line of body that names the tests judge or verdict.
func shipNotCheckedJudge(body string) string {
	_, nc, _ := strings.Cut(body, "## Not checked")
	for _, l := range strings.Split(nc, "\n") {
		if strings.Contains(l, "tests judge") || strings.Contains(l, "tests verdict") {
			return l
		}
	}
	return ""
}

func TestPR(t *testing.T) {
	t.Parallel()
	t.Run("T-034 AC-3: an item with issue: ships with Closes #N in the body and one comment on the issue linking the pull request, and a re-ship adds no second; an item with none touches no issue", func(t *testing.T) {
		item := "---\nid: T-1\ntitle: \"Ship it\"\nstatus: in-progress\nkind: feature\npriority: high\nissue: 3\nacceptance: [\"AC-1 x\"]\n---\n\n# T-1\n"
		w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{"docs/work-items/T-1.md": item})
		env, logFile, bodyFile := shipGH(t)
		d := toolsPathDir(t, map[string]string{"gh": shipIssueGH})
		env[0] = "PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH")
		comments := filepath.Join(filepath.Dir(logFile), "comments")
		env = append(env, "GH_COMMENTS="+comments)
		for i := 0; i < 2; i++ {
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr %d exited %d:\n%s%s", i+1, code, out, errs)
			}
			if body := shipRead(t, bodyFile); !strings.Contains(body, "\nCloses #3\n") {
				t.Errorf("run %d: the body lacks Closes #3:\n%s", i+1, body)
			}
		}
		calls := shipRead(t, logFile)
		if n := strings.Count(calls, "api -X POST repos/{owner}/{repo}/issues/3/comments -f body=<!-- factory:shipped T-1 -->\nShipped in https://forge.test/pr/7."); n != 1 {
			t.Errorf("%d shipped comments posted on issue 3, want 1:\n%s", n, calls)
		}
		if strings.Contains(calls, "PATCH") {
			t.Errorf("an unchanged comment was edited:\n%s", calls)
		}

		w, _, _ = shipPRRepo(t, "")
		env, logFile, bodyFile = shipGH(t)
		env[0] = "PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH")
		env = append(env, "GH_COMMENTS="+filepath.Join(filepath.Dir(logFile), "comments"))
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "issues/") {
			t.Errorf("an item with no issue touched one:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); strings.Contains(body, "Closes #") {
			t.Errorf("an item with no issue has a Closes line:\n%s", body)
		}
	})

	t.Run("T-013 AC-3: factory pr pushes and opens the pull request from the template with the evidence, the gate record and Not checked, or writes shipped.md with forge none; run again it updates", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		gateSHA := claimGit(w, "rev-parse", branch+"^")
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != claimGit(wt, "rev-parse", "HEAD") {
			t.Errorf("origin's %s is %v, want the worktree's head", branch, remote)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "pr create --head "+branch+" --base main --title feat: Ship it (T-1)") {
			t.Errorf("gh was not asked to create the pull request:\n%s", calls)
		}
		if strings.Contains(calls, "--draft") {
			t.Errorf("a green branch opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		for _, want := range []string{"TEMPLATE-MARKER", "NOTES-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", gateSHA, "pass", "## Not checked", "CI on the forge: not read by the factory", "the colour of the button"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
		if n := strings.Count(body, "## Not checked"); n != 1 {
			t.Errorf("the body has %d Not checked sections, want 1:\n%s", n, body)
		}
		if !strings.Contains(out, "https://forge.test/pr/7") {
			t.Errorf("pr does not print the URL:\n%s", out)
		}

		out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls = shipRead(t, logFile)
		if n := strings.Count(calls, "pr create"); n != 1 {
			t.Errorf("gh pr create ran %d times, want once:\n%s", n, calls)
		}
		if !strings.Contains(calls, "pr edit 7 --body-file") {
			t.Errorf("the second run did not edit the pull request:\n%s", calls)
		}
	})
}

// TestPRDraftsWithoutACurrentVerdict holds factory pr drafting the pull request when no
// passing tests verdict covers the head (BUG-008). Each of these is split
// from TestPR, so its subtests run beside TestPR's (T-061).
func TestPRDraftsWithoutACurrentVerdict(t *testing.T) {
	t.Parallel()

	t.Run("BUG-008 AC-1: with the tests judge running, factory pr opens or updates the pull request as a draft, naming under Not checked the commits outside items_dir since the verdict's sha, when no passing verdict is current at the head", func(t *testing.T) {
		// The fix lands after the judge's pass and the gate is run again,
		// as the ship step did on T-013 and T-017: the gate is a current
		// pass, the verdict is not.
		w, wt, _ := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Fatalf("a branch with a current passing verdict opened a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); strings.Contains(body, "Tests judge: no") || strings.Contains(body, "since the tests verdict") {
			t.Errorf("a current verdict is listed under Not checked:\n%s", body)
		}
		toolsWrite(t, wt, "a/fix.txt", "the fix\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "fix(T-1): what the review found")
		fix := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): ship notes")
		notes := claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr after the fix exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr ready --undo 7") {
			t.Errorf("the pull request was not turned back into a draft:\n%s", calls)
		}
		if !strings.Contains(out, "draft") {
			t.Errorf("pr does not say it left a draft:\n%s", out)
		}
		body := shipRead(t, bodyFile)
		_, nc, _ := strings.Cut(body, "## Not checked")
		line := ""
		for _, l := range strings.Split(nc, "\n") {
			if strings.Contains(l, "tests judge") {
				line = l
			}
		}
		if !strings.Contains(line, fix) || !strings.Contains(line, "what the review found") {
			t.Errorf("Not checked does not name the fix %s the judge never saw:\n%s", fix, nc)
		}
		if strings.Contains(line, notes) {
			t.Errorf("Not checked names %s, a commit inside items_dir:\n%s", notes, nc)
		}
	})

	t.Run("BUG-008 AC-1: a draft when the verdict is missing, a current fail, or stale through a commit of the branch's own after a base merge; not one when the adapter runs no tests judge", func(t *testing.T) {
		cases := []struct {
			name, extra string
			setup       func(t *testing.T, w, wt string)
			draft       bool
			want        string
		}{
			{"no verdict", "", func(t *testing.T, w, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/judgments/tests.md")
				toolsGit(t, wt, "commit", "-qm", "no verdict")
			}, true, "no tests verdict"},
			{"a current fail", "", func(t *testing.T, w, wt string) {
				shipVerdict(t, wt, "fail")
			}, true, "the tests judge failed"},
			// A clean base merge alone keeps the verdict current (T-029,
			// D-041); a commit of the branch's own after it does not.
			{"a commit of the branch's own after a base merge", "", func(t *testing.T, w, wt string) {
				shipCodeOnMain(t, w, "base.txt", "code on main")
				if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
					t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
				}
				toolsWrite(t, wt, "a/own.txt", "own\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "own change")
			}, true, "own change"},
			{"no tests judge", "judges: [questions]\n", func(t *testing.T, w, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/judgments/tests.md")
				toolsGit(t, wt, "commit", "-qm", "no verdict")
			}, false, ""},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				w, wt, _ := shipPRRepo(t, c.extra)
				c.setup(t, w, wt)
				env, logFile, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				if got := strings.Contains(shipRead(t, logFile), "--draft"); got != c.draft {
					t.Errorf("draft %v, want %v:\n%s", got, c.draft, shipRead(t, logFile))
				}
				_, nc, _ := strings.Cut(shipRead(t, bodyFile), "## Not checked")
				if c.want != "" && !strings.Contains(nc, c.want) {
					t.Errorf("Not checked lacks %q:\n%s", c.want, nc)
				}
				if c.want == "" && strings.Contains(nc, "tests judge") {
					t.Errorf("with no tests judge, Not checked names it:\n%s", nc)
				}
			})
		}
	})
}

// TestPRAfterABaseMerge holds factory pr after a base merge: the verdict, the gate
// and smoke records and the body (T-029, T-023, BUG-008). Each of these is split
// from TestPR, so its subtests run beside TestPR's (T-061).
func TestPRAfterABaseMerge(t *testing.T) {
	t.Parallel()

	t.Run("T-029 AC-1: after factory gate merges a base that brought code, pr opens the pull request ready and the verdict covers the pushed head", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "")
		before := claimGit(wt, "rev-parse", "HEAD")
		shipCodeOnMain(t, w, "base.txt", "code on main")
		onMain := claimGit(w, "rev-parse", "main")
		if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
			t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
		}
		if !shipAncestor(w, onMain, branch) {
			t.Fatalf("the gate did not merge main's code into %s", branch)
		}
		if claimGit(w, "diff", "--name-only", before, branch, "--", ".", ":(exclude)docs/work-items") == "" {
			t.Fatal("the merge brought no code: the test would prove nothing")
		}
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" || got.Next != "sf-ship" {
			t.Fatalf("after a clean base merge the item reads %+v, want verified", got)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") || strings.Contains(calls, "pr ready --undo") {
			t.Errorf("a clean base merge opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		_, sec, _ := strings.Cut(body, "## Tests judge\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if !strings.Contains(sec, "It covers the pushed head") {
			t.Errorf("the Tests judge section does not say the verdict covers the pushed head:\n%s", sec)
		}
		if l := shipNotCheckedJudge(body); l != "" {
			t.Errorf("Not checked names the tests verdict after a clean base merge: %s", l)
		}
	})

	t.Run("T-029 AC-2: a commit of its own or a conflict resolution after the verdict reads stale, and pr drafts naming those and not the base's commits", func(t *testing.T) {
		// check: the item reads built with a stale verdict, and pr opens a
		// draft whose tests-verdict line names want and none of not.
		check := func(t *testing.T, w string, want string, not ...string) {
			t.Helper()
			got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]
			if got.State != "built" || got.Next != "sf-judge-tests" || !slices.ContainsFunc(got.Notes, func(n string) bool { return strings.Contains(n, "the tests verdict is stale") }) {
				t.Fatalf("the item reads %+v, want built with a stale verdict", got)
			}
			env, logFile, bodyFile := shipGH(t)
			if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			if calls := shipRead(t, logFile); !strings.Contains(calls, "--draft") {
				t.Errorf("a stale verdict did not open a draft:\n%s", calls)
			}
			l := shipNotCheckedJudge(shipRead(t, bodyFile))
			if !strings.Contains(l, want) {
				t.Errorf("Not checked does not name %q: %s", want, l)
			}
			for _, n := range not {
				if strings.Contains(l, n) {
					t.Errorf("Not checked names %q, not the branch's own: %s", n, l)
				}
			}
		}

		t.Run("a commit of its own after a clean merge", func(t *testing.T) {
			w, wt, _ := shipPRRepo(t, "")
			shipCodeOnMain(t, w, "base.txt", "code on main")
			if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
				t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
			}
			toolsWrite(t, wt, "a/own.txt", "own\n", 0o644)
			toolsGit(t, wt, "add", "-A")
			toolsGit(t, wt, "commit", "-qm", "own change")
			own := claimGit(wt, "rev-parse", "--short=7", "HEAD")
			check(t, w, own+" own change", "code on main", "Merge")
		})

		t.Run("a conflict with the base resolved by hand", func(t *testing.T) {
			w, wt, _ := shipPRRepo(t, "")
			// lib.txt comes from main; the branch changes its first line and is judged.
			shipCodeOnMain(t, w, "lib.txt", "first")
			toolsGit(t, wt, "fetch", "-q", "origin")
			toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
			toolsWrite(t, wt, "lib.txt", "first, the branch's\n", 0o644)
			toolsGit(t, wt, "commit", "-qam", "the branch's first line")
			shipVerdict(t, wt, "pass")
			// main changes the same line; the branch resolves to a third text.
			toolsWrite(t, w, "lib.txt", "first, main's\n", 0o644)
			toolsGit(t, w, "commit", "-qam", "main's first line")
			toolsGit(t, w, "push", "-q", "origin", "main")
			toolsGit(t, wt, "fetch", "-q", "origin")
			if err := exec.Command("git", "-C", wt, "merge", "-q", "--no-edit", "origin/main").Run(); err == nil {
				t.Fatal("lib.txt did not conflict")
			}
			toolsWrite(t, wt, "lib.txt", "first, both\n", 0o644)
			toolsGit(t, wt, "add", "lib.txt")
			toolsGit(t, wt, "commit", "-qm", "merge main, resolved by hand")
			merge := claimGit(wt, "rev-parse", "--short=7", "HEAD")
			if out, errs, code := shipRun(t, w, nil, "--offline", "gate", "T-1"); code != 0 {
				t.Fatalf("factory gate exited %d:\n%s%s", code, out, errs)
			}
			check(t, w, merge+" merge main, resolved by hand", "main's first line", "the branch's first line")
		})
	})

	t.Run("T-029 AC-3: the gate and smoke records still go stale on a clean base merge", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "  smoke: \"true\"\n")
		shipCodeOnMain(t, w, "base.txt", "code on main")
		toolsGit(t, wt, "fetch", "-q", "origin")
		toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" {
			t.Fatalf("the tests verdict after the clean merge: %+v, want verified", got)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls := shipRead(t, logFile)
		if !strings.Contains(calls, "--draft") {
			t.Errorf("stale records did not open a draft:\n%s", calls)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if !strings.Contains(calls, "statuses/"+head+" -f state=pending -f context=factory/gate -f description=stale: the branch changed since ") {
			t.Errorf("factory/gate on %s is not pending stale:\n%s", head, calls)
		}
		body := shipRead(t, bodyFile)
		_, gate, _ := strings.Cut(body, "## Gate\n")
		gate, _, _ = strings.Cut(gate, "\n## ")
		if !strings.Contains(gate, "The record is stale") {
			t.Errorf("the Gate section does not say the record is stale:\n%s", gate)
		}
		_, nc, _ := strings.Cut(body, "## Not checked")
		if !strings.Contains(nc, "The smoke: the record is stale") {
			t.Errorf("Not checked lacks the stale smoke:\n%s", nc)
		}
		if l := shipNotCheckedJudge(body); l != "" {
			t.Errorf("the tests verdict is listed under Not checked after a clean merge: %s", l)
		}
	})

	t.Run("T-023 AC-6: the body of a covered head says state.CoversHead of its code, the phrase the engine reads to leave verified", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		code := claimGit(wt, "rev-parse", "HEAD~2")
		_, sec, _ := strings.Cut(shipRead(t, bodyFile), "## Tests judge\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if want := state.CoversHead(code, code); !strings.Contains(sec, want) {
			t.Errorf("the Tests judge section lacks %q:\n%s", want, sec)
		}
	})

	t.Run("BUG-008 AC-2: the body names the tests verdict's sha and says whether it covers the pushed head", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		verdictSHA := claimGit(wt, "show", "HEAD^:docs/work-items/T-1/judgments/tests.md")
		_, after, _ := strings.Cut(verdictSHA, "sha: ")
		verdictSHA, _, _ = strings.Cut(after, "\n")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		// The head's code is its last commit outside items_dir: the work
		// commit, below the verdict and the gate record.
		code := claimGit(wt, "rev-parse", "--short=7", "HEAD~2")
		section := func(body string) string {
			_, s, _ := strings.Cut(body, "## Tests judge\n")
			s, _, _ = strings.Cut(s, "\n## ")
			return s
		}
		got := section(shipRead(t, bodyFile))
		for _, want := range []string{verdictSHA[:7], "pass", "It covers the pushed head (its code at " + code + ")"} {
			if !strings.Contains(got, want) {
				t.Errorf("the Tests judge section lacks %q:\n%s", want, got)
			}
		}
		toolsWrite(t, wt, "a/fix.txt", "the fix\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "fix after the verdict")
		code = claimGit(wt, "rev-parse", "--short=7", "HEAD")
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		got = section(shipRead(t, bodyFile))
		for _, want := range []string{verdictSHA[:7], "It does not cover the pushed head (its code at " + code + ")"} {
			if !strings.Contains(got, want) {
				t.Errorf("the Tests judge section lacks %q:\n%s", want, got)
			}
		}
	})
}

// TestPRPostsTheGateStatus holds factory pr posting factory/gate on the pushed sha
// (T-022). Each of these is split
// from TestPR, so its subtests run beside TestPR's (T-061).
func TestPRPostsTheGateStatus(t *testing.T) {
	t.Parallel()

	t.Run("T-022 AC-1: factory pr posts factory/gate on the pushed sha: success for a current pass, failure for a current fail, pending saying why when none or stale; run again on a new head it posts for that head", func(t *testing.T) {
		cases := []struct {
			name, gate string
			setup      func(t *testing.T, wt string)
			want       []string
			link       bool
		}{
			{"a current pass", "true", nil, []string{"-f state=success", "-f description=true passed at "}, true},
			{"a current fail", "false", nil, []string{"-f state=failure", "-f description=false failed (exit 1) at "}, true},
			{"no record", "true", func(t *testing.T, wt string) {
				toolsGit(t, wt, "rm", "-q", "docs/work-items/T-1/gate.md")
				toolsGit(t, wt, "commit", "-qm", "no record")
			}, []string{"-f state=pending", "-f description=no gate record: run factory gate T-1"}, false},
			{"a stale record", "true", func(t *testing.T, wt string) {
				toolsWrite(t, wt, "code.txt", "after the gate\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "code after the gate")
			}, []string{"-f state=pending", "-f description=stale: the branch changed since "}, true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				w, wt, branch := shipPRRepoGate(t, c.gate, "")
				gateSHA := claimGit(wt, "rev-parse", "HEAD^")
				if c.setup != nil {
					c.setup(t, wt)
				}
				env, logFile, _ := shipGH(t)
				out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
				if code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				head := claimGit(wt, "rev-parse", "HEAD")
				if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != head {
					t.Fatalf("origin's %s is %v, want %s", branch, remote, head)
				}
				calls := shipStatusCalls(t, logFile)
				if len(calls) != 1 {
					t.Fatalf("gh api ran %d times, want once:\n%s", len(calls), shipRead(t, logFile))
				}
				want := append([]string{"api --method POST repos/{owner}/{repo}/statuses/" + head + " ", "-f context=factory/gate"}, c.want...)
				if c.name != "no record" {
					want = append(want, gateSHA[:7])
				}
				for _, w := range want {
					if !strings.Contains(calls[0], w) {
						t.Errorf("the status call lacks %q:\n%s", w, calls[0])
					}
				}
				link := "-f target_url=https://forge.test/o/r/blob/" + head + "/docs/work-items/T-1/gate.md"
				if got := strings.Contains(calls[0], link); got != c.link {
					t.Errorf("target_url to gate.md at the head present %v, want %v:\n%s", got, c.link, calls[0])
				}
				if !c.link && strings.Contains(calls[0], "target_url") {
					t.Errorf("a status with no record links somewhere:\n%s", calls[0])
				}
				if c.name != "a current pass" {
					return
				}
				toolsWrite(t, wt, "docs/work-items/T-1/later.md", "items only\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "items only")
				next := claimGit(wt, "rev-parse", "HEAD")
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
				}
				calls = shipStatusCalls(t, logFile)
				if len(calls) != 2 || !strings.Contains(calls[1], "statuses/"+next+" ") || !strings.Contains(calls[1], "-f state=success") {
					t.Errorf("the second run did not post success on the new head %s:\n%s", next, strings.Join(calls, "\n"))
				}
			})
		}
	})

	t.Run("a refused status post exits 1 with the pull request in place", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "")
		env, logFile, _ := shipGH(t)
		out, errs, code := shipRun(t, w, append(env, "GH_API_EXIT=1"), "--offline", "pr", "T-1")
		if code != 1 {
			t.Errorf("factory pr exited %d with the status refused, want 1:\n%s%s", code, out, errs)
		}
		if !strings.Contains(shipRead(t, logFile), "pr create") {
			t.Errorf("the pull request was not created before the status:\n%s", shipRead(t, logFile))
		}
		if !strings.Contains(errs, "factory/gate") {
			t.Errorf("the error does not name factory/gate:\n%s", errs)
		}
	})

	t.Run("a long description is cut to 140 bytes", func(t *testing.T) {
		long := "echo " + strings.Repeat("é", 100)
		w, _, _ := shipPRRepoGate(t, long, "")
		env, logFile, _ := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		calls := shipStatusCalls(t, logFile)
		if len(calls) != 1 {
			t.Fatalf("gh api ran %d times", len(calls))
		}
		_, rest, _ := strings.Cut(calls[0], "-f description=")
		desc, _, _ := strings.Cut(rest, " -f target_url=")
		if len(desc) > 140 || !utf8.ValidString(desc) || !strings.HasPrefix(desc, "echo é") {
			t.Errorf("the description is %d bytes, valid UTF-8 %v: %q", len(desc), utf8.ValidString(desc), desc)
		}
	})
}

// TestPRSmokeAndForges holds factory pr's Smoke section, a stale gate record and
// the forges (T-018, T-013). Each of these is split
// from TestPR, so its subtests run beside TestPR's (T-061).
func TestPRSmokeAndForges(t *testing.T) {
	t.Parallel()

	t.Run("T-018 AC-2: factory pr carries the smoke result beside the evidence table, and a failing smoke still opens the pull request", func(t *testing.T) {
		for _, c := range []struct {
			name, smoke, marker, result string
			draft                       bool
		}{
			{"a passing smoke", "echo SMOKE-OK", "SMOKE-OK", "pass (exit 0)", false},
			{"a failing smoke", "echo SMOKE-BAD; exit 4", "SMOKE-BAD", "fail (exit 4)", true},
		} {
			t.Run(c.name, func(t *testing.T) {
				w, _, branch := shipPRRepo(t, "  smoke: \""+c.smoke+"\"\n")
				gateSHA := claimGit(w, "rev-parse", branch+"^")
				env, logFile, bodyFile := shipGH(t)
				out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
				if code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				calls := shipRead(t, logFile)
				if !strings.Contains(calls, "pr create --head "+branch) {
					t.Fatalf("the pull request was not opened:\n%s", calls)
				}
				if strings.Contains(calls, "--draft") != c.draft {
					t.Errorf("draft is %v, want %v:\n%s", !c.draft, c.draft, calls)
				}
				body := shipRead(t, bodyFile)
				ev, gate, smoke, tests := strings.Index(body, "## Evidence"), strings.Index(body, "## Gate"), strings.Index(body, "## Smoke"), strings.Index(body, "## Tests judge")
				if ev < 0 || gate < ev || smoke < gate || tests < smoke {
					t.Fatalf("the body's sections are not Evidence, Gate, Smoke, Tests judge in order (%d %d %d %d):\n%s", ev, gate, smoke, tests, body)
				}
				if strings.Contains(body[gate:smoke], c.marker) {
					t.Errorf("the Gate section holds the smoke's output:\n%s", body[gate:smoke])
				}
				sec := body[smoke:tests]
				for _, want := range []string{"`" + c.smoke + "`", gateSHA, c.result, c.marker} {
					if !strings.Contains(sec, want) {
						t.Errorf("the Smoke section lacks %q:\n%s", want, sec)
					}
				}
				notChecked := body[strings.Index(body, "## Not checked"):]
				if strings.Contains(notChecked, "The smoke") != c.draft {
					t.Errorf("Not checked names the smoke: %v, want %v:\n%s", !c.draft, c.draft, notChecked)
				}
			})
		}
		t.Run("forge none: shipped.md holds the same Smoke section", func(t *testing.T) {
			w, _, branch := shipPRRepo(t, "  smoke: \"echo SMOKE-BAD; exit 4\"\nforge: none\n")
			if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
			sec := rec[strings.Index(rec, "## Smoke"):]
			if !strings.Contains(sec, "SMOKE-BAD") || !strings.Contains(sec, "fail (exit 4)") || !strings.Contains(rec, "- The smoke:") {
				t.Errorf("shipped.md lacks the failing smoke:\n%s", rec)
			}
		})
	})

	t.Run("with no smoke command declared, the pull request says so under Smoke and Not checked", func(t *testing.T) {
		w, _, _ := shipPRRepo(t, "")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Errorf("no smoke declared opened a draft:\n%s", calls)
		}
		body := shipRead(t, bodyFile)
		for _, want := range []string{"## Smoke\n\nNo smoke command is declared (commands.smoke).", "- The running application: no smoke command is declared"} {
			if !strings.Contains(body, want) {
				t.Errorf("the body lacks %q:\n%s", want, body)
			}
		}
	})

	t.Run("a gate record from before the smoke, or for another smoke command, opens a draft", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "  smoke: \"echo SMOKE-OK\"\n")
		rel := "docs/work-items/T-1/gate.md"
		b := shipRead(t, filepath.Join(wt, rel))
		toolsWrite(t, wt, rel, strings.Replace(b, "smoke_command: echo SMOKE-OK", "smoke_command: echo OTHER", 1), 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): another smoke")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "--draft") {
			t.Errorf("a record of another smoke command did not open a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "not a record of the adapter's smoke command") {
			t.Errorf("the Smoke section does not say the record is another command's:\n%s", body)
		}
	})

	t.Run("T-013 AC-3: with forge none, factory pr commits shipped.md with the same sections and pushes; run again it adds no commit", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: none\n")
		env, logFile, _ := shipGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if _, err := os.Stat(logFile); err == nil {
			t.Errorf("forge none ran gh (it posts no status):\n%s", shipRead(t, logFile))
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		if msg := claimGit(wt, "log", "-1", "--format=%s"); msg != "chore(T-1): shipped record" {
			t.Errorf("the last commit reads %q", msg)
		}
		rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
		for _, want := range []string{"TEMPLATE-MARKER", "## Evidence", "| AC-1 x | `a/one_test.go:1` | pass |", "## Gate", "## Not checked"} {
			if !strings.Contains(rec, want) {
				t.Errorf("shipped.md lacks %q:\n%s", want, rec)
			}
		}
		if remote := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)); len(remote) == 0 || remote[0] != head {
			t.Errorf("origin's %s is %v, want %s", branch, remote, head)
		}
		if out, errs, code = shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed again: %s, was %s", again, head)
		}
	})

	t.Run("a stale gate record opens a draft and says so", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		toolsWrite(t, wt, "code.txt", "after the gate\n", 0o644)
		toolsGit(t, wt, "add", "-A")
		toolsGit(t, wt, "commit", "-qm", "code after the gate")
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || !strings.Contains(calls, "--draft") {
			t.Errorf("a stale gate did not open a draft:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "stale") {
			t.Errorf("the body does not say the gate is stale:\n%s", body)
		}
	})

	t.Run("an unknown forge is an error before anything is pushed", func(t *testing.T) {
		// Set after the claim: Parse refuses the forge, so a claim under it
		// would fail too (BUG-038, D-193).
		w, wt, branch := shipPRRepo(t, "")
		a, err := os.ReadFile(filepath.Join(w, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		toolsWrite(t, w, ".claude/factory.yml", string(a)+"forge: elsewhere\n", 0o644)
		toolsGit(t, w, "commit", "-qam", "forge elsewhere")
		toolsGit(t, w, "push", "-q", "origin", "main")
		before := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch)
		out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1")
		if code != 1 || !strings.Contains(errs, "elsewhere") {
			t.Errorf("exit %d, want 1 naming the forge:\n%s%s", code, out, errs)
		}
		if after := claimGit(w, "ls-remote", "origin", "refs/heads/"+branch); after != before || strings.Contains(after, claimGit(wt, "rev-parse", "HEAD")) {
			t.Errorf("pr pushed with an unknown forge")
		}
	})
}

// TestPRDecisions holds factory pr's Decisions section (T-027). Each of these is split
// from TestPR, so its subtests run beside TestPR's (T-061).
func TestPRDecisions(t *testing.T) {
	t.Parallel()

	t.Run("T-027 AC-1: factory pr's body has a Decisions section naming each decision file the branch adds or changes against the base, with its title and status; with forge none shipped.md carries it and a second run adds no commit", func(t *testing.T) {
		onMain := map[string]string{
			"docs/decisions/D-001.md": "# D-001 — the first call\n\n**status**: accepted\n",
			"docs/decisions/D-003.md": "# D-003 — a call to delete\n\n**status**: accepted\n",
		}
		onBranch := map[string]string{
			"docs/decisions/D-001.md":  "# D-001 — the first call, revised\n\n**status**: accepted\n\nMore.\n",
			"docs/decisions/D-002.md":  "# D-002 — the second call\n\n**Date**: 2026-11-12\n\n**status**: accepted\n",
			"docs/decisions/D-003.md":  "",
			"docs/other.md":            "# D-009 — not a decision\n",
			"docs/decisions/D-005.md":  "# D-005 — written on Windows\r\n\r\n**status**: accepted\r\n",
			"docs/decisions/notes.txt": "# not a decision either\n",
		}
		decisions := func(t *testing.T, body string) string {
			t.Helper()
			_, d, ok := strings.Cut(body, "## Decisions\n")
			if !ok {
				t.Fatalf("the body has no Decisions section:\n%s", body)
			}
			d, _, _ = strings.Cut(d, "\n## ")
			return d
		}
		check := func(t *testing.T, d string) {
			t.Helper()
			for _, want := range []string{"- `docs/decisions/D-001.md`: D-001 — the first call, revised (accepted)", "- `docs/decisions/D-002.md`: D-002 — the second call (accepted)", "- `docs/decisions/D-005.md`: D-005 — written on Windows (accepted)\n"} {
				if !strings.Contains(d, want) {
					t.Errorf("the Decisions section lacks %q:\n%s", want, d)
				}
			}
			for _, not := range []string{"D-003", "other.md", "notes.txt", "\r", "(proposed)", "waiting for the owner"} {
				if strings.Contains(d, not) {
					t.Errorf("the Decisions section names %q:\n%s", not, d)
				}
			}
			if strings.Index(d, "D-001.md") > strings.Index(d, "D-002.md") {
				t.Errorf("the decisions are not sorted by path:\n%s", d)
			}
		}

		w, _, _ := shipPRRepoFiles(t, "true", "decisions: docs/decisions\n", onMain, onBranch)
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		check(t, decisions(t, body))
		if strings.Index(body, "## Decisions") > strings.Index(body, "## Evidence") {
			t.Errorf("Decisions does not come before Evidence:\n%s", body)
		}

		w, wt, branch := shipPRRepoFiles(t, "true", "decisions: docs/decisions/\nforge: none\n", onMain, onBranch)
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr (forge none) exited %d:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		check(t, decisions(t, claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")))
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed shipped.md again: %s, was %s", again, head)
		}
	})

	t.Run("T-027 AC-2: with no decision file added or changed the Decisions section says no decision changed; with no decisions in the adapter it says the repository declares none", func(t *testing.T) {
		for _, c := range []struct{ name, extra, onMainPath, want string }{
			{"none changed", "decisions: docs/decisions\n", "docs/decisions/D-001.md", "No decision changed: the branch adds or changes no file under docs/decisions/."},
			{"none declared", "", "docs/decisions/D-001.md", "The repository declares no decisions (the adapter has no decisions)."},
			{"one-file form", "decisions: docs/decisions.md\n", "docs/decisions.md", "Decisions are one file, docs/decisions.md: the one-file form is not read."},
		} {
			t.Run(c.name, func(t *testing.T) {
				onMain := map[string]string{c.onMainPath: "# D-001 — a call\n\n**status**: proposed\n"}
				onBranch := map[string]string{"docs/other.md": "not a decision\n"}
				if c.name == "none declared" {
					onBranch["docs/decisions/D-002.md"] = "# D-002 — added, but undeclared\n\n**status**: proposed\n"
				}
				if c.name == "one-file form" {
					onBranch[c.onMainPath] = "# D-001 — a call\n\n**status**: proposed\n\n## D-002 — another\n\n**status**: proposed\n"
				}
				w, _, _ := shipPRRepoFiles(t, "true", c.extra, onMain, onBranch)
				env, logFile, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				body := shipRead(t, bodyFile)
				_, d, ok := strings.Cut(body, "## Decisions\n\n")
				if !ok {
					t.Fatalf("the body has no Decisions section:\n%s", body)
				}
				d, _, _ = strings.Cut(d, "\n## ")
				if strings.TrimSpace(d) != c.want {
					t.Errorf("the Decisions section reads %q, want %q", strings.TrimSpace(d), c.want)
				}
				if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
					t.Errorf("a green branch opened a draft:\n%s", calls)
				}
			})
		}

		t.Run("a diff git cannot make is said, the same on every run", func(t *testing.T) {
			w, wt, branch := shipPRRepoFiles(t, "true", "decisions: docs/decisions\nforge: none\n", nil, map[string]string{"docs/decisions/D-002.md": "# D-002 — a call\n\n**status**: proposed\n"})
			// The base is rewritten to a history the branch shares nothing with.
			toolsGit(t, w, "switch", "-q", "--orphan", "rewritten")
			toolsWrite(t, w, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  gate: \"true\"\n  test: sh {paths}\ndecisions: docs/decisions\nforge: none\n", 0o644)
			toolsWrite(t, w, "docs/work-items/T-1.md", claimItem("T-1", "Ship it", "pending", "feature"), 0o644)
			toolsGit(t, w, "add", "-A")
			toolsGit(t, w, "commit", "-qm", "rewritten base")
			toolsGit(t, w, "push", "-qf", "origin", "HEAD:main")
			toolsGit(t, w, "fetch", "-q", "origin")
			out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1")
			if code != 0 {
				t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
			}
			head := claimGit(wt, "rev-parse", "HEAD")
			rec := claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md")
			_, d, _ := strings.Cut(rec, "## Decisions\n\n")
			d, _, _ = strings.Cut(d, "\n## ")
			if !strings.HasPrefix(d, "The decisions could not be read") {
				t.Errorf("the Decisions section does not say the diff failed:\n%s", d)
			}
			if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
				t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
			}
			if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
				t.Errorf("the second run committed shipped.md again: %s, was %s\n%s", again, head, claimGit(wt, "diff", head, again))
			}
		})
	})

	t.Run("T-027 AC-3: a proposed decision is listed apart as waiting for the owner, and the pull request still opens ready", func(t *testing.T) {
		onBranch := map[string]string{
			"docs/decisions/D-002.md": "# D-002 — an agent's call\n\n**status**: proposed\n",
			"docs/decisions/D-003.md": "# D-003 — an owner's call\n\n**status**: accepted\n",
			"docs/decisions/D-004.md": "# D-004 — no status here\n\nStatus: proposed\n",
		}
		w, _, _ := shipPRRepoFiles(t, "true", "decisions: docs/decisions\n", nil, onBranch)
		env, logFile, bodyFile := shipGH(t)
		out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1")
		if code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		_, d, _ := strings.Cut(body, "## Decisions\n\n")
		d, _, _ = strings.Cut(d, "\n## ")
		proposed, rest, ok := strings.Cut(d, "Added or changed, not proposed:")
		if !ok || !strings.HasPrefix(proposed, "Proposed, waiting for the owner:") {
			t.Fatalf("the Decisions section does not list the proposed ones first, apart:\n%s", d)
		}
		if !strings.Contains(proposed, "- `docs/decisions/D-002.md`: D-002 — an agent's call (proposed)") || strings.Contains(proposed, "D-003") || strings.Contains(proposed, "D-004") {
			t.Errorf("the proposed list is wrong:\n%s", proposed)
		}
		rest, unread, ok := strings.Cut(rest, "Status not read")
		if !ok || !strings.Contains(unread, "- `docs/decisions/D-004.md`: D-004 — no status here (no status line)") {
			t.Errorf("a decision with no **status** line is not listed apart as not read:\n%s", d)
		}
		if !strings.Contains(rest, "- `docs/decisions/D-003.md`: D-003 — an owner's call (accepted)") || strings.Contains(rest, "D-002") || strings.Contains(rest, "D-004") {
			t.Errorf("the not-proposed list is wrong:\n%s", rest)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || strings.Contains(calls, "--draft") {
			t.Errorf("a proposed decision made the pull request a draft, or none was created:\n%s", calls)
		}
		if !strings.Contains(out, "(ready)") {
			t.Errorf("pr does not say ready:\n%s", out)
		}
	})
}
