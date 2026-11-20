package prtest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The finding lines the verdicts below carry.
const (
	nitLine = "Nit: a/one_test.go:1: name it"
	preLine = "Pre-existing: b.go:2: nil map; init it"
)

// findingsVerdict rewrites T-1's tests verdict in wt with the given result,
// keeping the sha it names, and commits it with the findings as its body.
func findingsVerdict(t *testing.T, wt, verdict string, findings ...string) {
	t.Helper()
	p := filepath.Join(wt, "docs/work-items/T-1/judgments/tests.md")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	sha := regexp.MustCompile(`(?m)^sha: (\S+)$`).FindStringSubmatch(string(b))
	if sha == nil {
		t.Fatalf("no sha in the verdict:\n%s", b)
	}
	body := "---\njudge: tests\nverdict: " + verdict + "\nsha: " + sha[1] + "\n---\n\n| Criterion | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |\n\n## Findings\n\n"
	for _, f := range findings {
		body += "- " + f + "\n"
	}
	toolsWrite(t, wt, "docs/work-items/T-1/judgments/tests.md", body, 0o644)
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", "docs(T-1): tests judged")
}

// notChecked is the body's Not checked section.
func notChecked(body string) string {
	_, nc, _ := strings.Cut(body, "## Not checked")
	return nc
}

func TestPRCarriesTheVerdictsFindings(t *testing.T) {
	t.Parallel()

	t.Run("T-047 AC-1: a current pass whose findings are all Nit or Pre-existing reads verified, next sf-ship, and factory pr lists each line under Not checked with the reason tests judge: <severity>, once, even when ship-notes.md already holds it", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		findingsVerdict(t, wt, "pass", nitLine, preLine)
		if got := states(t, factory(t, w, "--json", "state", "T-1"))["T-1"]; got.State != "verified" || got.Next != "sf-ship" {
			t.Fatalf("a pass with Nit and Pre-existing lines reads %s → %s, want verified → sf-ship", got.State, got.Next)
		}
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); strings.Contains(calls, "--draft") {
			t.Errorf("a pass's findings made the pull request a draft:\n%s", calls)
		}
		nc := notChecked(shipRead(t, bodyFile))
		for _, want := range []string{"- " + nitLine + " (tests judge: Nit)", "- " + preLine + " (tests judge: Pre-existing)"} {
			if n := strings.Count(nc, want); n != 1 {
				t.Errorf("Not checked holds %q %d times, want once:\n%s", want, n, nc)
			}
		}
		if !strings.Contains(nc, "the colour of the button") {
			t.Errorf("the ship notes' own line is gone:\n%s", nc)
		}

		// ship-notes.md already holds the Nit line, and the Pre-existing
		// one with the id the ship filed it as: each is still listed once,
		// as the ship wrote it, with the reason.
		toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n\n## Not checked\n\n- "+nitLine+"\n- "+preLine+"; filed as T-9\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): ship notes")
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		nc = notChecked(shipRead(t, bodyFile))
		for _, c := range []struct {
			text string
			want string
		}{
			{nitLine, "- " + nitLine + " (tests judge: Nit)"},
			{preLine, "- " + preLine + "; filed as T-9 (tests judge: Pre-existing)"},
		} {
			if n := strings.Count(nc, c.text); n != 1 {
				t.Errorf("Not checked holds %q %d times, want once:\n%s", c.text, n, nc)
			}
			if !strings.Contains(nc, c.want) {
				t.Errorf("Not checked lacks %q:\n%s", c.want, nc)
			}
		}
	})

	t.Run("T-047 AC-1: with forge none, shipped.md lists the lines once and a second run adds no commit", func(t *testing.T) {
		w, wt, branch := shipPRRepo(t, "forge: none\n")
		findingsVerdict(t, wt, "pass", nitLine, preLine)
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		head := claimGit(wt, "rev-parse", "HEAD")
		nc := notChecked(claimGit(w, "show", branch+":docs/work-items/T-1/shipped.md"))
		for _, want := range []string{"- " + nitLine + " (tests judge: Nit)", "- " + preLine + " (tests judge: Pre-existing)"} {
			if n := strings.Count(nc, want); n != 1 {
				t.Errorf("shipped.md's Not checked holds %q %d times, want once:\n%s", want, n, nc)
			}
		}
		if out, errs, code := shipRun(t, w, nil, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("second factory pr exited %d:\n%s%s", code, out, errs)
		}
		if again := claimGit(wt, "rev-parse", "HEAD"); again != head {
			t.Errorf("the second run committed again: %s, was %s", again, head)
		}
	})

	t.Run("T-047 AC-1: a stale pass, or a current fail, carries none of its lines", func(t *testing.T) {
		for _, c := range []struct {
			name  string
			setup func(t *testing.T, wt string)
		}{
			{"a stale pass", func(t *testing.T, wt string) {
				findingsVerdict(t, wt, "pass", nitLine, preLine)
				toolsWrite(t, wt, "a/fix.txt", "after the judge\n", 0o644)
				toolsGit(t, wt, "add", "-A")
				toolsGit(t, wt, "commit", "-qm", "fix(T-1): after the judge")
			}},
			{"a current fail", func(t *testing.T, wt string) {
				findingsVerdict(t, wt, "fail", "Important: a.go:1: wrong", nitLine, preLine)
			}},
		} {
			t.Run(c.name, func(t *testing.T) {
				w, wt, _ := shipPRRepo(t, "")
				c.setup(t, wt)
				env, _, bodyFile := shipGH(t)
				if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
					t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
				}
				if body := shipRead(t, bodyFile); strings.Contains(body, "name it") || strings.Contains(body, "nil map") {
					t.Errorf("a verdict that does not cover the head carried its lines:\n%s", body)
				}
			})
		}
	})

	t.Run("a clean pass's no findings line is not carried, and a finding inside another is still listed once, with a bullet standing for one finding only", func(t *testing.T) {
		w, wt, _ := shipPRRepo(t, "")
		findingsVerdict(t, wt, "pass", "no findings")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if nc := notChecked(shipRead(t, bodyFile)); strings.Contains(nc, "no findings") {
			t.Errorf("a clean pass carried its no findings line:\n%s", nc)
		}

		long, short := "Nit: a.go:1: name it X", "Nit: a.go:1: name it"
		findingsVerdict(t, wt, "pass", long, short)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		nc := notChecked(shipRead(t, bodyFile))
		for _, want := range []string{"- " + long + " (tests judge: Nit)", "- " + short + " (tests judge: Nit)"} {
			if n := strings.Count(nc, want); n != 1 {
				t.Errorf("Not checked holds %q %d times, want once:\n%s", want, n, nc)
			}
		}

		// One ship-notes bullet holding both texts stands for the first only;
		// a bullet that mentions the judge elsewhere still gains the reason.
		toolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Not checked\n\n- "+long+"; see tests judge: round 1\n", 0o644)
		toolsGit(t, wt, "commit", "-qam", "docs(T-1): ship notes")
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		nc = notChecked(shipRead(t, bodyFile))
		for _, want := range []string{"- " + long + "; see tests judge: round 1 (tests judge: Nit)", "- " + short + " (tests judge: Nit)"} {
			if n := strings.Count(nc, want); n != 1 {
				t.Errorf("Not checked holds %q %d times, want once:\n%s", want, n, nc)
			}
		}
	})
}
