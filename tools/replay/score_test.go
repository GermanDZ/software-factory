package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// scoreRepo is a tiny module: init, an item merge adding F, and a bug merge
// adding b_test.go, whose TestG needs G and so cannot compile before it; then
// a commit without b_test.go and with a dup_test.go that redeclares TestG and
// fails.
func scoreRepo(t *testing.T) (dir, item, bug, dup string) {
	t.Helper()
	dir = t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), testgit.Env()...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitfixture.Init(t, dir, "-b", "main")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "fixture@example.com")
	write("go.mod", "module example.com/s\n\ngo 1.21\n")
	write("a.go", "package s\n\nfunc F() int { return 1 }\n")
	git("add", "-A")
	git("commit", "-qm", "init")
	git("checkout", "-qb", "feat/T-1-f")
	write("a_test.go", "package s\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(F())\n\t}\n}\n")
	git("add", "-A")
	git("commit", "-qm", "T-1")
	git("checkout", "-q", "main")
	git("merge", "-q", "--no-ff", "-m", "Merge feat/T-1-f", "feat/T-1-f")
	item = git("rev-parse", "HEAD")
	git("checkout", "-qb", "fix/BUG-1-g")
	write("a.go", "package s\n\nfunc F() int { return 1 }\n\nfunc G() int { return 2 }\n")
	write("b_test.go", "package s\n\nimport \"testing\"\n\nfunc TestG(t *testing.T) {\n\tif G() != 2 {\n\t\tt.Fatal(G())\n\t}\n}\n")
	git("add", "-A")
	git("commit", "-qm", "BUG-1")
	git("checkout", "-q", "main")
	git("merge", "-q", "--no-ff", "-m", "Merge fix/BUG-1-g", "fix/BUG-1-g")
	bug = git("rev-parse", "HEAD")
	write("dup_test.go", "package s\n\nimport \"testing\"\n\nfunc TestG(t *testing.T) { t.Fatal(\"the build's own\") }\n")
	git("rm", "-q", "b_test.go")
	git("add", "-A")
	git("commit", "-qm", "a result that redeclares TestG")
	dup = git("rev-parse", "HEAD")
	return dir, item, bug, dup
}

func TestScoreRounds(t *testing.T) {
	t.Parallel()
	dir, item, bug, dup := scoreRepo(t)
	c := replaycase.Case{Item: "T-1", Merge: item, Own: []string{"a_test.go"},
		Check: "package replaychecks\n\nimport (\n\t\"testing\"\n\n\t\"example.com/s\"\n)\n\nfunc TestAC1(t *testing.T) {\n\tif s.F() != 1 {\n\t\tt.Fatal(s.F())\n\t}\n}\n",
		Bugs:  []replaycase.Bug{{Item: "BUG-1", Merge: bug, Tests: []string{"b_test.go"}}}}
	r := &run{src: dir, stderr: io.Discard}

	t.Run("a bug test that cannot compile before its fix leaves the criteria passing", func(t *testing.T) {
		s := r.score(c, dir, item, t.TempDir())
		if s.Err != nil {
			t.Fatal(s.Err)
		}
		if s.Criteria != (Count{1, 1}) || s.Bug != (Count{0, 1}) {
			t.Fatalf("criteria %v bug %v, want 1/1 and 0/1", s.Criteria, s.Bug)
		}
		if len(s.Failing) != 1 || s.Failing[0].Test != "TestG" || s.Failing[0].Cause != "build" || s.Failing[0].Bug != "BUG-1" {
			t.Fatalf("failing %+v, want TestG bug BUG-1 build", s.Failing)
		}
	})
	t.Run("a result test file that redeclares a bug's test is removed before the score", func(t *testing.T) {
		s := r.score(c, dir, dup, t.TempDir())
		if s.Err != nil {
			t.Fatal(s.Err)
		}
		if s.Bug != (Count{1, 1}) {
			t.Fatalf("bug %v, want 1/1 with dup_test.go removed; failing %+v", s.Bug, s.Failing)
		}
	})
	t.Run("the score of the fix itself passes both", func(t *testing.T) {
		s := r.score(c, dir, bug, t.TempDir())
		if s.Err != nil || s.Criteria != (Count{1, 1}) || s.Bug != (Count{1, 1}) {
			t.Fatalf("criteria %v bug %v err %v, want 1/1 and 1/1", s.Criteria, s.Bug, s.Err)
		}
	})
	t.Run("a bug left out is not scored", func(t *testing.T) {
		c := c
		c.Bugs = []replaycase.Bug{{Item: "BUG-1", Merge: bug, Tests: []string{"b_test.go"}, LeftOut: "it calls G"}}
		if s := r.score(c, dir, item, t.TempDir()); s.Err != nil || s.Bug != (Count{}) || len(s.Failing) != 0 {
			t.Fatalf("bug %v failing %+v err %v, want none", s.Bug, s.Failing, s.Err)
		}
	})
	t.Run("a check that ends the test process does not take the others' results with it", func(t *testing.T) {
		c := c
		c.Bugs = nil
		c.Check = "package replaychecks\n\nimport \"testing\"\n\nfunc TestAC1(t *testing.T) { panic(\"no feature\") }\n\nfunc TestAC2(t *testing.T) {}\n\nfunc TestAC3(t *testing.T) { t.Fatal(\"no\") }\n"
		s := r.score(c, dir, item, t.TempDir())
		if s.Err != nil || s.Criteria != (Count{1, 3}) {
			t.Fatalf("criteria %v err %v, want 1/3; failing %+v", s.Criteria, s.Err, s.Failing)
		}
		for i, f := range s.Failing {
			if f.Cause != "fail" || f.Criterion != []string{"AC-1", "AC-3"}[i] {
				t.Errorf("failing %+v, want AC-1 and AC-3 as fail", s.Failing)
			}
		}
	})
	t.Run("a case that cannot be reported stops the run before any case is made", func(t *testing.T) {
		out := t.TempDir()
		bad := replaycase.Case{Item: "T-2", Merge: item, Bugs: []replaycase.Bug{{Item: "BUG-1", Merge: bug, Tests: []string{"gone_test.go"}, LeftOut: "x"}}}
		r := &run{src: dir, out: out, factory: filepath.Join(out, "no-factory"), budget: 1, max: 1, stdout: io.Discard, stderr: io.Discard, cases: []replaycase.Case{c, bad}}
		if err := r.all(); err == nil {
			t.Error("the run went on without T-2's bug tests")
		}
		if _, err := os.Stat(filepath.Join(out, "cases")); err == nil {
			t.Error("a case was made before the fault was found")
		}
	})
	t.Run("a build's own replaychecks package does not stand in the check's way", func(t *testing.T) {
		d := t.TempDir()
		sd, err := r.tree(dir, item, d)
		if err != nil {
			t.Fatal(err)
		}
		pkg := filepath.Join(sd, filepath.FromSlash(checksPkg))
		if err := os.MkdirAll(pkg, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, "own.go"), []byte("package other\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var s Score
		if out, err := r.scoreChecks(&s, c, sd); err != nil || s.Criteria != (Count{1, 1}) {
			t.Fatalf("criteria %v err %v, want 1/1\n%s", s.Criteria, err, out)
		}
	})
}

func TestReadJSON(t *testing.T) {
	t.Parallel()
	out := `{"Action":"run","Test":"TestA"}
{"Action":"run","Test":"TestA/sub"}
{"Action":"fail","Test":"TestA/sub"}
{"Action":"pass","Test":"TestA"}
{"Action":"output","Test":"TestB","Output":"no\n"}
{"Action":"fail","Test":"TestB"}
not json
{"Action":"fail"}
`
	res, printed, ran := readJSON([]byte(out))
	if !ran || res["TestA"] != "pass" || res["TestB"] != "fail" || len(res) != 2 || printed != "no\n" {
		t.Fatalf("readJSON = %v, %q, %v", res, printed, ran)
	}
	if _, _, ran := readJSON([]byte(`{"Action":"fail","Package":"x"}`)); ran {
		t.Fatal("a package with no test event read as ran")
	}
}
