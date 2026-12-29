package mergetest

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// obsRepo is a clone whose main's adapter has the given extra lines; it
// returns the clone and helpers to commit and to merge a branch --no-ff.
func obsRepo(t *testing.T, extra string) (w string, commit func(msg string, files map[string]string), merge func(branch string)) {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "o.git")
	w = filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Clone(t, origin, w)
	toolsGit(t, w, "config", "user.email", "t@example.com")
	toolsGit(t, w, "config", "user.name", "t")
	commit = func(msg string, files map[string]string) {
		for p, b := range files {
			toolsWrite(t, w, p, b, 0o644)
		}
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", msg)
	}
	merge = func(branch string) {
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge pull request from x/"+branch, branch)
	}
	commit("init", map[string]string{adapter.DefaultPath: "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n" + extra})
	return w, commit, merge
}

func obsRun(t *testing.T, w string) (string, map[string]any) {
	t.Helper()
	toolsGit(t, w, "push", "-q", "origin", "main")
	out, errs, code := shipRun(t, w, nil, "--offline", "log", "--outcomes")
	if code != 0 {
		t.Fatalf("log --outcomes exited %d:\n%s%s", code, out, errs)
	}
	js, errs, code := shipRun(t, w, nil, "--offline", "--json", "log", "--outcomes")
	if code != 0 {
		t.Fatalf("--json log --outcomes exited %d:\n%s", code, errs)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(js), &v); err != nil {
		t.Fatalf("%v:\n%s", err, js)
	}
	return out, v
}

func TestOutcomesObserved(t *testing.T) {
	t.Parallel()
	t.Run("T-050 AC-4: log --outcomes counts each observed judge's current verdicts at merge, failed and passed, each with its reworked, and not an item merged while the judge was enforced", func(t *testing.T) {
		w, commit, merge := obsRepo(t, "observe: [tests]\n")
		ids := []string{"T-1", "T-2", "T-3", "T-4", "T-5"}
		files := map[string]string{}
		for _, id := range ids {
			files["docs/work-items/"+id+".md"] = claimItem(id, "x", "pending", "feature")
		}
		commit("docs: file", files)
		ship := func(id, verdict string, stale bool) {
			toolsGit(t, w, "checkout", "-q", "-b", "feat/"+id+"-x")
			commit("feat(x): "+id, map[string]string{strings.ToLower(id) + ".go": "package x\n"})
			sha := claimGit(w, "rev-parse", "HEAD")
			commit("docs("+id+"): tests judged", map[string]string{"docs/work-items/" + id + "/judgments/tests.md": "---\njudge: tests\nverdict: " + verdict + "\nsha: " + sha + "\n---\n\n- Important: a finding\n"})
			if stale {
				commit("feat(x): more "+id, map[string]string{strings.ToLower(id) + ".go": "package x // more\n"})
			}
			commit("docs("+id+"): done", map[string]string{"docs/work-items/" + id + ".md": claimItem(id, "x", "done", "feature")})
			merge("feat/" + id + "-x")
		}
		ship("T-1", "fail", false)
		commit("fix(x): T-1 again (T-1)", map[string]string{"t-1.go": "package x // fixed\n"})
		ship("T-2", "fail", false)
		ship("T-3", "pass", false)
		commit("fix(x): T-3 again (T-3)", map[string]string{"t-3.go": "package x // fixed\n"})
		ship("T-4", "pass", true)
		// The judge enforced from here: T-5's fail is not counted.
		commit("chore: enforce the tests judge", map[string]string{adapter.DefaultPath: "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\n"})
		ship("T-5", "fail", false)

		out, v := obsRun(t, w)
		if want := "observed tests: failed 2 (1 reworked), passed 1 (1 reworked)"; !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
		if strings.Contains(out, "observed spec") {
			t.Errorf("an unobserved judge is reported:\n%s", out)
		}
		obs, _ := v["observed"].([]any)
		if len(obs) != 1 {
			t.Fatalf("--json observed = %v, want one judge", v["observed"])
		}
		got := obs[0].(map[string]any)
		for k, want := range map[string]float64{"failed": 2, "failed_reworked": 1, "passed": 1, "passed_reworked": 1} {
			if got[k] != want {
				t.Errorf("--json observed %s = %v, want %v", k, got[k], want)
			}
		}
		if got["judge"] != "tests" {
			t.Errorf("--json observed judge = %v", got["judge"])
		}
	})

	t.Run("T-050 AC-4: a squash-merged branch's observed fail counts once the base holds other work, and a fast-forward's stale verdict does not", func(t *testing.T) {
		w, commit, merge := obsRepo(t, "observe: [tests]\n")
		commit("docs: file", map[string]string{"docs/work-items/T-8.md": claimItem("T-8", "x", "pending", "feature"), "docs/work-items/T-9.md": claimItem("T-9", "x", "pending", "feature"), "docs/work-items/T-10.md": claimItem("T-10", "x", "pending", "feature")})
		toolsGit(t, w, "checkout", "-q", "-b", "feat/T-8-x")
		commit("feat(x): T-8", map[string]string{"t8.go": "package x\n"})
		merge("feat/T-8-x")
		// T-9 branches from before T-8's merge and is squashed onto it.
		toolsGit(t, w, "checkout", "-q", "-b", "feat/T-9-x", "HEAD^1")
		commit("feat(x): T-9", map[string]string{"t9.go": "package x\n"})
		sha := claimGit(w, "rev-parse", "HEAD")
		commit("docs(T-9): tests judged", map[string]string{"docs/work-items/T-9/judgments/tests.md": "---\njudge: tests\nverdict: fail\nsha: " + sha + "\n---\n\n- Important: a finding\n"})
		commit("docs(T-9): done", map[string]string{"docs/work-items/T-9.md": claimItem("T-9", "x", "done", "feature")})
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "merge", "-q", "--squash", "feat/T-9-x")
		toolsGit(t, w, "commit", "-qm", "feat(x): T-9 (#9)")
		// T-10 fast-forwards, with code after its pass: stale, not counted.
		toolsGit(t, w, "checkout", "-q", "-b", "feat/T-10-x")
		commit("feat(x): T-10", map[string]string{"t10.go": "package x\n"})
		sha = claimGit(w, "rev-parse", "HEAD")
		commit("docs(T-10): tests judged", map[string]string{"docs/work-items/T-10/judgments/tests.md": "---\njudge: tests\nverdict: pass\nsha: " + sha + "\n---\n"})
		commit("feat(x): T-10 more", map[string]string{"t10.go": "package x // more\n"})
		commit("docs(T-10): done", map[string]string{"docs/work-items/T-10.md": claimItem("T-10", "x", "done", "feature")})
		toolsGit(t, w, "checkout", "-q", "main")
		toolsGit(t, w, "merge", "-q", "--ff-only", "feat/T-10-x")
		out, _ := obsRun(t, w)
		if want := "observed tests: failed 1 (0 reworked), passed 0 (0 reworked)"; !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	})

	t.Run("T-050 AC-4: an observed spec fail taken after the claim and before done counts once; with no observe no line and an empty list", func(t *testing.T) {
		w, commit, merge := obsRepo(t, "observe: [spec]\n")
		commit("docs: file", map[string]string{"docs/work-items/T-6.md": claimItem("T-6", "x", "pending", "feature")})
		toolsGit(t, w, "checkout", "-q", "-b", "feat/T-6-x")
		commit("docs(T-6): claim", map[string]string{"docs/work-items/T-6.md": claimItem("T-6", "x", "in-progress", "feature")})
		blob := claimGit(w, "hash-object", "docs/work-items/T-6.md")
		commit("docs(T-6): spec judged", map[string]string{"docs/work-items/T-6/judgments/spec.md": "---\njudge: spec\nverdict: fail\nsha: " + blob + "\n---\n\n- AC-1 is vague\n"})
		commit("feat(x): T-6", map[string]string{"t6.go": "package x\n"})
		commit("docs(T-6): done", map[string]string{"docs/work-items/T-6.md": claimItem("T-6", "x", "done", "feature")})
		merge("feat/T-6-x")
		out, _ := obsRun(t, w)
		if want := "observed spec: failed 1 (0 reworked), passed 0 (0 reworked)"; !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}

		w2, commit2, merge2 := obsRepo(t, "")
		commit2("docs: file", map[string]string{"docs/work-items/T-6.md": claimItem("T-6", "x", "pending", "feature")})
		toolsGit(t, w2, "checkout", "-q", "-b", "feat/T-6-x")
		commit2("docs(T-6): done", map[string]string{"docs/work-items/T-6.md": claimItem("T-6", "x", "done", "feature")})
		merge2("feat/T-6-x")
		out, v := obsRun(t, w2)
		if strings.Contains(out, "observed ") {
			t.Errorf("no observe, yet an observed line:\n%s", out)
		}
		if obs, ok := v["observed"].([]any); !ok || len(obs) != 0 {
			t.Errorf("--json observed = %v, want []", v["observed"])
		}
	})
}
