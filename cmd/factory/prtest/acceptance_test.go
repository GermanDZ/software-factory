package prtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// T-127's fixtures: a feature T-1 and a bug T-2 on a base whose adapter
// sets acceptance_author; T-1 claimed, with a plan that keeps no owner
// question.
const (
	accExtra = "acceptance_author: true\n" + checksDecis
	accPlan  = "# T-1 plan\n\nPLAN-MARKER\n\n## Owner questions\n\nNone.\n"
	// accRecord is the acceptance session's record of the tests it wrote.
	accRecord = "---\ntests: [a/one_test.go]\n---\n\nWritten from the item and the plan.\n"
	accTest   = "# T-1 AC-1: x\nexit 1\n"
)

// accRepo is a clone w and T-1's worktree wt, the branch holding the plan.
func accRepo(t *testing.T) (w, wt string) {
	t.Helper()
	w, _ = claimRepoAcc(t)
	if out, errs, code := shipRun(t, w, nil, "--offline", "claim", "T-1"); code != 0 {
		t.Fatalf("factory claim T-1 exited %d:\n%s%s", code, out, errs)
	}
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	accCommit(t, wt, "docs(T-1): plan", map[string]string{"docs/work-items/T-1/plan.md": accPlan})
	return w, wt
}

func claimRepoAcc(t *testing.T) (w, v string) {
	t.Helper()
	return factorytest.ClaimRepo(t, "commands:\n  gate: \"true\"\n  test: sh {paths}\n"+accExtra, map[string]string{
		"T-1": claimItem("T-1", "Ship it", "pending", "feature"),
		"T-2": claimItem("T-2", "Fix it", "pending", "bug"),
	})
}

// accCommit writes files in wt and commits them.
func accCommit(t *testing.T, wt, msg string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		toolsWrite(t, wt, p, c, 0o644)
	}
	toolsGit(t, wt, "add", "-A")
	toolsGit(t, wt, "commit", "-qm", msg)
}

// accWritten commits the acceptance session's work: the test and the record.
func accWritten(t *testing.T, wt string) {
	t.Helper()
	accCommit(t, wt, "test(T-1): acceptance tests", map[string]string{
		"a/one_test.go":                     accTest,
		"docs/work-items/T-1/acceptance.md": accRecord,
	})
}

// accOff is the base's adapter less acceptance_author, for --config.
func accOff(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yml")
	yml := "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\ncommands:\n  gate: \"true\"\n  test: sh {paths}\n" + checksDecis
	if err := os.WriteFile(p, []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// accState is factory state <id>'s row as --json prints it.
func accState(t *testing.T, w, id string, args ...string) factorytest.St {
	t.Helper()
	out, errs, code := shipRun(t, w, nil, append(append([]string{"--offline", "--json"}, args...), "state", id)...)
	if code != 0 {
		t.Fatalf("factory state %s %v exited %d:\n%s%s", id, args, code, out, errs)
	}
	return states(t, out)[id]
}

func TestAcceptanceRoute(t *testing.T) {
	t.Parallel()
	t.Run("T-127 AC-1: with acceptance_author a planned feature's next step is sf-acceptance, then sf-build after the acceptance commit; unset, or for a bug, the graph is as today", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-acceptance" {
			t.Errorf("planned feature with acceptance_author: %s, next %s; want planned, next sf-acceptance (notes %v)", s.State, s.Next, s.Notes)
		}
		out, _, _ := shipRun(t, w, nil, "--offline", "--json", "status")
		if s := states(t, out)["T-1"]; s.Next != "sf-acceptance" {
			t.Errorf("factory status lists T-1 next %q, want sf-acceptance", s.Next)
		}
		off := accOff(t)
		if s := accState(t, w, "T-1", "--config", off); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("planned feature with acceptance_author unset: %s, next %s; want planned, next sf-build", s.State, s.Next)
		}
		// A bug routes as it does with the field unset.
		on, unset := accState(t, w, "T-2"), accState(t, w, "T-2", "--config", off)
		if on.State != unset.State || on.Next != unset.Next || on.Next == "sf-acceptance" {
			t.Errorf("the bug reads %s/%s with the field, %s/%s without", on.State, on.Next, unset.State, unset.Next)
		}
		accWritten(t, wt)
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("after the acceptance commit: %s, next %s; want planned, next sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
	})
	t.Run("T-127 AC-4: an item with its acceptance tests written and no build commit does not read built; the build's first commit does", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		accWritten(t, wt)
		s := accState(t, w, "T-1")
		if s.State == "built" || s.Next == "sf-judge-tests" || s.Next != "sf-build" {
			t.Errorf("acceptance tests alone: %s, next %s; want not built, next sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
		// The same commit with acceptance_author unset is no different:
		// the record's paths are not work whoever reads them.
		if s := accState(t, w, "T-1", "--config", accOff(t)); s.State != "planned" {
			t.Errorf("acceptance tests alone, field unset: %s, want planned", s.State)
		}
		// A later edit of the record cannot drop a path: it is read at the
		// commit that added it, so the test file is still not work.
		accCommit(t, wt, "docs(T-1): drop", map[string]string{"docs/work-items/T-1/acceptance.md": "---\ntests: []\n---\n"})
		if s := accState(t, w, "T-1"); s.State != "planned" {
			t.Errorf("after the record is edited: %s, want planned (notes %v)", s.State, s.Notes)
		}
		accCommit(t, wt, "feat(T-1): build", map[string]string{"src.txt": "code\n"})
		if s := accState(t, w, "T-1"); s.State != "built" || s.Next != "sf-judge-tests" {
			t.Errorf("after a build commit: %s, next %s; want built, next sf-judge-tests", s.State, s.Next)
		}
	})
}

// accBrief is factory brief T-1's text, with --step when step is set.
func accBrief(t *testing.T, w, step string) string {
	t.Helper()
	args := []string{"--offline", "brief", "T-1"}
	if step != "" {
		args = append(args, "--step", step)
	}
	out, errs, code := shipRun(t, w, nil, args...)
	if code != 0 {
		t.Fatalf("factory brief %v exited %d:\n%s%s", args, code, out, errs)
	}
	return out
}

// accNotTheBuilds is the build brief's sentence on the acceptance tests.
const accNotTheBuilds = "not the build's to change"

func TestAcceptanceBriefs(t *testing.T) {
	t.Parallel()
	t.Run("T-127 AC-2: the acceptance brief holds the item and the plan and no file the build wrote; the build's brief names the acceptance tests as not the build's to change", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		acc := accBrief(t, w, "")
		if !strings.Contains(acc, "# sf-acceptance T-1") {
			t.Fatalf("T-1's brief is not the acceptance step's:\n%s", acc)
		}
		for _, want := range []string{"## The item", "AC-1 x", "## The plan", "PLAN-MARKER"} {
			if !strings.Contains(acc, want) {
				t.Errorf("the acceptance brief lacks %q", want)
			}
		}
		if b := accBrief(t, w, "build"); strings.Contains(b, "## Acceptance tests") || strings.Contains(fold(b), accNotTheBuilds) {
			t.Errorf("with no acceptance record the build brief speaks of acceptance tests:\n%s", b)
		}

		accWritten(t, wt)
		build := accBrief(t, w, "")
		if !strings.Contains(build, "# sf-build T-1") {
			t.Fatalf("after the acceptance commit T-1's brief is not the build's:\n%s", build)
		}
		if n := strings.Count(build, "\n## Acceptance tests\n"); n != 1 {
			t.Fatalf("the build brief has %d Acceptance tests headings, want 1:\n%s", n, build)
		}
		_, sec, _ := strings.Cut(build, "\n## Acceptance tests\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		for _, want := range []string{"- `a/one_test.go`", accNotTheBuilds} {
			if !strings.Contains(fold(sec), want) {
				t.Errorf("the Acceptance tests section lacks %q:\n%s", want, sec)
			}
		}
		_, step, _ := strings.Cut(build, "\n## The step\n")
		if !strings.Contains(fold(step), "until the acceptance tests pass") {
			t.Errorf("the build step does not say to build until the acceptance tests pass:\n%s", step)
		}

		// The build writes code; the acceptance brief still holds none of it.
		accCommit(t, wt, "feat(T-1): build", map[string]string{"src/build.txt": "BUILD-TOKEN-7\n"})
		if acc := accBrief(t, w, "acceptance"); strings.Contains(acc, "BUILD-TOKEN-7") || strings.Contains(acc, "src/build.txt") {
			t.Errorf("the acceptance brief holds the build's file:\n%s", acc)
		}
	})
}

// accBuilt is T-1 with its acceptance tests written and a build commit
// that changes the given files.
func accBuilt(t *testing.T, build map[string]string) (w, wt string) {
	t.Helper()
	w, wt = accRepo(t)
	accWritten(t, wt)
	accCommit(t, wt, "feat(T-1): build", build)
	return w, wt
}

// accSection is the text under heading in out, up to the next heading.
func accSection(out, heading string) (string, bool) {
	_, sec, ok := strings.Cut(out, heading+"\n")
	sec, _, _ = strings.Cut(sec, "\n## ")
	return sec, ok
}

const accChanged = "## Acceptance tests changed"

func TestAcceptanceChanged(t *testing.T) {
	t.Parallel()
	t.Run("T-127 AC-3: a build that changes an acceptance test is reported in factory evidence, the pull request and the tests judge's brief; one that leaves them alone is not", func(t *testing.T) {
		t.Parallel()
		w, _ := accBuilt(t, map[string]string{"src.txt": "code\n", "a/one_test.go": "# T-1 AC-1: x\nexit 0\n"})
		ev, errs, _ := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if sec, ok := accSection(ev, accChanged); !ok || !strings.Contains(sec, "- `a/one_test.go`: +1 −1\n") {
			t.Errorf("evidence does not report the changed acceptance test:\n%s%s", ev, errs)
		}
		body, _ := checksPR(t, w)
		if sec, ok := accSection(body, accChanged); !ok || !strings.Contains(sec, "- `a/one_test.go`: +1 −1: no decision\n") {
			t.Errorf("the pull request does not report the changed acceptance test:\n%s", body)
		}
		text, _ := checksBrief(t, w)
		if sec, ok := accSection(text, accChanged); !ok || !strings.Contains(sec, "- `a/one_test.go`: +1 −1\n") {
			t.Errorf("the tests judge's brief does not report the changed acceptance test:\n%s", text)
		}
		// The tests judge does not read the build's part naming the tests.
		if strings.Contains(text, "\n## Acceptance tests\n") || strings.Contains(fold(text), accNotTheBuilds) {
			t.Errorf("the tests judge's brief carries the build's Acceptance tests part:\n%s", text)
		}
		_, step, _ := strings.Cut(text, "\n## The step\n")
		if !strings.Contains(fold(step), "a change to an acceptance test that no decision on the branch names is an `Important` finding") {
			t.Errorf("the judge step lacks the acceptance rule:\n%s", step)
		}

		// A build that leaves them alone is reported nowhere.
		w2, _ := accBuilt(t, map[string]string{"src.txt": "code\n"})
		ev2, _, _ := shipRun(t, w2, nil, "--offline", "evidence", "T-1")
		body2, _ := checksPR(t, w2)
		text2, _ := checksBrief(t, w2)
		for name, s := range map[string]string{"evidence": ev2, "pr": body2, "brief": text2} {
			if strings.Contains(s, accChanged) || strings.Contains(fold(s), "a change to an acceptance test") {
				t.Errorf("%s reports acceptance tests the build left alone:\n%s", name, s)
			}
		}
	})
}

func TestAcceptanceRecordEdges(t *testing.T) {
	t.Parallel()
	t.Run("T-127 AC-4: a record naming a directory keeps only the files it held out of work, so the build's new file there reads built", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		accCommit(t, wt, "test(T-1): acceptance tests", map[string]string{
			"a/one_test.go":                     accTest,
			"docs/work-items/T-1/acceptance.md": "---\ntests: [a]\n---\n",
		})
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Fatalf("directory record alone: %s, next %s; want planned, sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
		accCommit(t, wt, "feat(T-1): build", map[string]string{"a/impl.txt": "code\n"})
		if s := accState(t, w, "T-1"); s.State != "built" {
			t.Errorf("a build file under the record's directory: %s, want built", s.State)
		}
	})
	t.Run("T-127 AC-4: a first record that does not parse is mended by a later commit", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		accCommit(t, wt, "test(T-1): acceptance tests", map[string]string{
			"a/one_test.go":                     accTest,
			"docs/work-items/T-1/acceptance.md": "---\ntests: [a/one_test.go\n---\n",
		})
		if s := accState(t, w, "T-1"); s.State != "built" {
			t.Errorf("a broken record keeps nothing out of work: %s, want built (notes %v)", s.State, s.Notes)
		}
		accCommit(t, wt, "test(T-1): fix the record", map[string]string{"docs/work-items/T-1/acceptance.md": accRecord})
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("after the record is mended: %s, next %s; want planned, sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
	})
	t.Run("T-127 AC-1: a branch holding only a record that never parses counts as none and reads next sf-acceptance", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		accCommit(t, wt, "test(T-1): acceptance record", map[string]string{
			"docs/work-items/T-1/acceptance.md": "---\ntests: [a/one_test.go\n---\n",
		})
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-acceptance" {
			t.Errorf("an unparseable record alone: %s, next %s; want planned, sf-acceptance (notes %v)", s.State, s.Next, s.Notes)
		}
	})
	t.Run("T-127 AC-4: an acceptance-only branch that merges a moved base still reads planned, next sf-build", func(t *testing.T) {
		t.Parallel()
		w, wt := accRepo(t)
		accWritten(t, wt)
		// The base moves with code of its own, and the branch merges it.
		accCommit(t, w, "feat: elsewhere", map[string]string{"elsewhere.txt": "base code\n"})
		toolsGit(t, w, "push", "-q", "origin", "main")
		toolsGit(t, wt, "fetch", "-q", "origin")
		toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
		toolsGit(t, w, "fetch", "-q", "origin")
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("acceptance-only branch after merging a moved base: %s, next %s; want planned, sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
		// One more base move and merge: the record is still read at the
		// acceptance commit, not at a merge.
		accCommit(t, w, "feat: elsewhere again", map[string]string{"elsewhere2.txt": "more\n"})
		toolsGit(t, w, "push", "-q", "origin", "main")
		toolsGit(t, wt, "fetch", "-q", "origin")
		toolsGit(t, wt, "merge", "-q", "--no-edit", "origin/main")
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("after a second base merge: %s, next %s; want planned, sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
	})
	t.Run("T-127 AC-1: a record the base already holds, from an earlier stage's merge, routes the next stage to sf-build", func(t *testing.T) {
		t.Parallel()
		w, _ := claimRepoAcc(t)
		accCommit(t, w, "T-1 stage 1", map[string]string{
			"docs/work-items/T-1/plan.md":       accPlan,
			"a/one_test.go":                     accTest,
			"docs/work-items/T-1/acceptance.md": accRecord,
		})
		toolsGit(t, w, "push", "-q", "origin", "main")
		if s := accState(t, w, "T-1"); s.State != "planned" || s.Next != "sf-build" {
			t.Errorf("record on the base: %s, next %s; want planned, sf-build (notes %v)", s.State, s.Next, s.Notes)
		}
	})
}
