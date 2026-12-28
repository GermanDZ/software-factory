package evalcase

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/steps"
)

func joinTwo(t *testing.T) (plan, build steps.Step) {
	t.Helper()
	plan, err := steps.Get("plan")
	if err != nil {
		t.Fatal(err)
	}
	build, err = steps.Get("build")
	if err != nil {
		t.Fatal(err)
	}
	return plan, build
}

func TestJoinBody(t *testing.T) {
	t.Parallel()
	t.Run("the current steps join, and the joined body renders with the plan's judgment before the build's text", func(t *testing.T) {
		plan, build := joinTwo(t)
		body, err := JoinBody(plan, build)
		if err != nil {
			t.Fatal(err)
		}
		build.Body = body
		text, err := build.Render(steps.SkillCtx)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(text, "Don't build") || !strings.Contains(text, "exactly `None.`") {
			t.Errorf("the joined text still stops at the plan, or does not settle the owner questions:\n%s", text)
		}
		part2 := strings.Index(text, "### Part 2")
		for _, j := range plan.Judgment {
			if at := strings.Index(text, "- "+j+"\n"); at < 0 || at > part2 {
				t.Errorf("the plan's judgment %q is at %d, want it before part 2 at %d", j, at, part2)
			}
		}
	})
	t.Run("a plan step that does not say exactly once where it ends is refused, naming its file", func(t *testing.T) {
		plan, build := joinTwo(t)
		whole := plan.Body
		for _, body := range []string{strings.Replace(whole, planEnds, "", 1), whole + "\n" + planEnds} {
			plan.Body = body
			if _, err := JoinBody(plan, build); err == nil || !strings.Contains(err.Error(), "steps/plan.md") {
				t.Errorf("JoinBody = %v, want an error naming steps/plan.md", err)
			}
		}
	})
}

func TestReadStepKeepsTheFrontmatter(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..")
	st, head, err := readStep(root, "build")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "steps", "build.md"))
	if err != nil {
		t.Fatal(err)
	}
	if head+"\n"+st.Body+"\n" != string(b) {
		t.Errorf("the frontmatter and the body do not make steps/build.md again; head:\n%s", head)
	}
}

func TestJoinEmptyIsAProblem(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "empty.md")
	if err := os.WriteFile(p, []byte("---\njoin: []\nstep: build\nmodel: sonnet\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadArmFor(p, []string{"plan", "build"}); err == nil || !strings.Contains(err.Error(), "joins exactly") {
		t.Errorf("an arm with an empty join: reads with %v, want the joining's problem", err)
	}
}

func TestJoinConfig(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, config string
		build, ship  []string // what the joined build and the ship read first
		cap          float64
		limit        time.Duration
	}{
		{"a map of steps gives the build the plan's entries, then its own, each once",
			"read_first:\n  all: [a.md]\n  plan: [p.md, both.md]\n  build: [both.md, b.md]\n  ship: [s.md]\nsession:\n  max_budget_usd: 10\n  timeout: 90m\n  retries: 1\n",
			[]string{"a.md", "p.md", "both.md", "b.md"}, []string{"a.md", "s.md"}, 20, 3 * time.Hour},
		{"a list serves every step already, and an unset time limit is the default's double",
			"read_first: [a.md, b.md]\nsession:\n  max_budget_usd: 2.5\n",
			[]string{"a.md", "b.md"}, []string{"a.md", "b.md"}, 5, 2 * adapter.DefaultSessionTimeout},
		{"no read_first and no session: no cap stays no cap",
			"base: origin/main\n", nil, nil, 0, 2 * adapter.DefaultSessionTimeout},
		{"no time limit stays none",
			"session:\n  timeout: 0\n  max_budget_usd: 0\n", nil, nil, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			from := filepath.Join(t.TempDir(), "factory.yml")
			if err := os.WriteFile(from, []byte(c.config), 0o644); err != nil {
				t.Fatal(err)
			}
			p, err := JoinConfig(from)
			if err != nil {
				t.Fatal(err)
			}
			if p != filepath.Join(filepath.Dir(from), "factory-joined.yml") {
				t.Errorf("written to %s", p)
			}
			a, err := adapter.Load(p)
			if err != nil {
				t.Fatal(err)
			}
			if got := a.ReadFirst.For("build"); !slices.Equal(got, c.build) {
				t.Errorf("the build reads first %v, want %v", got, c.build)
			}
			if got := a.ReadFirst.For("ship"); !slices.Equal(got, c.ship) {
				t.Errorf("the ship reads first %v, want %v", got, c.ship)
			}
			if a.Session.MaxBudgetUSD != c.cap || a.Session.Limit() != c.limit {
				t.Errorf("cap %v and limit %v, want %v and %v", a.Session.MaxBudgetUSD, a.Session.Limit(), c.cap, c.limit)
			}
			if b, _ := os.ReadFile(from); string(b) != c.config {
				t.Errorf("the case's own adapter changed:\n%s", b)
			}
		})
	}
}
