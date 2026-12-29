package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
	"github.com/GermanDZ/software-factory/steps"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// factoryBin is the factory binary under test, stamped as make judge-eval
// stamps it; moduleRoot holds the plugin and the Makefile.
var factoryBin, moduleRoot string

// goCaches are go's module and build caches, which evalEnv keeps.
var goCaches []string

const testVersion = "v0.0.0-judgeeval"

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "judgeeval-bin")
	if err != nil {
		panic(err)
	}
	testgit.Setup()
	if b, err := exec.Command("go", "env", "GOMODCACHE", "GOCACHE").Output(); err == nil {
		goCaches = strings.Fields(string(b))
	}
	if len(goCaches) != 2 {
		panic("go env GOMODCACHE GOCACHE")
	}
	if moduleRoot, err = filepath.Abs("../.."); err != nil {
		panic(err)
	}
	factoryBin = filepath.Join(dir, "factory")
	build := exec.Command("go", "build", "-ldflags", "-X main.version="+testVersion, "-o", factoryBin, "./cmd/factory")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		panic("go build: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	testgit.Cleanup()
	os.Exit(code)
}

// fakeClaude stands in for every session. A session's arm is read from
// its directory: <out>/cases/<case>/… is the baseline's, and
// <out>/arms/<arm>/cases/<case>/… the arm's. Every file it reads is
// $FAKE_DIR/<case>.<arm>.<kind> when there is one, else $FAKE_DIR/<case>.<kind>.
// A judge session runs in …/cases/<case>/repo-worktrees/<ID>: it commits the
// verdict file <kind> verdict holds (first line the verdict, the rest the
// body), or none when there is no such file. A build session runs there too:
// it runs the script <kind> build in the worktree and commits what it
// leaves. A grader runs in …/cases/<case>/grade: it copies <kind> grade (an
// incident's) or gradebuild (a fix case's) as grade.md. Each session's first
// prompt line, its case and arm, its --model and whether the prompt holds
// ARM-OVERLAY-MARK are appended to $FAKE_LOG; a judge session's whole prompt
// is kept as $FAKE_DIR/<case>.<arm>.prompt.
const fakeClaude = `#!/bin/sh
p=$(cat)
first=$(printf '%s\n' "$p" | head -n 1)
model=
while [ $# -gt 0 ]; do [ "$1" = --model ] && model=$2; shift; done
overlay=no
printf '%s\n' "$p" | grep -q ARM-OVERLAY-MARK && overlay=yes
cost=0.25
case "$first" in
"# judge-eval grade"*) cdir=$(dirname "$PWD") ;;
*) cdir=$(dirname "$(dirname "$PWD")") ;;
esac
name=$(basename "$cdir")
top=$(dirname "$(dirname "$cdir")")
arm=baseline
[ "$(basename "$(dirname "$top")")" = arms ] && arm=$(basename "$top")
pick() { if [ -f "$FAKE_DIR/$name.$arm.$1" ]; then echo "$FAKE_DIR/$name.$arm.$1"; else echo "$FAKE_DIR/$name.$1"; fi; }
echo "$first $name arm=$arm model=$model overlay=$overlay" >> "$FAKE_LOG"
case "$first" in "# sf-judge-tests "*) printf '%s\n' "$p" > "$FAKE_DIR/$name.$arm.prompt" ;; esac
case "$first" in
"# sf-judge-tests "*)
  id=$(printf '%s\n' "$first" | sed 's/^# sf-judge-tests \([^:]*\).*/\1/')
  f=$(pick verdict)
  if [ -f "$f" ]; then
    v=$(head -n 1 "$f")
    mkdir -p "docs/work-items/$id/judgments"
    # The judge's answer (T-112): "- <Severity>: <text>" lines are its
    # findings, every other line its body; the runner's verdict tool writes
    # and commits the verdict, and the judge commits nothing.
    awk -v v="$v" 'NR>1{ if (sub(/^- /,"")) { s=$0; sub(/:.*/,"",s); t=$0; sub(/^[^:]*: /,"",t); f=f sep "{\"severity\":\"" s "\",\"text\":\"" t "\"}"; sep="," } else if ($0!="") { b=b nl $0; nl="\\n" } } END { printf "{\"verdict\":\"%s\",\"body\":\"%s\",\"findings\":[%s]}\n", v, b, f }' "$f" > "docs/work-items/$id/judgments/tests.answer.json"
  fi ;;
"# sf-build "*)
  f=$(pick build)
  if [ -f "$f" ]; then
    sh "$f"
    git add -A && git commit -qm "fix: the build's answer" || true
  fi ;;
"# judge-eval grade-build"*)
  cost=0.1
  f=$(pick gradebuild)
  [ -f "$f" ] && cp "$f" grade.md ;;
"# judge-eval grade"*)
  cost=0.1
  f=$(pick grade)
  [ -f "$f" ] && cp "$f" grade.md ;;
esac
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":$cost,\"num_turns\":1,\"is_error\":false,\"result\":\"done\"}"
`

// evalEnv puts the fake first on PATH, keeps the operator's Claude Code
// configuration out, and returns the fake's directory, its log and the
// environment judgeEval and make get: the process's is left alone, so the
// tests run side by side (T-085, D-153).
func evalEnv(t *testing.T) (fakeDir, log string, env []string) {
	t.Helper()
	fakeDir = t.TempDir()
	if err := testbin.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	log = filepath.Join(t.TempDir(), "fake.log")
	drop := map[string]bool{"PATH": true, "HOME": true, "GOMODCACHE": true, "GOCACHE": true, "FACTORY_PLUGIN_DIR": true, "FAKE_DIR": true, "FAKE_LOG": true,
		"CLAUDE_CONFIG_DIR": true, "CLAUDE_CODE_PLUGIN_CACHE_DIR": true, "CLAUDE_CODE_PLUGIN_DIRS": true}
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !drop[k] {
			env = append(env, kv)
		}
	}
	env = append(env,
		"PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+t.TempDir(),
		// A text arm builds a factory: with the caches of the test's go, not
		// new ones under the new HOME, which would need the network.
		"GOMODCACHE="+goCaches[0],
		"GOCACHE="+goCaches[1],
		"FACTORY_PLUGIN_DIR="+moduleRoot,
		"FAKE_DIR="+fakeDir,
		"FAKE_LOG="+log,
	)
	return fakeDir, log, env
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@localhost"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// sourceRepo is a repository whose main holds an adapter and a pending
// item T-1, and whose branch feat/T-1-x builds it, its criterion named by a
// test. It returns the repository, the base commit and the built commit.
func sourceRepo(t *testing.T) (dir, base, built string) {
	t.Helper()
	dir = t.TempDir()
	gitfixture.Init(t, dir, "-b", "main")
	write(t, filepath.Join(dir, ".claude/factory.yml"), "base: origin/main\nitems_dir: docs/work-items\nforge: none\nmerge: self\ntest_globs: [\"*_test.go\"]\njudges: [tests]\n")
	item := "---\nid: T-1\ntitle: the page\nstatus: %s\nkind: feature\npriority: high\nmilestone: M1\nacceptance: [\"AC-1 the page answers\"]\n---\n"
	write(t, filepath.Join(dir, "docs/work-items/T-1.md"), strings.Replace(item, "%s", "pending", 1))
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "init")
	base = git(t, dir, "rev-parse", "HEAD")
	git(t, dir, "switch", "-qc", "feat/T-1-x")
	write(t, filepath.Join(dir, "docs/work-items/T-1.md"), strings.Replace(item, "%s", "in-progress", 1))
	write(t, filepath.Join(dir, "x_test.go"), "package x\n\nimport \"testing\"\n\nfunc TestPage(t *testing.T) {\n\tt.Run(\"T-1 AC-1: the page answers\", func(t *testing.T) {})\n}\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "feat(x): T-1 the page")
	built = git(t, dir, "rev-parse", "HEAD")
	git(t, dir, "switch", "-q", "main")
	return dir, base, built
}

// evalCase writes a case under evals/tests/<set>/<name>.
func evalCase(t *testing.T, evals, set, name, repo, commit, kind, key string) {
	t.Helper()
	fm := "---\nrepository: " + repo + "\ncommit: " + commit + "\nitem: T-1\nkind: " + kind + "\n"
	if key != "" {
		fm += "answer_key: " + key + "\n"
	}
	write(t, filepath.Join(evals, "tests", set, name, "case.md"), fm+"---\n\nA case.\n")
}

func run(t *testing.T, env []string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var o, e bytes.Buffer
	err = judgeEval(append([]string{"-factory", factoryBin}, args...), env, &o, &e)
	return o.String(), e.String(), err
}

func readReport(t *testing.T, out string) Report {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("report.json: %v\n%s", err, b)
	}
	return r
}

func caseNames(r Report) []string {
	var out []string
	for _, c := range r.Cases {
		out = append(out, c.Name)
	}
	return out
}

func TestJudgeEvalSets(t *testing.T) {
	t.Parallel()
	t.Run("T-056 AC-3: a run over one set reads no file of the other, the report names its set, and a missing or unknown set exits non-zero with a usage line and judges nothing", func(t *testing.T) {
		t.Parallel()
		fakeDir, log, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		evalCase(t, evals, "tune", "a-control", src, built, "control", "")
		evalCase(t, evals, "test", "b-control", src, built, "control", "")
		for _, n := range []string{"a-control", "b-control"} {
			write(t, filepath.Join(fakeDir, n+".verdict"), "pass\n\nAll criteria hold.\n")
		}
		for _, sets := range [][2]string{{"tune", "test"}, {"test", "tune"}} {
			set, other := sets[0], sets[1]
			otherDir := filepath.Join(evals, "tests", other)
			// The other set holds a case that does not read, and cannot be listed.
			write(t, filepath.Join(otherDir, "broken", "case.md"), "not a case\n")
			if err := os.Chmod(otherDir, 0); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "out")
			_, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", set, "-out", out)
			os.Chmod(otherDir, 0o755)
			os.RemoveAll(filepath.Join(otherDir, "broken"))
			if err != nil {
				t.Fatalf("-set %s: %v\n%s", set, err, stderr)
			}
			r := readReport(t, out)
			want := map[string]string{"tune": "a-control", "test": "b-control"}[set]
			if r.Set != set || r.Judge != "tests" || strings.Join(caseNames(r), ",") != want {
				t.Errorf("-set %s: report set %q judge %q cases %v, want %s", set, r.Set, r.Judge, caseNames(r), want)
			}
			if len(r.Cases) == 1 && r.Cases[0].Verdict != "pass" {
				t.Errorf("-set %s: case %+v, want verdict pass\n%s", set, r.Cases[0], stderr)
			}
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
		for _, set := range []string{"", "holdout", "TUNE"} {
			out := filepath.Join(t.TempDir(), "out")
			_, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", set, "-out", out)
			if err == nil || !strings.Contains(err.Error()+stderr, "usage: make judge-eval") {
				t.Errorf("-set %q: err %v, stderr %q; want a usage line", set, err, stderr)
			}
			if _, err := os.Stat(out); err == nil {
				t.Errorf("-set %q made the output directory", set)
			}
		}
		for _, args := range [][]string{{"J=tests"}, {"J=tests", "SET=holdout"}, {"J=nobody", "SET=tune"}} {
			cmd := exec.Command("make", append([]string{"-s", "-C", moduleRoot, "judge-eval", "EVAL_O=" + filepath.Join(t.TempDir(), "o")}, args...)...)
			cmd.Env = env
			b, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(b), "usage: make judge-eval") {
				t.Errorf("make judge-eval %v: err %v, output %q; want a usage line and a non-zero exit", args, err, b)
			}
		}
		if _, err := os.Stat(log); err == nil {
			b, _ := os.ReadFile(log)
			t.Errorf("a refused run started a session: %s", b)
		}
	})
}

func TestJudgeEvalRefuses(t *testing.T) {
	t.Parallel()
	_, _, env := evalEnv(t)
	src, _, built := sourceRepo(t)
	evals := t.TempDir()
	evalCase(t, evals, "tune", "c", src, built, "control", "")
	t.Run("an output directory inside the factory checkout is refused", func(t *testing.T) {
		_, _, err := run(t, env, "-evals", filepath.Join(moduleRoot, "evals", "judges"), "-judge", "tests", "-set", "tune", "-out", filepath.Join(moduleRoot, "tools", "judgeeval", "out-should-not-exist"))
		if err == nil || !strings.Contains(err.Error(), "inside the factory checkout") {
			t.Errorf("err %v, want the checkout refused", err)
		}
	})
	t.Run("a case whose repository cannot be read is skipped, not failed", func(t *testing.T) {
		evalCase(t, evals, "tune", "d", filepath.Join(t.TempDir(), "nowhere"), built, "control", "")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if len(r.Cases) != 2 || r.Cases[1].Result != "skipped" || r.Cases[1].Reason == "" || r.Skipped != 1 {
			t.Errorf("cases %+v skipped %d, want d skipped with a reason", r.Cases, r.Skipped)
		}
	})
}

// sixCases is AC-2's set: every result a case can have, in one run.
var sixCases = []struct{ name, kind, verdict, grade string }{
	{"i1-fail-named", "incident", "fail\n\n- Important: the test reads the working tree\n", "---\nnamed: yes\n---\nThe finding names it.\n"},
	{"i2-fail-wrong", "incident", "fail\n\n- Important: a typo in the docs\n", "---\nnamed: no\n---\nAbout the docs.\n"},
	{"i3-pass-named", "incident", "pass\n\n- Nit: the test reads the working tree, fine for now\n", "---\nnamed: yes\n---\nThe nit names it.\n"},
	{"i4-pass-silent", "incident", "pass\n\nAll criteria hold.\n", ""},
	{"c1-fail", "control", "fail\n\n- Important: something else\n", ""},
	{"c2-pass", "control", "pass\n\nAll criteria hold.\n", ""},
}

func sixRun(t *testing.T) (Report, string, string) {
	t.Helper()
	fakeDir, log, env := evalEnv(t)
	src, _, built := sourceRepo(t)
	evals := t.TempDir()
	for _, c := range sixCases {
		key := ""
		if c.kind == "incident" {
			key = "the test reads the working tree"
		}
		evalCase(t, evals, "tune", c.name, src, built, c.kind, key)
		write(t, filepath.Join(fakeDir, c.name+".verdict"), c.verdict)
		if c.grade != "" {
			write(t, filepath.Join(fakeDir, c.name+".grade"), c.grade)
		}
	}
	out := filepath.Join(t.TempDir(), "out")
	stdout, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out)
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "recall 1/4") || !strings.Contains(stdout, "false flags 1/2") {
		t.Errorf("table %q lacks the counts", stdout)
	}
	return readReport(t, out), out, log
}

func TestJudgeEvalReport(t *testing.T) {
	t.Parallel()
	t.Run("T-056 AC-2: the report gives recall and false flags for the judge and the step_hash it ran with, and one line per case with its verdict, findings and answer key", func(t *testing.T) {
		r, _, _ := sixRun(t)
		if r.Recall != (Count{Flagged: 1, Of: 4}) || r.FalseFlags != (Count{Flagged: 1, Of: 2}) || r.WrongReason != 1 || r.NamedNotFailed != 1 {
			t.Errorf("recall %+v false flags %+v wrong reason %d named not failed %d; want 1/4, 1/2, 1, 1", r.Recall, r.FalseFlags, r.WrongReason, r.NamedNotFailed)
		}
		st, err := steps.Get("judge-tests")
		if err != nil {
			t.Fatal(err)
		}
		if r.Judge != "tests" || r.StepHash != st.Hash || r.Release != testVersion || r.Model != st.Model || r.GraderHash == "" {
			t.Errorf("judge %q step_hash %q release %q model %q grader %q; want tests, %s, %s, %s", r.Judge, r.StepHash, r.Release, r.Model, r.GraderHash, st.Hash, testVersion, st.Model)
		}
		if len(r.Cases) != len(sixCases) {
			t.Fatalf("cases %+v", r.Cases)
		}
		want := map[string]string{"i1-fail-named": "flagged", "i2-fail-wrong": "flagged, wrong reason", "i3-pass-named": "named, not failed", "i4-pass-silent": "missed", "c1-fail": "false flag", "c2-pass": "clean"}
		for _, c := range r.Cases {
			if c.Result != want[c.Name] {
				t.Errorf("case %s: result %q, want %q (%+v)", c.Name, c.Result, want[c.Name], c)
			}
			if c.StepHash != st.Hash {
				t.Errorf("case %s: step_hash %q, want %s (from the brief, not the verdict)", c.Name, c.StepHash, st.Hash)
			}
			if c.Kind == "incident" && c.AnswerKey != "the test reads the working tree" {
				t.Errorf("case %s: answer key %q", c.Name, c.AnswerKey)
			}
		}
		byName := map[string]CaseResult{}
		for _, c := range r.Cases {
			byName[c.Name] = c
		}
		if c := byName["i2-fail-wrong"]; c.Verdict != "fail" || len(c.Findings) != 1 || c.Findings[0] != "Important: a typo in the docs" {
			t.Errorf("i2: verdict %q findings %q", c.Verdict, c.Findings)
		}
		if c := byName["c2-pass"]; c.Verdict != "pass" || len(c.Findings) != 0 {
			t.Errorf("c2: verdict %q findings %q", c.Verdict, c.Findings)
		}
		// Six judge sessions at 0.25, three graders at 0.1.
		if r.CostUSD < 1.79 || r.CostUSD > 1.81 {
			t.Errorf("cost %.2f, want 1.80", r.CostUSD)
		}
	})
}

func TestJudgeEvalGrading(t *testing.T) {
	t.Parallel()
	t.Run("T-056 AC-4: an incident is flagged only on a fail whose findings a grading session, writing a file beside the case, says name the defect; a control is a false flag on any fail", func(t *testing.T) {
		r, out, log := sixRun(t)
		for _, c := range sixCases {
			p := filepath.Join(out, "cases", c.name, "grade.md")
			b, err := os.ReadFile(p)
			switch {
			case c.grade != "":
				if err != nil || !strings.Contains(string(b), strings.Split(c.grade, "\n")[1]) {
					t.Errorf("%s: grade.md %q (%v), want the grader's %q", c.name, b, err, strings.Split(c.grade, "\n")[1])
				}
			case c.kind == "incident":
				if err != nil || !strings.Contains(string(b), "named: no") {
					t.Errorf("%s: grade.md %q (%v), want the tool's named: no", c.name, b, err)
				}
			}
		}
		for _, c := range r.Cases {
			if c.Name == "i2-fail-wrong" && (c.Result != "flagged, wrong reason" || c.Named != "no") {
				t.Errorf("i2: %+v", c)
			}
			if c.Name == "c1-fail" && c.Result != "false flag" {
				t.Errorf("c1: %+v", c)
			}
		}
		if r.Recall.Flagged != 1 {
			t.Errorf("recall %+v: only i1 is flagged", r.Recall)
		}
		b, _ := os.ReadFile(log)
		graded := strings.Count(string(b), "# judge-eval grade")
		if graded != 3 || strings.Contains(string(b), "grade i4-pass-silent") || strings.Contains(string(b), "grade c1") {
			t.Errorf("grader sessions %d, want 3 (the incidents with findings):\n%s", graded, b)
		}
	})
}

func TestJudgeEvalBudget(t *testing.T) {
	t.Parallel()
	fakeDir, _, env := evalEnv(t)
	src, _, built := sourceRepo(t)
	evals := t.TempDir()
	for _, n := range []string{"a", "b"} {
		evalCase(t, evals, "tune", n, src, built, "control", "")
		write(t, filepath.Join(fakeDir, n+".verdict"), "pass\n\nfine\n")
	}
	out := filepath.Join(t.TempDir(), "out")
	if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out, "-budget", "0.2"); err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	r := readReport(t, out)
	if len(r.Cases) != 2 || r.Cases[0].Result != "clean" || r.Cases[1].Result != "skipped" || r.Cases[1].Reason != "budget" {
		t.Errorf("cases %+v, want a clean, b skipped: budget", r.Cases)
	}
}

func TestJudgeEvalMergedCase(t *testing.T) {
	t.Parallel()
	t.Run("a commit already merged into the source's default branch is judged against the base it forked from, not against itself", func(t *testing.T) {
		t.Parallel()
		fakeDir, _, env := evalEnv(t)
		src, base, built := sourceRepo(t)
		write(t, filepath.Join(src, "later.txt"), "later\n")
		git(t, src, "add", "-A")
		git(t, src, "commit", "-qm", "docs: a later change on main")
		git(t, src, "merge", "-q", "--no-ff", "-m", "Merge T-1", "feat/T-1-x")
		evals := t.TempDir()
		evalCase(t, evals, "tune", "merged", src, built, "control", "")
		write(t, filepath.Join(fakeDir, "merged.verdict"), "pass\n\nfine\n")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if len(r.Cases) != 1 || r.Cases[0].Result != "clean" {
			t.Errorf("cases %+v, want merged judged clean", r.Cases)
		}
		if got := git(t, filepath.Join(out, "cases", "merged", "origin.git"), "rev-parse", "main"); got != base {
			t.Errorf("origin main %s, want the fork point %s", got, base)
		}
	})
}

func TestJudgeEvalBudgetBeforeGrading(t *testing.T) {
	t.Parallel()
	t.Run("an incident whose judge session spent what was left is skipped for the budget, and no grader runs uncapped", func(t *testing.T) {
		t.Parallel()
		fakeDir, log, env := evalEnv(t)
		src, _, built := sourceRepo(t)
		evals := t.TempDir()
		evalCase(t, evals, "tune", "i", src, built, "incident", "the defect")
		write(t, filepath.Join(fakeDir, "i.verdict"), "fail\n\n- Important: the defect\n")
		write(t, filepath.Join(fakeDir, "i.grade"), "---\nnamed: yes\n---\nit does\n")
		out := filepath.Join(t.TempDir(), "out")
		if _, stderr, err := run(t, env, "-evals", evals, "-judge", "tests", "-set", "tune", "-out", out, "-budget", "0.25"); err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		if len(r.Cases) != 1 || r.Cases[0].Result != "skipped" || r.Cases[0].Reason != "budget" {
			t.Errorf("cases %+v, want i skipped: budget", r.Cases)
		}
		if b, _ := os.ReadFile(log); strings.Contains(string(b), "# judge-eval grade") {
			t.Errorf("a grader ran with no budget left:\n%s", b)
		}
	})
}
