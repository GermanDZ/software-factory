package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// queueFake is a claude that writes its prompt's first line to $FAKE_LOG,
// changes nothing and reports a cheap session, so the step does not
// advance and the run goes on to another pass.
const queueFake = `#!/bin/sh
head -n 1 >> "$FAKE_LOG"
cat > /dev/null
echo '{"session_id":"q1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"done"}'
`

// queueItem is a pending feature; with tried, its AC-2 is [tried].
func queueItem(id, status string, tried bool) string {
	ac := `  - "AC-1 it works"` + "\n"
	if tried {
		ac += `  - "AC-2 [tried] drive it and say it feels right"` + "\n"
	}
	return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: feature\npriority: medium\nacceptance:\n" + ac + "---\n\n# " + id + "\n"
}

// queueRun is a runner over a clone whose base holds two rows waiting on a
// person, D-001 needs-person (an owner verdict of person) and T-3 done
// with an open [tried] AC-2 (a try row), and two ready features, T-1 with
// a [tried] criterion and T-2, whose criteria are tried when t2Tried. The
// adapter's person_queue is limit. It returns the runner, its output and
// the fake's log of prompts.
func queueRun(t *testing.T, limit int, t2Tried bool) (*Runner, *strings.Builder, string) {
	return queueRunIn(t, limit, t2Tried, false)
}

// queueRunIn is queueRun; with inFlight, the base holds T-4 too, a feature
// with an AC-2 [tried] criterion that a pushed branch claims.
func queueRunIn(t *testing.T, limit int, t2Tried, inFlight bool) (*Runner, *strings.Builder, string) {
	t.Helper()
	root := t.TempDir()
	_, dir := gitfixture.Copy(t, root, "main", "o.git", "repo")
	write := func(p, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(t, dir, "git", "config", "user.name", "t")
	sh(t, dir, "git", "config", "user.email", "t@example.com")
	write("docs/decisions/D-001.md", "# D-001 — a call only a person makes\n\n**Date**: 2026-12-06\n\n**status**: proposed\n\n**Context**: x.\n\n**Decision**: y.\n")
	write("docs/work-items/T-1.md", queueItem("T-1", "pending", true))
	write("docs/work-items/T-2.md", queueItem("T-2", "pending", t2Tried))
	write("docs/work-items/T-3.md", queueItem("T-3", "done", true))
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "items")
	blob, err := gitOut(dir, "hash-object", "docs/decisions/D-001.md")
	if err != nil {
		t.Fatal(err)
	}
	write("docs/decisions/judgments/D-001.md", "---\njudge: owner\nverdict: person\nsha: "+strings.TrimSpace(string(blob))+"\n---\n\n- only a person can pay\n")
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "D-001 person")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	if inFlight {
		write("docs/work-items/T-4.md", queueItem("T-4", "pending", true))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "T-4")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		sh(t, dir, "git", "switch", "-q", "-c", "feat/T-4-t-4-title")
		write("docs/work-items/T-4.md", queueItem("T-4", "in-progress", true))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "docs(T-4): claim")
		sh(t, dir, "git", "push", "-q", "origin", "feat/T-4-t-4-title")
		sh(t, dir, "git", "switch", "-q", "main")
	}

	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Decisions: "docs/decisions", PersonQueue: limit}
	a.Defaults()
	a.Judges = []string{"questions", "tests", "owner"} // no spec judge: a ready feature's next is sf-plan
	a.Session.Retries = 0
	engine := func() (*state.Engine, error) { return state.New(dir, a, nil) }

	// The fixture is what the count reads: fail loudly on a mistake in it.
	e, err := engine()
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]state.Name{"D-001": state.NeedsPerson, "T-1": state.Ready, "T-2": state.Ready} {
		if s, err := e.Of(id); err != nil || s.State != want {
			t.Fatalf("%s reads %v (%v), want %s", id, s.State, err, want)
		}
	}
	all, err := e.All(false)
	if err != nil {
		t.Fatal(err)
	}
	tries := 0
	for _, s := range all {
		if s.ID == "T-3" && s.State == state.Try {
			tries++
		}
	}
	if tries != 1 {
		t.Fatalf("T-3 has %d try rows, want 1: %+v", tries, all)
	}

	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(queueFake), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, "prompts")
	out := &strings.Builder{}
	return &Runner{Env: []string{"FAKE_LOG=" + log}, Root: dir, Claude: fake, Out: out, Engine: engine}, out, log
}

// prompts are the first lines of the prompts the fake was given, in order;
// none when it never ran.
func prompts(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestRunPacesOnThePersonsQueue(t *testing.T) {
	t.Parallel()
	const waits = "T-1 waits: 2 rows wait on a person, limit 2"
	t.Run("T-090 AC-2: with person_queue 2 and two rows waiting on a person, the run's first session is T-2's, T-1 gets none, and the waits line prints once", func(t *testing.T) {
		t.Parallel()
		r, out, log := queueRun(t, 2, false)
		if _, err := r.Run(context.Background(), 10, 0); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		p := prompts(t, log)
		if len(p) == 0 || !strings.Contains(p[0], "T-2") {
			t.Fatalf("the first session's prompt is %q, want T-2's\n%s", p, out)
		}
		for _, l := range p {
			if strings.Contains(l, "T-1") {
				t.Errorf("T-1 got a session: %q", l)
			}
		}
		o := out.String()
		if n := strings.Count(o, "T-1 waits:"); n != 1 || !strings.Contains(o, waits) {
			t.Errorf("%d waits lines for T-1, want one %q:\n%s", n, waits, o)
		}
		// More than one pass ran: T-2's session, then a pass with nothing left.
		if !strings.Contains(o, "no item needs a session") {
			t.Errorf("the run did not end with no item needs a session:\n%s", o)
		}
	})

	for _, c := range []struct {
		name  string
		limit int
	}{{"3", 3}, {"unset", 0}} {
		t.Run("T-090 AC-3: with person_queue "+c.name+", the run starts T-1's session first and prints no waits line", func(t *testing.T) {
			t.Parallel()
			r, out, log := queueRun(t, c.limit, false)
			if _, err := r.Run(context.Background(), 10, 0); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if p := prompts(t, log); len(p) == 0 || !strings.Contains(p[0], "T-1") {
				t.Fatalf("the first session's prompt is %q, want T-1's\n%s", p, out)
			}
			if strings.Contains(out.String(), "waits:") {
				t.Errorf("a waits line below the limit:\n%s", out)
			}
		})
	}

	t.Run("T-090 AC-2: a tried item in flight counts toward the queue, so with person_queue 3, two rows waiting and T-4 in flight, T-1 waits and T-2 runs", func(t *testing.T) {
		t.Parallel()
		r, out, log := queueRunIn(t, 3, false, true)
		if _, err := r.Run(context.Background(), 10, 0); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		p := prompts(t, log)
		if len(p) != 2 || !strings.Contains(p[0], "T-4") || !strings.Contains(p[1], "T-2") {
			t.Fatalf("prompts %q, want T-4's (in flight), then T-2's\n%s", p, out)
		}
		if w := "T-1 waits: 2 rows wait on a person and 1 tried criterion is in flight, limit 3"; strings.Count(out.String(), "T-1 waits:") != 1 || !strings.Contains(out.String(), w) {
			t.Errorf("want one %q:\n%s", w, out)
		}
	})

	t.Run("T-090 AC-3: with the limit reached and every ready item tried, the run prints the waits lines, then no item needs a session, returns no error and starts no session", func(t *testing.T) {
		t.Parallel()
		r, out, log := queueRun(t, 2, true)
		res, err := r.Run(context.Background(), 10, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if p := prompts(t, log); len(res) != 0 || p != nil {
			t.Fatalf("sessions started: %d results, prompts %q", len(res), p)
		}
		o := out.String()
		w1, w2, end := strings.Index(o, waits), strings.Index(o, "T-2 waits: 2 rows wait on a person, limit 2"), strings.Index(o, "no item needs a session")
		if w1 < 0 || w2 < 0 || end < 0 || w1 > end || w2 > end {
			t.Errorf("want both waits lines, then no item needs a session:\n%s", o)
		}
	})
}
