package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// adoptFake is a fake adopt session for the binary: it writes an adapter,
// the four scripts and one item on its branch, pushes it and opens a pull
// request through gh. $ADOPT_MODE=gatefail makes the gate red; routing adds
// an owner question in the item's Notes and a proposed decision.
const adoptFake = `#!/bin/sh
cat > "$ADOPT_OUT/prompt.md"
touch "$ADOPT_OUT/ran"
mkdir -p .claude docs/work-items docs/decisions scripts
printf 'items_dir: docs/work-items\ndecisions: docs/decisions\ntest_globs: ["*_test.go"]\ncommands:\n  gate: scripts/gate\n  test: scripts/test {paths}\n  worktree: scripts/worktree\n  smoke: scripts/smoke\n' > .claude/factory.yml
for s in gate test worktree smoke; do printf '#!/bin/sh\nexit 0\n' > scripts/$s; done
[ "$ADOPT_MODE" = gatefail ] && printf '#!/bin/sh\necho "typecheck: 2 errors"\nexit 1\n' > scripts/gate
chmod +x scripts/*
notes=""
[ "$ADOPT_MODE" = routing ] && notes='## Notes

- Owner question: the deploy to production runs from a laptop with a key this checkout lacks; who runs it once this ships?'
printf -- '---\nid: T-001\ntitle: the open work\nstatus: pending\nkind: feature\npriority: high\nacceptance: ["AC-1 it works"]\n---\n\n# T-001\n\n%s\n' "$notes" > docs/work-items/T-001.md
[ "$ADOPT_MODE" = routing ] && printf '# D-001 — The repository adopts the factory\n\n**Date**: 2026-11-18\n\n**status**: proposed\n\n**Decision**: adopt it.\n' > docs/decisions/D-001.md
git add -A
git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -qm "chore: adopt the factory"
git push -q -u origin chore/adopt-factory
gh pr create --fill > /dev/null
echo '{"session_id":"a1","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`

const adoptGh = `#!/bin/sh
case "$1 $2" in
"pr create") touch "$ADOPT_OUT/pr"; echo https://github.com/o/r/pull/7 ;;
"pr list") if [ -f "$ADOPT_OUT/pr" ]; then echo '[{"url":"https://github.com/o/r/pull/7"}]'; else echo '[]'; fi ;;
esac
`

// adoptSetup is a clone of a bare origin with no adapter, and the
// environment that runs the fake session and gh.
func adoptSetup(t *testing.T, mode string) (repo, out string, env []string) {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	repo = filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, repo)
	plugWrite(t, filepath.Join(repo, "README.md"), "an app\n")
	plugGit(t, repo, "add", "-A")
	plugGit(t, repo, "commit", "-qm", "init")
	plugGit(t, repo, "push", "-q", "origin", "main")
	plugGit(t, repo, "remote", "set-head", "origin", "main")
	fake, out := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{"claude": adoptFake, "gh": adoptGh} {
		if err := os.WriteFile(filepath.Join(fake, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "ADOPT_OUT="+out, "ADOPT_MODE="+mode)
	return repo, out, env
}

func TestAdoptCommand(t *testing.T) {
	t.Run("T-036 AC-1: factory adopt prints the pushed branch and the pull request's URL and exits 0", func(t *testing.T) {
		repo, _, env := adoptSetup(t, "ok")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "adopt", repo)
		if err != nil {
			t.Fatalf("adopt: %v\n%s", err, stderr)
		}
		for _, w := range []string{"branch chore/adopt-factory", "pull request https://github.com/o/r/pull/7"} {
			if !strings.Contains(stdout, w) {
				t.Errorf("stdout lacks %q:\n%s", w, stdout)
			}
		}
	})

	t.Run("T-036 AC-2: a red gate makes factory adopt exit non-zero naming the check, and status --base reads the branch's items", func(t *testing.T) {
		repo, _, env := adoptSetup(t, "gatefail")
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "adopt", repo)
		if err == nil || !strings.Contains(stderr, "gate check") || !strings.Contains(stderr, "typecheck: 2 errors") {
			t.Errorf("adopt: err %v, stderr:\n%s", err, stderr)
		}
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "--json", "status", "--base", "origin/chore/adopt-factory")
		if err != nil {
			t.Fatalf("status --base: %v\n%s", err, stderr)
		}
		if s := states(t, stdout); s["T-001"].State != "ready" {
			t.Errorf("status --base reads %+v, want T-001 ready:\n%s", s, stdout)
		}
	})

	t.Run("T-036 AC-2: status --base refuses --config and a ref that is not a remote-tracking branch", func(t *testing.T) {
		repo, _, env := adoptSetup(t, "ok")
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--config", filepath.Join(repo, "x.yml"), "status", "--base", "origin/main"); err == nil || !strings.Contains(stderr, "--config") {
			t.Errorf("status --base with --config: err %v, stderr:\n%s", err, stderr)
		}
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "status", "--base", "main"); err == nil || !strings.Contains(stderr, "remote-tracking") {
			t.Errorf("status --base main: err %v, stderr:\n%s", err, stderr)
		}
	})

	t.Run("T-036 AC-5: factory adopt on a repository whose base holds an adapter starts no session and exits non-zero naming it", func(t *testing.T) {
		repo, out, env := adoptSetup(t, "ok")
		plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), "forge: none\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "adapter")
		plugGit(t, repo, "push", "-q", "origin", "main")
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "adopt", repo)
		if err == nil || !strings.Contains(stderr, "an adapter on origin/main") {
			t.Errorf("adopt: err %v, stderr:\n%s", err, stderr)
		}
		if _, e := os.Stat(filepath.Join(out, "ran")); !os.IsNotExist(e) {
			t.Error("the session ran")
		}
	})
}
