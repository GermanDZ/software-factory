package statustest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// acItem is T-7 claimed (in-progress) with the given acceptance lines and a
// Notes line, so a revise that keeps the criteria still changes the blob.
func acItem(note string, acs ...string) string {
	s := "---\nid: T-7\ntitle: T-7 title\nstatus: in-progress\nkind: feature\npriority: medium\nmilestone: M1\nacceptance:\n"
	for _, a := range acs {
		s += "  - \"" + a + "\"\n"
	}
	return s + "---\n\n# T-7\n\n## Notes\n\n- " + note + "\n"
}

var stopACs = []string{"AC-1 the export lists every row", "AC-2 the export names its columns"}

// stopLoop is a clone with T-7 claimed and built on feat/T-7-x, the base's
// adapter given extra lines (judge_rounds, say).
type stopLoop struct {
	t     *testing.T
	dir   string
	n     int // stops written so far
	stops []loopStop
}

// loopStop is one stop the fixture committed: the commit and the item blob
// it pinned.
type loopStop struct{ commit, sha string }

func newStopLoop(t *testing.T, extra string) *stopLoop {
	t.Helper()
	dir := clone(t, map[string]string{"docs/work-items/T-7.md": item("T-7", "pending")})
	if extra != "" {
		write(t, dir, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\n"+extra)
		sh(t, dir, "git", "commit", "-qam", "adapter")
		sh(t, dir, "git", "push", "-q", "origin", "main")
	}
	sh(t, dir, "git", "switch", "-qc", "feat/T-7-x")
	write(t, dir, "docs/work-items/T-7.md", acItem("claimed", stopACs...))
	write(t, dir, "main.go", "package main\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "claim T-7")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-x")
	return &stopLoop{t: t, dir: dir}
}

// stop commits a current spec-mismatch stop at the item's blob, with one
// finding naming its number.
func (l *stopLoop) stop() loopStop {
	l.t.Helper()
	l.n++
	sha := strings.TrimSpace(sh(l.t, l.dir, "git", "hash-object", "docs/work-items/T-7.md"))
	write(l.t, l.dir, stopPath, "---\nkind: spec-mismatch\nsha: "+sha+"\n---\n\nThe build stopped.\n\n"+
		fmt.Sprintf("- AC-1 needs an Export API that does not exist (api.go:12), stop %d\n- rewrite AC-1 to name the Report API, stop %d\n", l.n, l.n))
	sh(l.t, l.dir, "git", "add", "-A")
	sh(l.t, l.dir, "git", "commit", "-qm", "docs(T-7): build stopped")
	sh(l.t, l.dir, "git", "push", "-q")
	s := loopStop{commit: strings.TrimSpace(sh(l.t, l.dir, "git", "rev-parse", "HEAD")), sha: sha}
	l.stops = append(l.stops, s)
	return s
}

// revise rewrites the item with acs and a new Notes line, which stales the
// stop before it.
func (l *stopLoop) revise(acs ...string) {
	l.t.Helper()
	write(l.t, l.dir, "docs/work-items/T-7.md", acItem(fmt.Sprintf("criteria stand, revise %d", l.n), acs...))
	sh(l.t, l.dir, "git", "commit", "-qam", "docs(T-7): criteria revised")
	sh(l.t, l.dir, "git", "push", "-q")
}

// unchanged writes n stops, each but the last followed by a revise that
// keeps the criteria.
func (l *stopLoop) unchanged(n int) {
	l.t.Helper()
	for i := 0; i < n; i++ {
		if i > 0 {
			l.revise(stopACs...)
		}
		l.stop()
	}
}

func (l *stopLoop) owner(verdict string) {
	l.t.Helper()
	write(l.t, l.dir, "docs/work-items/T-7/judgments/owner.md", "---\njudge: owner\nverdict: "+verdict+"\nsha: "+
		strings.TrimSpace(sh(l.t, l.dir, "git", "hash-object", "docs/work-items/T-7.md"))+"\n---\n\n## Reasons\n\n- the export needs a person's call\n")
	sh(l.t, l.dir, "git", "add", "-A")
	sh(l.t, l.dir, "git", "commit", "-qm", "docs(T-7): owner judged")
	sh(l.t, l.dir, "git", "push", "-q")
}

func (l *stopLoop) want(state, next string) []string {
	l.t.Helper()
	s := t7(l.t, l.dir)
	if s.State != state || s.Next != next {
		l.t.Fatalf("after %d stops: want %s, next %s: %+v", l.n, state, next, s)
	}
	return s.Notes
}

// stopRounds is the rounds status --json carries for T-7.
func stopRounds(t *testing.T, dir string) []struct {
	Judge, Subject, Commit string
	Findings               []string
} {
	t.Helper()
	out := factory(t, dir, "--json", "status", "--all")
	type row struct {
		ID     string `json:"id"`
		Rounds []struct {
			Judge, Subject, Commit string
			Findings               []string
		} `json:"rounds"`
	}
	var rows []row
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		var one row
		if err := json.Unmarshal([]byte(out), &one); err != nil {
			t.Fatalf("status --json: %v\n%s", err, out)
		}
		rows = []row{one}
	}
	for _, r := range rows {
		if r.ID == "T-7" {
			return r.Rounds
		}
	}
	t.Fatalf("no T-7 in:\n%s", out)
	return nil
}

func TestBuildStopCount(t *testing.T) {
	t.Parallel()
	t.Run("T-076 AC-1: three spec-mismatch stops with unchanged criteria, the last current, read needs-owner, next sf-judge-owner, in status and status --json, with the stops and the last stop's findings; two read unready, next sf-revise-item", func(t *testing.T) {
		l := newStopLoop(t, "")
		l.unchanged(2)
		notes := l.want("unready", "sf-revise-item")
		if hasNote(notes, "the build stopped on it") {
			t.Fatalf("two stops counted as a loop: %q", notes)
		}
		l.revise(stopACs...)
		l.stop()
		notes = l.want("needs-owner", "sf-judge-owner")
		joined := strings.Join(notes, "\n")
		if !strings.Contains(joined, "the build stopped on it 3 times with its criteria unchanged") || !strings.Contains(joined, "the owner judge decides") {
			t.Fatalf("no loop note: %q", notes)
		}
		for _, s := range l.stops {
			if !strings.Contains(joined, s.sha[:7]+" (stop "+s.commit[:7]+")") {
				t.Fatalf("the note does not name stop %s at %s: %q", s.commit[:7], s.sha[:7], notes)
			}
		}
		if !hasNote(notes, "(api.go:12), stop 3") || hasNote(notes, "(api.go:12), stop 2") || hasNote(notes, "(api.go:12), stop 1") {
			t.Fatalf("the notes are not the last stop's findings: %q", notes)
		}
		rs := stopRounds(t, l.dir)
		if len(rs) != 3 {
			t.Fatalf("rounds: %+v", rs)
		}
		for i, r := range rs {
			if r.Judge != "build" || r.Subject != l.stops[i].sha || r.Commit != l.stops[i].commit || len(r.Findings) != 2 || !strings.Contains(r.Findings[0], fmt.Sprintf("stop %d", i+1)) {
				t.Fatalf("round %d: %+v, want stop %+v", i+1, r, l.stops[i])
			}
		}
		text := statusLine(t, l.dir)
		var line string
		for _, ln := range strings.Split(text, "\n") {
			if strings.HasPrefix(ln, "T-7 ") {
				line = ln
			}
		}
		if !strings.Contains(line, "needs-owner") || !strings.Contains(line, "sf-judge-owner") || !strings.Contains(text, "the build stopped on it 3 times") {
			t.Fatalf("status:\n%s", text)
		}
	})

	t.Run("T-076 AC-2: a revise that changed the acceptance list between the first and second stops restarts the count: three stops read unready, next sf-revise-item", func(t *testing.T) {
		for name, changed := range map[string][]string{
			"edited":  {"AC-1 the export lists every row and its total", "AC-2 the export names its columns"},
			"added":   {stopACs[0], stopACs[1], "AC-3 the export is sorted"},
			"removed": {stopACs[0]},
		} {
			t.Run(name, func(t *testing.T) {
				l := newStopLoop(t, "")
				l.stop()
				l.revise(changed...)
				l.stop()
				l.revise(changed...)
				l.stop()
				notes := l.want("unready", "sf-revise-item")
				if hasNote(notes, "the build stopped on it") {
					t.Fatalf("a changed list did not restart the count: %q", notes)
				}
				// One more unchanged stop is the third since the change.
				l.revise(changed...)
				l.stop()
				l.want("needs-owner", "sf-judge-owner")
			})
		}
	})

	t.Run("T-076 AC-3: judge_rounds 5 reads unready at three unchanged stops and needs-owner at five; judge_rounds 0 never reads needs-owner", func(t *testing.T) {
		l := newStopLoop(t, "judge_rounds: 5\n")
		l.unchanged(3)
		l.want("unready", "sf-revise-item")
		l.revise(stopACs...)
		l.stop()
		l.want("unready", "sf-revise-item")
		l.revise(stopACs...)
		l.stop()
		notes := l.want("needs-owner", "sf-judge-owner")
		if !hasNote(notes, "the build stopped on it 5 times") {
			t.Fatalf("notes: %q", notes)
		}

		l = newStopLoop(t, "judge_rounds: 0\n")
		l.unchanged(6)
		l.want("unready", "sf-revise-item")
	})

	t.Run("T-076 AC-4: an owner answered after the stops reads unready, next sf-revise-item, while the stop is current and its usual next once stale; three further unchanged stops read needs-owner again; an owner person after the last stop reads needs-person", func(t *testing.T) {
		l := newStopLoop(t, "")
		l.unchanged(3)
		l.want("needs-owner", "sf-judge-owner")
		l.owner("answered")
		l.want("unready", "sf-revise-item")
		l.revise(stopACs...)
		notes := l.want("building", "sf-build")
		if !hasNote(notes, "the build stop is stale") {
			t.Fatalf("notes: %q", notes)
		}
		l.stop()
		l.want("unready", "sf-revise-item")
		l.revise(stopACs...)
		l.stop()
		l.want("unready", "sf-revise-item")
		l.revise(stopACs...)
		l.stop()
		notes = l.want("needs-owner", "sf-judge-owner")
		if !hasNote(notes, "the build stopped on it 3 times") || !hasNote(notes, l.stops[3].commit[:7]) || hasNote(notes, l.stops[2].commit[:7]) {
			t.Fatalf("the count after answered is not the three later stops: %q", notes)
		}

		l = newStopLoop(t, "")
		l.unchanged(3)
		l.owner("person")
		notes = l.want("needs-person", "person")
		if !hasNote(notes, "passed it to a person") {
			t.Fatalf("notes: %q", notes)
		}
	})
}

func TestBuildStopOwnerBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-076 AC-5: factory brief <ID> --step judge-owner for an item the build stopped on three times shows every stop's findings under its commit and item sha, and names build again with a call, rewrite the criteria, re-plan, split, park and pass it to a person", func(t *testing.T) {
		l := newStopLoop(t, "")
		l.unchanged(3)
		out := factory(t, l.dir, "brief", "T-7", "--step", "judge-owner")
		at := strings.Index(out, "## The rounds")
		if at < 0 {
			t.Fatalf("no rounds part:\n%s", out)
		}
		rounds := out[at:]
		if end := strings.Index(rounds[1:], "\n## "); end >= 0 {
			rounds = rounds[:end+1]
		}
		if !strings.Contains(rounds, "The build stopped on it 3 times with its criteria unchanged") || strings.Contains(rounds, "the build judge") {
			t.Fatalf("the rounds part is worded for a judge:\n%s", rounds)
		}
		last := -1
		for i, s := range l.stops {
			head := fmt.Sprintf("### Stop %d: at item %s (stop commit %s)", i+1, s.sha[:7], s.commit[:7])
			h := strings.Index(rounds, head)
			if h <= last {
				t.Fatalf("stop %d's heading %q missing or out of order:\n%s", i+1, head, rounds)
			}
			last = h
			body := rounds[h+len(head):]
			if next := strings.Index(body, "### Stop"); next >= 0 {
				body = body[:next]
			}
			for _, f := range []string{fmt.Sprintf("- AC-1 needs an Export API that does not exist (api.go:12), stop %d", i+1), fmt.Sprintf("- rewrite AC-1 to name the Report API, stop %d", i+1)} {
				if !strings.Contains(body, f) {
					t.Fatalf("stop %d lacks %q:\n%s", i+1, f, body)
				}
			}
		}
		sat := strings.Index(out, "### An item the build stopped on `judge_rounds` times")
		if sat < 0 {
			t.Fatalf("no build-stop section in the owner judge's brief:\n%s", out)
		}
		section := out[sat:]
		if end := strings.Index(section[1:], "\n## "); end >= 0 {
			section = section[:end+1]
		}
		if end := strings.Index(section[1:], "\n### "); end >= 0 {
			section = section[:end+1]
		}
		for _, want := range []string{
			"**Build again with a call**", "**Rewrite the criteria**", "**Re-plan**", "**Split**", "**Park**", "**Pass it to a person**",
			"`## For the build session`", "`acceptance`", "`status: parked`", "[tried]", "`verdict: person`", "sf-build", "sf-revise-item",
		} {
			if !strings.Contains(section, want) {
				t.Errorf("the build-stop section lacks %q:\n%s", want, section)
			}
		}
	})
}
