package runner

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// fakeSpecLoop is a claude that plays BUG-026's spec loop on BUG-1: as the
// spec judge it fails the item at its blob (sent back to unready), and as
// sf-revise-item it rewrites the item, which leaves it claimed with the
// spec judge next again. It reads the step from the prompt's first line.
const fakeSpecLoop = `#!/bin/sh
first=$(head -n 1)
cat > /dev/null
case "$first" in
"# sf-judge-spec "*)
  mkdir -p docs/work-items/BUG-1/judgments
  printf -- '---\njudge: spec\nverdict: fail\nsha: %s\n---\n\n## Findings\n\n- AC-1 is vague\n' "$(git hash-object docs/work-items/BUG-1.md)" > docs/work-items/BUG-1/judgments/spec.md
  git add -A && git commit -qm "docs(BUG-1): spec judged" ;;
"# sf-revise-item "*)
  printf '\nRevised.\n' >> docs/work-items/BUG-1.md
  git add -A && git commit -qm "docs(BUG-1): revised" ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"done"}'
`

func TestRunNamesTheMaxThatEndedIt(t *testing.T) {
	t.Parallel()

	t.Run("BUG-026 AC-1: a run the limit ends names --max, the item left and its next step", func(t *testing.T) {
		t.Parallel()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeSpecLoop), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults() // every judge, spec included
		a.Session.Retries = 0
		out := &strings.Builder{}
		r := &Runner{Root: dir, Claude: fake, Out: out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Run(context.Background(), 2, 0)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if len(res) != 2 || res[0].Step != "judge-spec" || res[1].Step != "revise-item" || !res[0].Advanced || !res[1].Advanced {
			t.Fatalf("results %+v, want judge-spec then revise-item, both advanced\n%s", res, out)
		}
		e, err := r.Engine()
		if err != nil {
			t.Fatal(err)
		}
		if s, err := e.Of("BUG-1"); err != nil || s.State != state.Claimed || s.Next != "sf-judge-spec" {
			t.Fatalf("BUG-1 reads %+v (%v), want claimed, next sf-judge-spec", s, err)
		}
		lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
		last := lines[len(lines)-1]
		for _, want := range []string{"--max 2", "BUG-1 next sf-judge-spec", "run again"} {
			if !strings.Contains(last, want) {
				t.Errorf("last line %q does not name %q; output:\n%s", last, want, out)
			}
		}
		if n := strings.Count(out.String(), "--max"); n != 1 {
			t.Errorf("--max named %d times, want once:\n%s", n, out)
		}
		if strings.Contains(out.String(), "no item needs a session") {
			t.Errorf("an item still needs a session, yet:\n%s", out)
		}
	})

	t.Run("BUG-026 AC-2: a run that ends with nothing left says no item needs a session and names no --max", func(t *testing.T) {
		t.Parallel()
		for _, max := range []int{2, 10} {
			p := newPaced(t, adapter.Budget{})
			res, err := p.r.Run(context.Background(), max, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(res) != 2 {
				t.Fatalf("max %d: %d steps, want 2: %+v", max, len(res), res)
			}
			o := p.out.String()
			if n := strings.Count(o, "no item needs a session"); n != 1 {
				t.Errorf("max %d: said no item needs a session %d times, want once:\n%s", max, n, o)
			}
			if strings.Contains(o, "--max") {
				t.Errorf("max %d: names a --max limit:\n%s", max, o)
			}
		}
	})

	t.Run("BUG-026 AC-1: a run at --max whose last read fails still returns its steps and no error, and says the next item was not read", func(t *testing.T) {
		t.Parallel()
		// The control counts the engine's reads of a run of two steps;
		// the same run then fails its last read, the one after the limit.
		count := func(p *paced) *int {
			n := new(int)
			engine := p.r.Engine
			p.r.Engine = func() (*state.Engine, error) { *n++; return engine() }
			return n
		}
		control := newPaced(t, adapter.Budget{})
		reads := count(control)
		if _, err := control.r.Run(context.Background(), 2, 0); err != nil {
			t.Fatal(err)
		}
		p := newPaced(t, adapter.Budget{})
		engine := p.r.Engine
		n := 0
		p.r.Engine = func() (*state.Engine, error) {
			if n++; n == *reads {
				return nil, errors.New("engine unreadable")
			}
			return engine()
		}
		res, err := p.r.Run(context.Background(), 2, 0)
		if err != nil || len(res) != 2 {
			t.Fatalf("%d steps, error %v; want 2 and none:\n%s", len(res), err, p.out)
		}
		lines := strings.Split(strings.TrimRight(p.out.String(), "\n"), "\n")
		if last := lines[len(lines)-1]; !strings.Contains(last, "--max 2") || !strings.Contains(last, "engine unreadable") {
			t.Errorf("last line %q names neither --max 2 nor the error:\n%s", last, p.out)
		}
	})
}
