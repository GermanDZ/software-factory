package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake filing session. It keeps its prompt and the directory it ran in,
// then files T-2 as $FAKE_MODE says: on a pushed docs/T-2-file branch, on
// the base, on a branch it never pushes, on a pushed branch not named after
// the item, or not at all, and removes its worktree, as sf-item's steps do.
// With FAKE_OTHER set, another worktree of the clone first commits T-9 on
// chore/T-9-x and keeps it.
const fakeFile = `#!/bin/sh
cat > ../file-prompt.md
pwd -P > ../file-pwd
[ "$FAKE_MODE" = nothing ] && { echo '{"session_id":"f1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"covered"}'; exit 0; }
[ -n "$FAKE_OTHER" ] && {
git worktree add -q --no-track -b chore/T-9-x ../other origin/main
(cd ../other && printf -- '---\nid: T-9\ntitle: nine\nstatus: pending\nkind: chore\npriority: low\nacceptance: ["AC-1 x"]\n---\n' > docs/work-items/T-9.md && git add -A && git commit -qm "docs(T-9): by hand")
}
branch=docs/T-2-file
[ "$FAKE_MODE" = misnamed ] && branch=docs/file-items
git fetch -q origin
git worktree add -q --no-track -b "$branch" ../filing origin/main
cd ../filing
cat > docs/work-items/T-2.md <<'ITEM'
---
id: T-2
title: a filed idea
status: pending
kind: feature
priority: low
acceptance: ["AC-1 something a test reaches"]
---
ITEM
# A filing from a study's sentence: the step's rule turns its
# "(finding <x>)" ending into the frontmatter's finding.
f=$(sed -n 's/^File a work item for: .*(finding \([^)]*\))$/\1/p' ../file-prompt.md)
if [ -n "$f" ] && grep -q 'write .finding: <date>/F-n. in the frontmatter' ../file-prompt.md; then
printf -- '---\nid: T-2\ntitle: a filed idea\nstatus: pending\nkind: feature\npriority: low\nfinding: %s\nacceptance: ["AC-1 something a test reaches"]\n---\n' "$f" > docs/work-items/T-2.md
fi
git add -A && git commit -qm "docs(T-2): file work item"
case "$FAKE_MODE" in
base) git push -q origin HEAD:main ;;
local) ;;
*) git push -q -u origin "$branch" ;;
esac
cd - > /dev/null
git worktree remove ../filing
echo '{"session_id":"f1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"filed T-2"}'
`

func TestFileReadsANewItem(t *testing.T) {
	t.Parallel()
	setup := func(t *testing.T, mode string) (r *Runner, root string) {
		t.Helper()
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeFile), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{Forge: "none", Merge: "self"}
		a.Defaults()
		return &Runner{Env: []string{"FAKE_MODE=" + mode}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) {
			c := *a
			return state.New(dir, &c, nil)
		}}, root
	}
	lastEntry := func(t *testing.T, r *Runner) Entry {
		t.Helper()
		p, err := r.LogPath()
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		var e Entry
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	t.Run("T-003 AC-3: factory file runs the step in the main checkout and succeeds only when the engine afterwards reads a new item on the base or on a pushed branch named after it", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name, mode string
			ok         bool
			reason     string
		}{
			{"a branch named after the new item pushed to origin", "branch", true, ""},
			{"the item pushed to the base", "base", true, ""},
			{"T-041 AC-3: a filing the session committed on a local branch is pushed by the runner after it, and filed", "local", true, ""},
			{"a pushed branch not named after the item is stuck", "misnamed", false, "no new item"},
			{"a session that files nothing is stuck", "nothing", false, "no new item"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				r, root := setup(t, tc.mode)
				id, err := r.File("tea shops want a loyalty card")
				dir, _ := filepath.EvalSymlinks(r.Root)
				if got := strings.TrimSpace(read(t, filepath.Join(root, "file-pwd"))); got != dir {
					t.Errorf("the session ran in %s, want the main checkout %s", got, dir)
				}
				p := read(t, filepath.Join(root, "file-prompt.md"))
				for _, want := range []string{"# sf-item", "File a work item for: tea shops want a loyalty card", "The end of your turn is the end of this session"} {
					if !strings.Contains(p, want) {
						t.Errorf("the prompt lacks %q:\n%s", want, p)
					}
				}
				e := lastEntry(t, r)
				if e.Step != "item" || e.CostUSD != 0.25 || e.BriefBytes == nil || *e.BriefBytes != len(p) {
					t.Errorf("run log entry %+v: want step item, cost 0.25, brief_bytes %d", e, len(p))
				}
				if tc.ok {
					if err != nil || id != "T-2" {
						t.Fatalf("file: %q, %v; want T-2", id, err)
					}
					if e.Item != "T-2" || e.Outcome != "advanced" || e.Reached != "ready" && e.Reached != "claimed" {
						t.Errorf("run log entry %+v: want T-2 advanced", e)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), tc.reason) {
					t.Fatalf("file: %q, %v; want an error naming %q", id, err, tc.reason)
				}
				if e.Item != "-" || e.Outcome != "stuck" || !strings.Contains(e.Error, tc.reason) {
					t.Errorf("run log entry %+v: want - stuck with %q", e, tc.reason)
				}
			})
		}
	})

	t.Run("T-081 AC-1: factory file given a sentence ending (finding 2026-12-01/F-3) files an item whose frontmatter holds finding: 2026-12-01/F-3", func(t *testing.T) {
		t.Parallel()
		r, root := setup(t, "branch")
		id, err := r.File("tea shops want a loyalty card (finding 2026-12-01/F-3)")
		if err != nil || id != "T-2" {
			t.Fatalf("file: %q, %v; want T-2", id, err)
		}
		p := read(t, filepath.Join(root, "file-prompt.md"))
		if !strings.Contains(p, "File a work item for: tea shops want a loyalty card (finding 2026-12-01/F-3)\n") || !strings.Contains(p, "leave the parenthesis out of the") {
			t.Errorf("the prompt does not carry the sentence and the finding rule:\n%s", p)
		}
		it, err := items.Parse([]byte(gitText(t, r.Root, "show", "origin/docs/T-2-file:docs/work-items/T-2.md")))
		if err != nil || it.Finding != "2026-12-01/F-3" {
			t.Errorf("the filed item: %+v, %v; want finding 2026-12-01/F-3", it, err)
		}

		// A sentence that names no finding files an item with none.
		r, _ = setup(t, "branch")
		if _, err := r.File("tea shops want a loyalty card"); err != nil {
			t.Fatal(err)
		}
		if it, err := items.Parse([]byte(gitText(t, r.Root, "show", "origin/docs/T-2-file:docs/work-items/T-2.md"))); err != nil || it.Finding != "" {
			t.Errorf("an item filed from no finding: %+v, %v", it, err)
		}
	})

	t.Run("an item another clone pushed before the session is known, not taken for the session's filing", func(t *testing.T) {
		t.Parallel()
		r, root := setup(t, "nothing")
		other := filepath.Join(root, "other")
		gitfixture.Clone(t, filepath.Join(root, "o.git"), other)
		sh(t, other, "git", "config", "user.email", "t@example.com")
		sh(t, other, "git", "config", "user.name", "t")
		if err := os.WriteFile(filepath.Join(other, "docs/work-items/T-3.md"), []byte("---\nid: T-3\ntitle: filed elsewhere\nstatus: pending\nkind: feature\npriority: low\nacceptance: [\"AC-1 something\"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, other, "git", "add", "-A")
		sh(t, other, "git", "commit", "-qm", "docs(T-3): file work item")
		sh(t, other, "git", "push", "-q", "origin", "main")

		id, err := r.File("an idea already covered")
		if err == nil || !strings.Contains(err.Error(), "no new item") {
			t.Fatalf("file: %q, %v; want stuck with \"no new item\", not T-3 advanced", id, err)
		}
		if e := lastEntry(t, r); e.Item != "-" || e.Outcome != "stuck" {
			t.Errorf("run log entry %+v: want - stuck", e)
		}
	})

	t.Run("BUG-020 AC-4: factory file pushes the session's docs/T-2-file filing, not another worktree's chore/T-9-x", func(t *testing.T) {
		t.Parallel()
		r, root := setup(t, "local")
		r.Env = append(r.Env, "FAKE_OTHER=1")
		var buf syncBuf
		r.Out = &buf
		id, err := r.File("tea shops want a loyalty card")
		if err != nil || id != "T-2" {
			t.Fatalf("file: %q, %v; want T-2", id, err)
		}
		if !strings.Contains(gitText(t, r.Root, "branch", "--list", "chore/T-9-x"), "chore/T-9-x") {
			t.Fatal("the fake left no local chore/T-9-x")
		}
		origin := filepath.Join(root, "o.git")
		if !onOrigin(origin, "docs/T-2-file") {
			t.Error("origin lacks docs/T-2-file: the session's filing was not pushed")
		}
		if onOrigin(origin, "chore/T-9-x") {
			t.Error("origin has chore/T-9-x: factory file pushed another worktree's branch")
		}
		if got := allToolNames([]Entry{lastEntry(t, r)}); got != "push open-pr" {
			t.Errorf("the filing's tool runs %q, want T-2's push open-pr alone", got)
		}
		noToolFor(t, buf.String(), "T-9")
	})

	t.Run("a new item file that does not parse is stuck with the parse error", func(t *testing.T) {
		t.Parallel()
		r, root := setup(t, "branch")
		bad := strings.Replace(fakeFile, "kind: feature", "kind: [", 1)
		if err := testbin.WriteFile(filepath.Join(root, "claude"), []byte(bad), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := r.File("an idea"); err == nil || !strings.Contains(err.Error(), "T-2") {
			t.Fatalf("file: %v; want stuck naming T-2's parse error", err)
		}
	})
}
