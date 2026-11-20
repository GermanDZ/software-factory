package state

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// judgedBy are the four lines a verdict written after T-039 carries.
const judgedBy = "step_hash: 0123456789ab\nrelease: v1.2.3\nmodel: opus\neffort: high\n"

// verdictFile is a judge's verdict with extra lines after sha: none for one
// written before T-039, as docs/work-items/T-030/judgments/spec.md is.
func verdictFile(judge, v, sha, extra string) string {
	return "---\njudge: " + judge + "\nverdict: " + v + "\nsha: " + sha + "\n" + extra + "---\n\n## Findings\n\n- a finding\n"
}

// verdictCase is one judge's fixture: build commits its verdict carrying
// extra and returns the engine; id's state and next are what it routes to.
type verdictCase struct {
	name, id string
	state    Name
	next     string
	build    func(r *repo, extra string) *Engine
}

const t7Plan = "docs/work-items/T-7/plan.md"

func (r *repo) openPlan() {
	r.t.Helper()
	r.onBranch(t7Plan, "# plan\n\n## Owner questions\n\n- May the migration delete production data?\n")
}

var verdictCases = []verdictCase{
	{"spec", "T-7", Unready, "sf-revise-item", func(r *repo, extra string) *Engine {
		r.claimT7()
		r.onBranch("docs/work-items/T-7/judgments/spec.md", verdictFile("spec", "fail", r.out("hash-object", specItem), extra))
		return r.parsed("judges: [spec]\n")
	}},
	{"questions", "T-7", NeedsOwner, "owner", func(r *repo, extra string) *Engine {
		r.claimT7()
		r.openPlan()
		r.onBranch("docs/work-items/T-7/judgments/questions.md", verdictFile("questions", "owner", r.out("hash-object", t7Plan), extra))
		return r.parsed("judges: [questions]\n")
	}},
	{"tests", "T-7", Verified, "sf-ship", func(r *repo, extra string) *Engine {
		r.claimT7()
		r.write(t7Plan, "# plan\n\n## Owner questions\n\nNone.\n")
		r.write("x_test.go", "package x\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { t.Run(\"T-7 AC-1: x\", func(t *testing.T) {}) }\n")
		r.commit("build")
		r.git("push", "-q")
		r.onBranch("docs/work-items/T-7/judgments/tests.md", verdictFile("tests", "pass", r.out("rev-parse", "HEAD"), extra))
		return r.parsed("judges: [tests]\n")
	}},
	{"owner on an item", "T-7", NeedsPerson, "person", func(r *repo, extra string) *Engine {
		r.claimT7()
		r.openPlan()
		plan := r.out("hash-object", t7Plan)
		r.onBranch("docs/work-items/T-7/judgments/questions.md", verdictFile("questions", "owner", plan, extra))
		r.onBranch("docs/work-items/T-7/judgments/owner.md", verdictFile("owner", "person", plan, extra))
		return r.parsed("judges: [questions, owner]\n")
	}},
	{"owner on a decision", "D-1", Judged, "merge", func(r *repo, extra string) *Engine {
		blob := r.out("hash-object", decPath)
		r.git("switch", "-q", "-c", "docs/D-1-judge")
		r.write(decPath, decision("D-1", "accepted"))
		r.write(decVerdict, verdictFile("owner", "accept", blob, extra))
		r.commit("judged")
		r.git("push", "-q", "-u", "origin", "docs/D-1-judge")
		return r.parsed(decYml + "judges: [owner]\n")
	}},
}

// shaRun is a short commit sha in a note: two fixtures commit at different
// times, so their shas differ while their notes say the same.
var shaRun = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)

func sameNotes(a, b []string) bool {
	norm := func(ns []string) []string {
		out := make([]string, len(ns))
		for i, n := range ns {
			out[i] = shaRun.ReplaceAllString(n, "<sha>")
		}
		return out
	}
	return reflect.DeepEqual(norm(a), norm(b))
}

func TestVerdictFieldsRouteNothing(t *testing.T) {
	t.Parallel()
	t.Run("T-039 AC-3: a verdict with only judge, verdict and sha routes as before, the same as one with the four fields, and no note names them", func(t *testing.T) {
		for _, c := range verdictCases {
			var got [2]State
			for i, extra := range []string{"", judgedBy} {
				r := decRepo(t)
				got[i] = r.state(c.build(r, extra), c.id)
			}
			old, new := got[0], got[1]
			if old.State != c.state || old.Next != c.next {
				t.Errorf("%s, an old verdict: %s next %q, want %s next %q; notes %q", c.name, old.State, old.Next, c.state, c.next, old.Notes)
			}
			if new.State != old.State || new.Next != old.Next || !sameNotes(new.Notes, old.Notes) {
				t.Errorf("%s: with the four fields %s next %q notes %q; without %s next %q notes %q", c.name, new.State, new.Next, new.Notes, old.State, old.Next, old.Notes)
			}
			for _, n := range append(old.Notes, new.Notes...) {
				for _, f := range []string{"step_hash", "release", "model", "effort"} {
					if strings.Contains(n, f) {
						t.Errorf("%s: a note names %s: %q", c.name, f, n)
					}
				}
			}
		}
	})
}

func TestVerdictFieldsReported(t *testing.T) {
	t.Parallel()
	t.Run("T-039 AC-4: each current verdict the derivation read is reported with the four fields it carries, empty when it carries none", func(t *testing.T) {
		for _, c := range verdictCases {
			for _, extra := range []string{"", judgedBy} {
				r := decRepo(t)
				s := r.state(c.build(r, extra), c.id)
				judge := strings.TrimSuffix(c.name, " on an item")
				judge = strings.TrimSuffix(judge, " on a decision")
				var v *Verdict
				for i := range s.Verdicts {
					if s.Verdicts[i].Judge == judge {
						v = &s.Verdicts[i]
					}
				}
				if v == nil {
					t.Fatalf("%s (extra %q): no %s verdict in %+v", c.name, extra, judge, s.Verdicts)
				}
				got := [4]string{v.StepHash, v.Release, v.Model, v.Effort}
				want := [4]string{"0123456789ab", "v1.2.3", "opus", "high"}
				if extra == "" {
					want = [4]string{}
				}
				if got != want || v.SHA == "" || v.Verdict == "" {
					t.Errorf("%s (extra %q): verdict %+v, want the four %q", c.name, extra, *v, want)
				}
			}
		}
	})
	t.Run("T-039 AC-4: an item past its judges still reports their current verdicts: a planned item its spec and questions verdicts", func(t *testing.T) {
		r := decRepo(t)
		r.claimT7()
		r.onBranch("docs/work-items/T-7/judgments/spec.md", verdictFile("spec", "pass", r.out("hash-object", specItem), judgedBy))
		r.onBranch(t7Plan, "# plan\n\n## Owner questions\n\nNone.\n")
		r.onBranch("docs/work-items/T-7/judgments/questions.md", verdictFile("questions", "Pass", r.out("hash-object", t7Plan), ""))
		s := r.state(r.parsed("judges: [spec, questions]\n"), "T-7")
		if s.State != Planned || len(s.Verdicts) != 2 {
			t.Fatalf("state %s, verdicts %+v; want planned with two", s.State, s.Verdicts)
		}
		sp, q := s.Verdicts[0], s.Verdicts[1]
		if sp.Judge != "spec" || sp.StepHash != "0123456789ab" || sp.Effort != "high" || q.Judge != "questions" || q.Verdict != "pass" || q.StepHash != "" {
			t.Errorf("verdicts %+v", s.Verdicts)
		}
	})
	t.Run("T-039 AC-4: a stale verdict is not reported, a broken one neither", func(t *testing.T) {
		r := decRepo(t)
		r.claimT7()
		r.onBranch("docs/work-items/T-7/judgments/spec.md", verdictFile("spec", "pass", r.out("hash-object", specItem), judgedBy))
		r.onBranch(specItem, item("T-7", "in-progress", "feature", "", "AC-1", "AC-2"))
		if s := r.state(r.parsed("judges: [spec]\n"), "T-7"); len(s.Verdicts) != 0 || s.Next != "sf-judge-spec" {
			t.Fatalf("stale: next %q, verdicts %+v", s.Next, s.Verdicts)
		}
		r.onBranch("docs/work-items/T-7/judgments/spec.md", verdictFile("spec", "maybe", r.out("hash-object", specItem), judgedBy))
		if s := r.state(r.parsed("judges: [spec]\n"), "T-7"); len(s.Verdicts) != 0 {
			t.Fatalf("an unknown verdict: %+v", s.Verdicts)
		}
	})
}
