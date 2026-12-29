package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// fakeAdopt is a fake adopt session: it keeps its prompt and where it ran,
// writes an adapter, the four scripts and one item on the branch it is on,
// pushes it and opens a pull request through gh. $ADOPT_MODE breaks one
// part, to play a session whose branch a check refuses.
const fakeAdopt = `#!/bin/sh
cat > "$ADOPT_OUT/prompt.md"
pwd -P > "$ADOPT_OUT/pwd"
touch "$ADOPT_OUT/ran"
mkdir -p .claude docs/work-items scripts
test="scripts/test {paths}"; [ "$ADOPT_MODE" = nopaths ] && test="scripts/test"
printf 'items_dir: docs/work-items\ntest_globs: ["*_test.go"]\ncommands:\n  gate: scripts/gate\n  test: %s\n  worktree: scripts/worktree\n  smoke: scripts/smoke\n' "$test" > .claude/factory.yml
printf '#!/bin/sh\npwd -P > "$ADOPT_OUT/wt-pwd"\necho "$FACTORY_SOURCE" > "$ADOPT_OUT/source"\ncp "$FACTORY_SOURCE/.env" .env\n' > scripts/worktree
[ "$ADOPT_MODE" = wtfail ] && printf '#!/bin/sh\necho "no secrets here"\nexit 1\n' > scripts/worktree
printf '#!/bin/sh\ntest -f .env || { echo "gate: no .env"; exit 1; }\necho gate green\n' > scripts/gate
[ "$ADOPT_MODE" = gatefail ] && printf '#!/bin/sh\necho "lint: 3 problems"\nexit 1\n' > scripts/gate
printf '#!/bin/sh\nexit 0\n' > scripts/test
printf '#!/bin/sh\nexit 0\n' > scripts/smoke
[ "$ADOPT_MODE" = nosmoke ] && rm scripts/smoke
chmod +x scripts/*
[ "$ADOPT_MODE" = noexec ] && chmod -x scripts/test
if [ "$ADOPT_MODE" != noitems ]; then
  printf -- '---\nid: T-001\ntitle: the open work\nstatus: pending\nkind: feature\npriority: high\nacceptance: ["AC-1 it works"]\n---\n' > docs/work-items/T-001.md
fi
[ "$ADOPT_MODE" = broken ] && printf -- '---\nid: BUG-1\ntitle: broken\n' > docs/work-items/BUG-1.md
git add -A && git commit -qm "chore: adopt the factory" && git push -q -u origin chore/adopt-factory
gh pr create --fill > /dev/null
echo '{"session_id":"a1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`

// fakeGh answers pr create with a URL and pr list with that URL once one
// was created (or $ADOPT_OUT/pr exists), and logs every call.
const fakeGh = `#!/bin/sh
echo "$*" >> "$ADOPT_OUT/gh.log"
case "$1 $2" in
"pr create") touch "$ADOPT_OUT/pr"; echo https://github.com/o/r/pull/7 ;;
"pr list") if [ -f "$ADOPT_OUT/pr" ]; then echo '[{"url":"https://github.com/o/r/pull/7"}]'; else echo '[]'; fi ;;
esac
`

// adoptRepo is a clone of a bare origin with no adapter, an ignored .env
// in the checkout, and the fake session and gh on PATH.
func adoptRepo(t *testing.T, mode string) (dir, out string, r *Runner) {
	t.Helper()
	dir, _, _ = newRepo(t, "main")
	out, bin := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{"claude": fakeAdopt, "gh": fakeGh} {
		if err := testbin.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TOKEN=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("ADOPT_OUT", out)
	t.Setenv("ADOPT_MODE", mode)
	return dir, out, &Runner{Root: dir, Claude: filepath.Join(bin, "claude")}
}

func logEntries(t *testing.T, r *Runner) []Entry {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var es []Entry
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var e Entry
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatal(err)
		}
		if e.Outcome != "started" {
			es = append(es, e)
		}
	}
	return es
}

func gitText(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitOut(dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestAdopt(t *testing.T) {
	t.Run("T-036 AC-1: factory adopt runs one session in a new worktree, leaves the checkout as it was, and returns the pushed branch and the pull request", func(t *testing.T) {
		dir, out, r := adoptRepo(t, "ok")
		// A checkout someone is working in: a modified file, an untracked one, a stash.
		if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitText(t, dir, "add", "notes.txt")
		gitText(t, dir, "commit", "-qm", "notes")
		if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("stashed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitText(t, dir, "stash", "push", "-q", "-m", "work in progress")
		if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("edited\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scratch.txt"), []byte("untracked\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		snap := func() string {
			return gitText(t, dir, "rev-parse", "--abbrev-ref", "HEAD") + gitText(t, dir, "ls-files", "-s") +
				gitText(t, dir, "status", "--porcelain") + gitText(t, dir, "stash", "list")
		}
		before := snap()
		res, err := r.Adopt(AdoptOptions{})
		if err != nil {
			t.Fatalf("adopt: %v", err)
		}
		if after := snap(); after != before {
			t.Errorf("the checkout changed:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		if res.Branch != AdoptBranch || res.PR != "https://github.com/o/r/pull/7" {
			t.Errorf("result %+v, want the branch and the pull request's URL", res)
		}
		ran, _ := os.ReadFile(filepath.Join(out, "pwd"))
		want := r.adapterForAdopt().WorktreePath(dir, "adopt-factory")
		want, _ = filepath.EvalSymlinks(want)
		if strings.TrimSpace(string(ran)) != want {
			t.Errorf("the session ran in %q, want the new worktree %s", ran, want)
		}
		if refs := strings.Fields(gitText(t, dir, "ls-remote", "origin", "refs/heads/"+AdoptBranch)); len(refs) != 2 {
			t.Errorf("origin holds %v for %s, want one sha", refs, AdoptBranch)
		}
		gh, _ := os.ReadFile(filepath.Join(out, "gh.log"))
		if n := strings.Count(string(gh), "pr create"); n != 1 {
			t.Errorf("%d pull requests opened, want 1:\n%s", n, gh)
		}
		es := logEntries(t, r)
		if len(es) != 1 || es[0].Step != "adopt" || es[0].Outcome != "advanced" || es[0].Worktree == "" {
			t.Errorf("run log %+v, want one advanced adopt entry with its worktree", es)
		}
		p, _ := os.ReadFile(filepath.Join(out, "prompt.md"))
		if !strings.Contains(string(p), "# sf-adopt") || !strings.Contains(string(p), "base: origin/main") {
			t.Errorf("the prompt is not the adopt step's:\n%s", p)
		}
	})

	t.Run("T-036 AC-2: the gate runs in a scratch worktree after the worktree command, with the checkout as FACTORY_SOURCE, and nothing is left behind", func(t *testing.T) {
		dir, out, r := adoptRepo(t, "ok")
		if _, err := r.Adopt(AdoptOptions{Offline: true}); err != nil {
			t.Fatalf("adopt: %v", err)
		}
		src, _ := os.ReadFile(filepath.Join(out, "source"))
		abs, _ := filepath.Abs(dir)
		if strings.TrimSpace(string(src)) != abs {
			t.Errorf("FACTORY_SOURCE %q, want %s", src, abs)
		}
		wt, _ := os.ReadFile(filepath.Join(out, "wt-pwd"))
		if w := strings.TrimSpace(string(wt)); w == "" {
			t.Error("the worktree command never ran")
		} else if _, err := os.Stat(w); !os.IsNotExist(err) {
			t.Errorf("the scratch worktree %s is still there", w)
		} else if list := gitText(t, dir, "worktree", "list"); strings.Contains(list, w) {
			t.Errorf("git still lists the scratch worktree:\n%s", list)
		}
	})

	for _, c := range []struct{ mode, check, output string }{
		{"broken", "items", "BUG-1"},
		{"noitems", "items", "no work items"},
		{"nopaths", "commands", "{paths}"},
		{"nosmoke", "commands", "scripts/smoke"},
		{"noexec", "commands", "scripts/test is not executable"},
		{"gatefail", "gate", "lint: 3 problems"},
		{"wtfail", "gate", "no secrets here"},
	} {
		t.Run("T-036 AC-2: a branch whose "+c.check+" check fails ("+c.mode+") is stuck, named, and left as the session pushed it", func(t *testing.T) {
			dir, _, r := adoptRepo(t, c.mode)
			_, err := r.Adopt(AdoptOptions{Offline: true})
			if err == nil {
				t.Fatal("adopt succeeded")
			}
			if !strings.Contains(err.Error(), c.check+" check") || !strings.Contains(err.Error(), c.output) {
				t.Errorf("error %q, want the %s check named with %q", err, c.check, c.output)
			}
			es := logEntries(t, r)
			if len(es) != 1 || es[0].Outcome != "stuck" || !strings.Contains(es[0].Error, c.check+" check") {
				t.Errorf("run log %+v, want one stuck entry naming the check", es)
			}
			remote := strings.Fields(gitText(t, dir, "ls-remote", "origin", "refs/heads/"+AdoptBranch))
			local := strings.TrimSpace(gitText(t, dir, "rev-parse", "refs/remotes/origin/"+AdoptBranch))
			if len(remote) != 2 || remote[0] != local {
				t.Errorf("the pushed branch moved: origin %v, fetched %s", remote, local)
			}
		})
	}

	refused := func(t *testing.T, r *Runner, out, want string, o AdoptOptions) {
		t.Helper()
		_, err := r.Adopt(o)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("adopt: %v, want a refusal naming %q", err, want)
		}
		if _, e := os.Stat(filepath.Join(out, "ran")); !os.IsNotExist(e) {
			t.Error("the session ran")
		}
		if es := logEntries(t, r); len(es) != 0 {
			t.Errorf("run log %+v, want nothing", es)
		}
		if _, e := os.Stat(r.adapterForAdopt().WorktreePath(r.Root, "adopt-factory")); !os.IsNotExist(e) {
			t.Error("a worktree was made")
		}
	}
	t.Run("T-036 AC-5: a base that already holds an adapter starts no session", func(t *testing.T) {
		dir, out, r := adoptRepo(t, "ok")
		if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".claude/factory.yml"), []byte("forge: none\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitText(t, dir, "add", ".claude")
		gitText(t, dir, "commit", "-qm", "adapter")
		gitText(t, dir, "push", "-q", "origin", "main")
		refused(t, r, out, "an adapter on origin/main", AdoptOptions{Offline: true})
	})
	t.Run("T-036 AC-5: a pushed chore/adopt-factory starts no session", func(t *testing.T) {
		dir, out, r := adoptRepo(t, "ok")
		gitText(t, dir, "push", "-q", "origin", "HEAD:refs/heads/"+AdoptBranch)
		refused(t, r, out, "origin/"+AdoptBranch, AdoptOptions{Offline: true})
	})
	t.Run("T-036 AC-5: a local chore/adopt-factory starts no session", func(t *testing.T) {
		dir, out, r := adoptRepo(t, "ok")
		gitText(t, dir, "branch", AdoptBranch)
		refused(t, r, out, "a local branch "+AdoptBranch, AdoptOptions{Offline: true})
	})
	t.Run("T-036 AC-5: an open pull request from chore/adopt-factory starts no session", func(t *testing.T) {
		_, out, r := adoptRepo(t, "ok")
		if err := os.WriteFile(filepath.Join(out, "pr"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		refused(t, r, out, "https://github.com/o/r/pull/7", AdoptOptions{})
	})
	t.Run("T-036 AC-5: a gh that cannot say starts no session, and names --offline", func(t *testing.T) {
		_, out, r := adoptRepo(t, "ok")
		bad := t.TempDir()
		if err := testbin.WriteFile(filepath.Join(bad, "gh"), []byte("#!/bin/sh\necho 'not a GitHub repository' >&2\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bad+string(os.PathListSeparator)+os.Getenv("PATH"))
		refused(t, r, out, "--offline", AdoptOptions{})
	})
}
