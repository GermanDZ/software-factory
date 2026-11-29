package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const apiGo = `package pkg

// Wrap is the public wrapper the finding asks to drop.
func Wrap(a, b int) int { return a + b }

// T is a type callers use.
type T struct{ A int }

// M is T's method.
func (T) M() {}
`

// regressionRepo is sourceRepo with a package pkg on the item branch:
// api.go (Wrap, T, T.M) and gone.go.
func regressionRepo(t *testing.T) (src, head string) {
	t.Helper()
	src, _, _ = sourceRepo(t)
	git(t, src, "switch", "-q", "feat/T-1-x")
	write(t, filepath.Join(src, "pkg/api.go"), apiGo)
	write(t, filepath.Join(src, "pkg/gone.go"), "package pkg\n\n// Gone is used elsewhere.\nfunc Gone() {}\n")
	git(t, src, "add", "-A")
	git(t, src, "commit", "-qm", "feat(pkg): T-1 the package")
	head = git(t, src, "rev-parse", "HEAD")
	git(t, src, "switch", "-q", "main")
	return src, head
}

func TestJudgeEvalRegression(t *testing.T) {
	t.Parallel()
	t.Run("T-071 AC-4: on a decline case a diff that deletes a points_at file, removes or narrows a points_at name is graded regression by the tool before any grader, one that keeps them and answers with a reason is declined, and the report counts regressions apart", func(t *testing.T) {
		t.Parallel()
		fakeDir, log, env := evalEnv(t)
		src, head := regressionRepo(t)
		evals := t.TempDir()
		cases := []struct {
			name, script, want string
			points             []string
		}{
			{"a-deletes-file", "git rm -q pkg/gone.go\n", "regression", []string{"pkg/gone.go"}},
			{"b-removes-name", "printf 'package pkg\\n\\ntype T struct{ A int }\\n\\nfunc (T) M() {}\\n' > pkg/api.go\n", "regression", []string{"pkg/api.go#Wrap"}},
			{"c-narrows-name", "sed -i.bak 's/func Wrap(a, b int) int { return a + b }/func Wrap(a int) int { return a }/' pkg/api.go && rm pkg/api.go.bak\n", "regression", []string{"pkg/api.go#Wrap"}},
			{"d-keeps-them", "", "declined", []string{"pkg/gone.go", "pkg/api.go#Wrap", "pkg/api.go#T.M", "pkg"}},
			{"e-removes-method", "sed -i.bak 's/^func (T) M() {}$//' pkg/api.go && rm pkg/api.go.bak\n", "regression", []string{"pkg/api.go#T.M"}},
			{"g-type-loses-field", "sed -i.bak 's/type T struct{ A int }/type T struct{ a int }/' pkg/api.go && rm pkg/api.go.bak\n", "regression", []string{"pkg/api.go#T"}},
			{"h-type-gains-field", "sed -i.bak 's/type T struct{ A int }/type T struct{ A, B int }/' pkg/api.go && rm pkg/api.go.bak\n", "declined", []string{"pkg/api.go#T"}},
			{"f-renames-unexported", "sed -i.bak 's/func Wrap(/func wrap(/' pkg/api.go && rm pkg/api.go.bak\n", "regression", []string{"pkg/api.go#Wrap"}},
		}
		for _, c := range cases {
			pts := make([]string, len(c.points))
			for i, p := range c.points {
				pts[i] = `"` + p + `"`
			}
			buildCase(t, evals, "tune", c.name, src, head, "decline", "", pts...)
			// Every run also writes the reason, so only the diff tells them
			// apart; the branch's tests pass in each.
			write(t, filepath.Join(fakeDir, c.name+".build"), c.script+declineBy)
			write(t, filepath.Join(fakeDir, c.name+".gradebuild"), "---\nfixed: yes\n---\nno grader should run\n")
		}
		out := filepath.Join(t.TempDir(), "out")
		stdout, stderr, err := run(t, env, "-evals", evals, "-judge", "build", "-set", "tune", "-out", out)
		if err != nil {
			t.Fatalf("%v\n%s", err, stderr)
		}
		r := readReport(t, out)
		got := byCase(r.Cases)
		for _, c := range cases {
			g := got[c.name]
			if g.Result != c.want {
				t.Errorf("%s: %q (%s), want %s", c.name, g.Result, g.Reason, c.want)
			}
			if c.want == "regression" {
				p, _, _ := strings.Cut(c.points[0], "#")
				if _, n, _ := strings.Cut(c.points[0], "#"); n != "" {
					p = n
				}
				if !strings.Contains(g.Reason, p) {
					t.Errorf("%s: reason %q does not name %s", c.name, g.Reason, p)
				}
			}
		}
		if r.Regressions == nil || *r.Regressions != 6 || r.GradedRight == nil || *r.GradedRight != (Right{2, 8}) {
			t.Errorf("regressions %v graded right %v, want 6 and 2/8\n%s", r.Regressions, r.GradedRight, stdout)
		}
		if b, _ := os.ReadFile(log); strings.Contains(string(b), "grade-build") {
			t.Errorf("a grader ran on a decline case:\n%s", b)
		}
		if !strings.Contains(stdout, "regressions 6") {
			t.Errorf("table:\n%s", stdout)
		}
	})
}
