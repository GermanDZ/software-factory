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

// scoreRepo is a tiny module: init, an item merge adding a_test.go (TestF),
// a commit adding dup_test.go that redeclares TestF and fails, and a bug
// merge adding b_test.go, which needs G and so cannot compile before it.
func scoreRepo(t *testing.T) (dir, item, dup, bug string) {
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
	write("dup_test.go", "package s\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"the build's own\") }\n")
	git("rm", "-q", "a_test.go")
	git("add", "-A")
	git("commit", "-qm", "a result that redeclares TestF")
	dup = git("rev-parse", "HEAD")
	git("checkout", "-q", item)
	git("checkout", "-qb", "fix/BUG-1-g")
	write("a.go", "package s\n\nfunc F() int { return 1 }\n\nfunc G() int { return 2 }\n")
	write("b_test.go", "package s\n\nimport \"testing\"\n\nfunc TestG(t *testing.T) {\n\tif G() != 2 {\n\t\tt.Fatal(G())\n\t}\n}\n")
	git("add", "-A")
	git("commit", "-qm", "BUG-1")
	git("checkout", "-q", "main")
	git("merge", "-q", "--no-ff", "-m", "Merge fix/BUG-1-g", "fix/BUG-1-g")
	bug = git("rev-parse", "HEAD")
	return dir, item, dup, bug
}

func TestScoreRounds(t *testing.T) {
	t.Parallel()
	dir, item, dup, bug := scoreRepo(t)
	c := replaycase.Case{Item: "T-1", Merge: item, Own: []string{"a_test.go"},
		Bugs: []replaycase.Bug{{Item: "BUG-1", Merge: bug, Tests: []string{"b_test.go"}}}}
	r := &run{src: dir, stderr: io.Discard}

	t.Run("a bug test that cannot compile before its fix leaves the own tests of its package passing", func(t *testing.T) {
		s := r.score(c, dir, item, t.TempDir())
		if s.Err != nil {
			t.Fatal(s.Err)
		}
		if s.Own != (Count{1, 1}) || s.Bug != (Count{0, 1}) {
			t.Fatalf("own %v bug %v, want 1/1 and 0/1", s.Own, s.Bug)
		}
		if len(s.Failing) != 1 || s.Failing[0].Test != "TestG" || s.Failing[0].Cause != "build" || s.Failing[0].Bug != "BUG-1" {
			t.Fatalf("failing %+v, want TestG bug BUG-1 build", s.Failing)
		}
	})
	t.Run("a result test file that redeclares a held-out test is removed before the score", func(t *testing.T) {
		s := r.score(c, dir, dup, t.TempDir())
		if s.Err != nil {
			t.Fatal(s.Err)
		}
		if s.Own != (Count{1, 1}) {
			t.Fatalf("own %v, want 1/1 with dup_test.go removed; failing %+v", s.Own, s.Failing)
		}
	})
	t.Run("the score of the fix itself passes both", func(t *testing.T) {
		s := r.score(c, dir, bug, t.TempDir())
		if s.Err != nil || s.Own != (Count{1, 1}) || s.Bug != (Count{1, 1}) {
			t.Fatalf("own %v bug %v err %v, want 1/1 and 1/1", s.Own, s.Bug, s.Err)
		}
	})
}

func TestReadJSON(t *testing.T) {
	t.Parallel()
	out := `{"Action":"run","Test":"TestA"}
{"Action":"run","Test":"TestA/sub"}
{"Action":"fail","Test":"TestA/sub"}
{"Action":"pass","Test":"TestA"}
{"Action":"fail","Test":"TestB"}
not json
{"Action":"fail"}
`
	res, ran := readJSON([]byte(out))
	if !ran || res["TestA"] != "pass" || res["TestB"] != "fail" || len(res) != 2 {
		t.Fatalf("readJSON = %v, %v", res, ran)
	}
	if _, ran := readJSON([]byte(`{"Action":"fail","Package":"x"}`)); ran {
		t.Fatal("a package with no test event read as ran")
	}
}
