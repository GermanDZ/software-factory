package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	testbin.Cleanup() // evidence_test.go's binary, when this process built it
	os.Exit(code)
}

// gitIn runs git in dir and fails the test on an error.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// mutRepo is a repository whose first commit holds base and whose working
// tree then holds head, both as files by path; it returns the directory
// and the first commit.
func mutRepo(t *testing.T, base, head map[string]string) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	gitfixture.Init(t, dir, "-b", "main")
	gitIn(t, dir, "config", "user.name", "t")
	gitIn(t, dir, "config", "user.email", "t@example.com")
	write := func(files map[string]string) {
		for p, body := range files {
			if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(base)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-qm", "base")
	sha = gitIn(t, dir, "rev-parse", "HEAD")
	write(head)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "head")
	return dir, sha
}

// mutate runs the mutator and returns each patch's text, by name.
func mutate(t *testing.T, dir, base string, limit int) []string {
	t.Helper()
	out := t.TempDir()
	n, err := run(dir, base, limit, out)
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(out)
	if len(entries) != n {
		t.Fatalf("run said %d, wrote %d", n, len(entries))
	}
	var patches []string
	for _, e := range entries {
		b, _ := os.ReadFile(filepath.Join(out, e.Name()))
		patches = append(patches, string(b))
		cmd := exec.Command("git", "apply", "--check", filepath.Join(out, e.Name()))
		cmd.Dir = dir
		if o, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s does not apply: %v\n%s\n%s", e.Name(), err, o, b)
		}
	}
	return patches
}

// changed is the +line of each patch, sorted.
func changed(patches []string) []string {
	var out []string
	for _, p := range patches {
		for _, l := range strings.Split(p, "\n") {
			if strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++") {
				out = append(out, strings.TrimSpace(l[1:]))
			}
		}
	}
	sort.Strings(out)
	return out
}

const mutBase = "package a\n\nfunc F(x, y int) bool {\n\treturn false\n}\n"

func TestMutator(t *testing.T) {
	t.Parallel()
	t.Run("each operator on an added line is flipped once, and nothing in a string, a comment, a pointer's *, an unchanged line or a test file", func(t *testing.T) {
		t.Parallel()
		head := "package a\n\n" +
			"func F(x, y int) bool {\n" +
			"\treturn false\n" +
			"}\n\n" +
			"func G(x, y int) int {\n" +
			"\ts := \"a < b + c\" // x < y && z\n" +
			"\t_ = s\n" +
			"\tvar p *int = &x\n" +
			"\t_ = *p\n" +
			"\tif x < y && y <= 3 || x > y {\n" +
			"\t\treturn x + y*2 - 1\n" +
			"\t}\n" +
			"\tif x >= 0 == true {\n" +
			"\t\treturn 0\n" +
			"\t}\n" +
			"\treturn x != y\n" +
			"}\n"
		dir, sha := mutRepo(t, map[string]string{"a/a.go": mutBase},
			map[string]string{"a/a.go": head, "a/a_test.go": "package a\n\nvar _ = 1 + 2 < 3\n"})
		got := changed(mutate(t, dir, sha, 100))
		want := []string{
			"if x < y && y < 3 || x > y {",
			"if x < y && y <= 3 && x > y {",
			"if x < y && y <= 3 || x >= y {",
			"if x < y || y <= 3 || x > y {",
			"if x <= y && y <= 3 || x > y {",
			"if x > 0 == true {",
			"if x >= 0 != true {",
			"if x >= 0 == false {",
			"if x >= 1 == true {",
			"return 1",
			"return x + y*2 + 1",
			"return x + y*2 - 0",
			"return x + y/2 - 1",
			"return x - y*2 - 1",
			"return x == y",
		}
		sort.Strings(want)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("mutants:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})

	t.Run("more sites than -max keeps max of them, spread over the change", func(t *testing.T) {
		t.Parallel()
		head := "package a\n\nfunc F(x, y int) bool {\n\treturn x < y\n}\n\nfunc G(x int) bool {\n\treturn x == 1 && x > 0\n}\n"
		dir, sha := mutRepo(t, map[string]string{"a/a.go": mutBase}, map[string]string{"a/a.go": head})
		got := mutate(t, dir, sha, 2)
		if len(got) != 2 {
			t.Fatalf("wrote %d patches, want 2", len(got))
		}
		if !strings.Contains(got[0], "+\treturn x <= y\n") || !strings.Contains(got[1], "+\treturn x == 1 || x > 0\n") {
			t.Errorf("the two are not the first and a later site:\n%s", strings.Join(got, "\n"))
		}
	})

	t.Run("a file with no final newline gets a patch git apply takes, and no change writes nothing", func(t *testing.T) {
		t.Parallel()
		dir, sha := mutRepo(t, map[string]string{"a/a.go": mutBase},
			map[string]string{"a/a.go": "package a\n\nfunc F(x, y int) bool {\n\treturn false\n}\n\nvar V = 1"})
		if got := mutate(t, dir, sha, 10); len(got) != 1 || !strings.Contains(got[0], "+var V = 0\n\\ No newline at end of file\n") {
			t.Errorf("want one patch of the last line:\n%s", strings.Join(got, "\n"))
		}
		if got := mutate(t, dir, gitIn(t, dir, "rev-parse", "HEAD"), 10); len(got) != 0 {
			t.Errorf("no change wrote %d patches", len(got))
		}
	})

	t.Run("a diff config that changes the prefixes, and a renamed file, still read the lines the branch added", func(t *testing.T) {
		t.Parallel()
		long := "package a\n\nfunc F(x, y int) bool {\n\treturn x < y\n}\n\nfunc G(x, y int) bool {\n\treturn x > y\n}\n"
		dir, sha := mutRepo(t, map[string]string{"a/a.go": long}, nil)
		gitIn(t, dir, "mv", "a/a.go", "a/b.go")
		if err := os.WriteFile(filepath.Join(dir, "a/b.go"), []byte(strings.Replace(long, "x > y", "x == y", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "commit", "-qam", "move")
		gitIn(t, dir, "config", "diff.noprefix", "true")
		gitIn(t, dir, "config", "diff.mnemonicPrefix", "true")
		if got := changed(mutate(t, dir, sha, 10)); strings.Join(got, "|") != "return x != y" {
			t.Errorf("mutants %q, want the renamed file's changed line alone", got)
		}
	})

}
