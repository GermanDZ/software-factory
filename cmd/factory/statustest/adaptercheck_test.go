package statustest

import (
	"strings"
	"testing"
)

// checkAdapter is an adapter origin/main holds in BUG-038's fixtures, with
// extra lines in place of its forge, merge and judges.
func checkAdapter(extra string) string {
	return "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n" + extra
}

// statusFails runs factory status on dir and returns its stderr, failing
// the test unless it exits non-zero with nothing on stdout.
func statusFails(t *testing.T, dir string) string {
	t.Helper()
	out, errs, code := factoryRun(t, dir, "status", "--all")
	if code == 0 || out != "" {
		t.Fatalf("factory status: exit %d, want non-zero with no rows\nstdout:\n%s\nstderr:\n%s", code, out, errs)
	}
	return errs
}

func TestAdapterBadValues(t *testing.T) {
	t.Parallel()

	t.Run("BUG-038 AC-1: factory status on a repository whose adapter says judges: [test] exits non-zero and names test and the judges it knows", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, checkAdapter("forge: none\njudges: [questions, test]\n"))
		errs := statusFails(t, dir)
		for _, w := range []string{`"test"`, "judges", "questions, tests, spec, owner"} {
			if !strings.Contains(errs, w) {
				t.Errorf("stderr lacks %q:\n%s", w, errs)
			}
		}
	})

	t.Run("BUG-038 AC-1: every judge the factory knows, an empty list and an unset judges still list the items", func(t *testing.T) {
		t.Parallel()
		for _, j := range []string{"judges: [questions, tests, spec, owner]\n", "judges: []\n", ""} {
			dir := noteRepo(t, checkAdapter("forge: none\n"+j))
			if out := factory(t, dir, "status", "--all"); !strings.Contains(out, "T-1") {
				t.Errorf("%q: status lacks T-1:\n%s", j, out)
			}
		}
	})

	t.Run("BUG-038 AC-2: forge: gitlab and merge: yes are each refused the same way, with the values allowed", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct{ extra, value, allowed string }{
			{"forge: gitlab\njudges: []\n", `"gitlab"`, "github, none"},
			{"forge: none\nmerge: yes\njudges: []\n", `"yes"`, "self, owner"},
			{"forge: none\nmerge: \"yes\"\njudges: []\n", `"yes"`, "self, owner"},
			{"forge: GitHub\njudges: []\n", `"GitHub"`, "github, none"},
		} {
			dir := noteRepo(t, checkAdapter(c.extra))
			errs := statusFails(t, dir)
			if !strings.Contains(errs, c.value) || !strings.Contains(errs, c.allowed) {
				t.Errorf("%q: stderr lacks %s or %q:\n%s", c.extra, c.value, c.allowed, errs)
			}
		}
	})

	t.Run("BUG-038 AC-2: every allowed forge and merge still lists the items", func(t *testing.T) {
		t.Parallel()
		for _, extra := range []string{"forge: none\nmerge: self\n", "forge: none\nmerge: owner\n", "forge: github\nmerge: self\n"} {
			dir := noteRepo(t, checkAdapter(extra+"judges: []\n"))
			if out := factory(t, dir, "status", "--all"); !strings.Contains(out, "T-1") {
				t.Errorf("%q: status lacks T-1:\n%s", extra, out)
			}
		}
	})
}

func TestAdapterUnknownKey(t *testing.T) {
	t.Parallel()

	t.Run("BUG-038 AC-3: an adapter with a key the factory does not know makes factory status print a note naming the key, and still list the items", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, "items_dir: docs/work-items\nbase: origin/main\ntest_glob: [\"*_test.go\"]\nforge: none\njudges: []\nsession:\n  retrys: 2\n")
		out, errs, code := factoryRun(t, dir, "status", "--all")
		if code != 0 || !strings.Contains(out, "T-1") {
			t.Fatalf("exit %d, want 0 listing T-1:\n%s%s", code, out, errs)
		}
		got := adapterLines(errs)
		if len(got) != 2 || !strings.Contains(got[0], "test_glob") || !strings.Contains(got[1], "session.retrys") {
			t.Errorf("adapter notes %q, want one for test_glob and one for session.retrys:\n%s", got, errs)
		}
		if strings.Contains(out, "test_glob") {
			t.Errorf("the note is on stdout:\n%s", out)
		}
	})

	t.Run("BUG-038 AC-3: an adapter of known keys alone prints no adapter note", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, checkAdapter("forge: none\njudges: []\nsession:\n  retries: 2\nbudget:\n  daily_usd: 5\nmodels:\n  build:\n    model: opus\n"))
		_, errs, code := factoryRun(t, dir, "status", "--all")
		if code != 0 {
			t.Fatalf("exit %d:\n%s", code, errs)
		}
		if got := adapterLines(errs); len(got) != 0 {
			t.Errorf("adapter notes %q, want none", got)
		}
	})
}

func TestItemsDirSlash(t *testing.T) {
	t.Parallel()

	t.Run("BUG-038 AC-4: with items_dir: docs/work-items/, a trailing slash, factory state of an item with a plan reads planned, as without the slash", func(t *testing.T) {
		t.Parallel()
		for _, d := range []string{"docs/work-items", "docs/work-items/", "./docs/work-items/"} {
			dir := noteRepo(t, "items_dir: "+d+"\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\njudges: []\n")
			sh(t, dir, "git", "switch", "-qc", "feat/T-1-x")
			write(t, dir, "docs/work-items/T-1.md", item("T-1", "in-progress"))
			write(t, dir, "docs/work-items/T-1/plan.md", "# plan\n\n## Owner questions\n\nNone.\n")
			sh(t, dir, "git", "add", "-A")
			sh(t, dir, "git", "commit", "-qm", "plan T-1")
			sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-1-x")
			out := factory(t, dir, "state", "T-1")
			if !strings.Contains(out, "planned") || !strings.Contains(out, "sf-build") {
				t.Errorf("items_dir %q: state reads\n%s\nwant planned, next sf-build", d, out)
			}
		}
	})
}
