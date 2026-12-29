package runner

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake study design session. It keeps its prompt and the directory it ran
// in, then, on docs/study-design-$FAKE_DATE (from origin's when it exists),
// writes under docs/product as $FAKE_MODE says and pushes, except in local
// mode, where the runner's push is what reaches origin.
const fakeDesign = `#!/bin/sh
cat > ../design-prompt.md
pwd -P > ../design-pwd
d=$FAKE_DATE
[ "$FAKE_MODE" = nothing ] && { echo '{"session_id":"s1","total_cost_usd":0.4,"num_turns":3,"is_error":false,"result":"nothing"}'; exit 0; }
branch=docs/study-design-$d
git fetch -q origin
start=origin/main
git rev-parse -q --verify "refs/remotes/origin/$branch" >/dev/null && start="origin/$branch"
git worktree add -q --no-track -B "$branch" ../design "$start"
cd ../design
mkdir -p docs/product/personas docs/product/journeys
persona() { printf -- '---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n' > docs/product/personas/owner.md; }
journey() { printf -- '---\nid: %s\ntitle: %s\npersonas: [%s]\nseed: empty\nexpectations:\n  - "E-1 [outcome] %s"\n---\n\nThe task.\n' "$1" "$2" "$3" "$4" > "docs/product/journeys/$1.md"; }
case "$FAKE_MODE" in
new|local) persona; journey J-1 "File an idea" owner "an item exists" ;;
fault) journey J-1 "File an idea" nobody "an item exists" ;;
edit) journey J-1 "File an idea" owner "an item exists on its branch" ;;
same) journey J-1 "File an idea" owner "the morning's expectation" ;;
unchanged) journey J-1 "File an idea" owner "an item exists" ;;
second) journey J-2 "Ship it" owner "a pull request exists" ;;
template) echo 'a template' > docs/product/journeys/_template.md ;;
nested) mkdir -p docs/product/journeys/old && journey J-1 "File an idea" owner "x" && mv docs/product/journeys/J-1.md docs/product/journeys/old/J-1.md ;;
esac
git add -A && git commit -qm "docs(study-design): $d"
[ "$FAKE_MODE" = local ] || git push -q -u origin "$branch"
echo '{"session_id":"s1","total_cost_usd":0.4,"num_turns":3,"is_error":false,"result":"design written"}'
`

func TestStudyDesign(t *testing.T) {
	t.Parallel()
	day := time.Date(2026, 11, 23, 9, 30, 0, 0, time.Local)
	const d = "2026-11-23"
	setup := func(t *testing.T, mode string, product bool) (r *Runner, root string) {
		t.Helper()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeDesign), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{Forge: "none", Merge: "self"}
		a.Defaults()
		if product {
			a.Product = &adapter.Product{Dir: "docs/product"}
		}
		return &Runner{Env: []string{"FAKE_MODE=" + mode, "FAKE_DATE=" + d}, Root: dir, Claude: fake, Now: func() time.Time { return day }, Engine: func() (*state.Engine, error) {
			c := *a
			return state.New(dir, &c, nil)
		}}, root
	}
	// write commits files into a clone at branch (from origin's when it
	// exists, else main) and pushes it.
	write := func(t *testing.T, root, branch string, files map[string]string) {
		t.Helper()
		other := filepath.Join(root, "other-"+strings.ReplaceAll(branch, "/", "-"))
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		sh(t, other, "git", "config", "user.email", "t@example.com")
		sh(t, other, "git", "config", "user.name", "t")
		if branch != "main" {
			sh(t, other, "git", "switch", "-q", "-c", branch)
		}
		for p, body := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(other, p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(other, p), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		sh(t, other, "git", "add", "-A")
		sh(t, other, "git", "commit", "-qm", "seed "+branch)
		sh(t, other, "git", "push", "-q", "origin", branch)
	}
	const owner = "---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n"
	journey := func(id, title, expectation string) string {
		return "---\nid: " + id + "\ntitle: " + title + "\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] " + expectation + "\"\n---\n\nThe task.\n"
	}
	last := func(t *testing.T, r *Runner) []Entry {
		t.Helper()
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		es, _, err := readEnded(f)
		if err != nil {
			t.Fatal(err)
		}
		return es
	}
	type tc struct {
		name, mode string
		base       bool // the base holds the owner persona and J-1
		earlier    bool // a run earlier today pushed the branch holding the persona and J-1
		want       []string
		stuck      []string // what the error names, when stuck
	}
	run := func(t *testing.T, c tc) {
		r, root := setup(t, c.mode, true)
		if c.base {
			write(t, root, "main", map[string]string{"docs/product/personas/owner.md": owner, "docs/product/journeys/J-1.md": journey("J-1", "File an idea", "an item exists")})
			sh(t, r.Root, "git", "pull", "-q", "origin", "main")
		}
		if c.earlier {
			write(t, root, "docs/study-design-"+d, map[string]string{"docs/product/personas/owner.md": owner, "docs/product/journeys/J-1.md": journey("J-1", "File an idea", "the morning's expectation")})
		}
		paths, err := r.StudyDesign()
		dir, _ := filepath.EvalSymlinks(r.Root)
		if got, _ := os.ReadFile(filepath.Join(root, "design-pwd")); strings.TrimSpace(string(got)) != dir {
			t.Errorf("the session ran in %q, want the main checkout %s", got, dir)
		}
		es := last(t, r)
		if len(es) != 1 || es[0].Item != "-" || es[0].Step != "study-design" {
			t.Fatalf("run log: want one line, item -, step study-design; got %+v", es)
		}
		if c.stuck == nil {
			if err != nil {
				t.Fatalf("stuck: %v", err)
			}
			if !slices.Equal(paths, c.want) {
				t.Errorf("paths %v, want %v", paths, c.want)
			}
			if es[0].Outcome != "advanced" || es[0].Reached != "study-design" {
				t.Errorf("run log line %+v, want advanced, reached study-design", es[0])
			}
			return
		}
		if err == nil {
			t.Fatalf("succeeded with %v, want stuck", paths)
		}
		for _, w := range c.stuck {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("error %q does not name %q", err, w)
			}
			if !strings.Contains(es[0].Error, w) {
				t.Errorf("run log error %q does not name %q", es[0].Error, w)
			}
		}
		if es[0].Outcome != "stuck" {
			t.Errorf("run log line %+v, want stuck", es[0])
		}
	}

	t.Run("T-078 AC-3: factory study-design succeeds only when origin's docs/study-design-<date> holds a new or changed persona or journey with no fault, and is stuck naming the file and the fault otherwise, with one run-log line", func(t *testing.T) {
		t.Parallel()
		for _, c := range []tc{
			{name: "a new persona and journey pushed", mode: "new", want: []string{"docs/product/journeys/J-1.md", "docs/product/personas/owner.md"}},
			{name: "committed on the local branch, pushed by the runner", mode: "local", want: []string{"docs/product/journeys/J-1.md", "docs/product/personas/owner.md"}},
			{name: "a journey the base holds, changed", mode: "edit", base: true, want: []string{"docs/product/journeys/J-1.md"}},
			{name: "nothing written", mode: "nothing", stuck: []string{"no new or changed persona or journey under docs/product on origin/docs/study-design-" + d}},
			{name: "a journey naming a persona with no file", mode: "fault", stuck: []string{"docs/product/journeys/J-1.md", `persona "nobody" has no file`}},
			{name: "only a template, which no reader reads", mode: "template", stuck: []string{"no new or changed persona or journey"}},
			{name: "only a journey in a subdirectory, which no reader reads", mode: "nested", stuck: []string{"no new or changed persona or journey"}},
			{name: "rewriting a journey to the bytes the base holds", mode: "unchanged", base: true, stuck: []string{"no new or changed persona or journey"}},
		} {
			t.Run(c.name, func(t *testing.T) { run(t, c) })
		}
	})

	t.Run("T-078 AC-5: a second run the same day succeeds only on its own change", func(t *testing.T) {
		t.Parallel()
		for _, c := range []tc{
			{name: "a session that rewrites the branch's journey to the bytes it held is stuck, though the branch differs from the base", mode: "same", earlier: true, stuck: []string{"no new or changed persona or journey"}},
			{name: "a session that writes nothing is stuck", mode: "nothing", earlier: true, stuck: []string{"no new or changed persona or journey"}},
			{name: "a session that adds J-2 succeeds with J-2 alone", mode: "second", earlier: true, want: []string{"docs/product/journeys/J-2.md"}},
		} {
			t.Run(c.name, func(t *testing.T) { run(t, c) })
		}
	})

	t.Run("T-078 AC-4: with no product: StudyDesign starts no session and logs nothing", func(t *testing.T) {
		t.Parallel()
		r, root := setup(t, "new", false)
		_, err := r.StudyDesign()
		if !errors.Is(err, ErrNoProduct) {
			t.Fatalf("err %v, want ErrNoProduct", err)
		}
		if _, err := os.Stat(filepath.Join(root, "design-prompt.md")); !os.IsNotExist(err) {
			t.Errorf("a session ran: %v", err)
		}
		p, _ := r.LogPath()
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("the run log exists: %v", err)
		}
	})
}
