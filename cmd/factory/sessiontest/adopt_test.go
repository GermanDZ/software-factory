package sessiontest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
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
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, repo)
	plugWrite(t, filepath.Join(repo, "README.md"), "an app\n")
	plugGit(t, repo, "add", "-A")
	plugGit(t, repo, "commit", "-qm", "init")
	plugGit(t, repo, "push", "-q", "origin", "main")
	plugGit(t, repo, "remote", "set-head", "origin", "main")
	fake, out := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{"claude": adoptFake, "gh": adoptGh} {
		if err := testbin.WriteFile(filepath.Join(fake, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env = plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "ADOPT_OUT="+out, "ADOPT_MODE="+mode)
	return repo, out, env
}

func TestAdoptCommand(t *testing.T) {
	t.Parallel()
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
		// --fetch brings in a ref this clone has not seen before --base reads it.
		plugGit(t, repo, "update-ref", "-d", "refs/remotes/origin/chore/adopt-factory")
		stdout, stderr, err = plugRun(t, bin, env, "--repo", repo, "--offline", "--fetch", "--json", "status", "--base", "origin/chore/adopt-factory")
		if err != nil {
			t.Fatalf("--fetch status --base: %v\n%s", err, stderr)
		}
		if s := states(t, stdout); s["T-001"].State != "ready" {
			t.Errorf("--fetch status --base reads %+v, want T-001 ready:\n%s", s, stdout)
		}
	})

	t.Run("T-036 AC-1: factory adopt with a relative path makes its worktree beside the clone, not inside it", func(t *testing.T) {
		repo, _, env := adoptSetup(t, "ok")
		cmd := exec.Command(bin, "--offline", "adopt", filepath.Base(repo))
		cmd.Dir, cmd.Env = filepath.Dir(repo), env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("adopt: %v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(repo), "repo-worktrees", "adopt-factory")); err != nil {
			t.Errorf("no worktree beside the clone: %v", err)
		}
		if _, err := os.Stat(filepath.Join(repo, "repo-worktrees")); !os.IsNotExist(err) {
			t.Error("a worktree was made inside the clone")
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

// adoptBriefLines are what the adopt brief must tell the session to write
// (T-036 AC-3, AC-4), as the step's text says them.
var adoptBriefLines = []string{
	"`test_globs` for each stack",
	"`gate: scripts/gate`",
	"`test: scripts/test {paths}`",
	"one dispatcher",
	"`worktree: scripts/worktree`",
	"`smoke: scripts/smoke`",
	"`AC-n` criteria",
	"where the adapter's `decisions:` reads them",
	"`docs/factory.md`",
	"the repository's own adoption decision",
	"Perform no action outside the repository",
	"a deploy, a secret to fetch, a sibling repository's contract",
	"an owner question in the item's `## Notes`",
	"a `proposed` decision",
	"`AC-n [tried] <how to try it>`", // D-087 superseded D-082 §3's "Accepted by a person:"
}

func TestAdoptBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-036 AC-3: factory adopt --brief prints the adopt step's brief, starts no session, and tells the session to write the adapter, the four scripts, the items, the decisions, the note and the adoption decision, and nothing outside the repository", func(t *testing.T) {
		repo, out, env := adoptSetup(t, "ok")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "adopt", "--brief", repo)
		if err != nil {
			t.Fatalf("adopt --brief: %v\n%s", err, stderr)
		}
		if _, e := os.Stat(filepath.Join(out, "ran")); !os.IsNotExist(e) {
			t.Error("--brief started a session")
		}
		if !strings.HasPrefix(stdout, "# sf-adopt") || !strings.Contains(stdout, "base: origin/main") {
			t.Errorf("not the adopt brief for origin/main:\n%s", stdout)
		}
		skill, err := os.ReadFile(filepath.Join("..", "..", "..", "skills", "sf-adopt", "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range adoptBriefLines[:11] {
			if !strings.Contains(stdout, w) {
				t.Errorf("the brief lacks %q", w)
			}
			if !strings.Contains(string(skill), w) {
				t.Errorf("skills/sf-adopt/SKILL.md lacks %q", w)
			}
		}
		if _, e := os.Stat(filepath.Join(filepath.Dir(repo), "repo-worktrees")); !os.IsNotExist(e) {
			t.Error("--brief made a worktree")
		}
	})

	t.Run("T-036 AC-4: an adopt branch's proposed decision reads next sf-judge-owner and its item with a Notes question reads ready, next sf-judge-spec, and the brief says to write outside actions as such a question or decision", func(t *testing.T) {
		repo, _, env := adoptSetup(t, "routing")
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "adopt", repo); err != nil {
			t.Fatalf("adopt: %v\n%s", err, stderr)
		}
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "--json", "status", "--base", "origin/chore/adopt-factory")
		if err != nil {
			t.Fatalf("status --base: %v\n%s", err, stderr)
		}
		s := states(t, stdout)
		if d := s["D-001"]; d.State != "proposed" || d.Next != "sf-judge-owner" {
			t.Errorf("D-001 reads %+v, want proposed, next sf-judge-owner:\n%s", d, stdout)
		}
		if i := s["T-001"]; i.State != "ready" || i.Next != "sf-judge-spec" {
			t.Errorf("T-001 reads %+v, want ready, next sf-judge-spec:\n%s", i, stdout)
		}
		brief, stderr, err := plugRun(t, bin, env, "--repo", repo, "adopt", "--brief", repo)
		if err != nil {
			t.Fatalf("adopt --brief: %v\n%s", err, stderr)
		}
		for _, w := range adoptBriefLines[11:] {
			if !strings.Contains(brief, w) {
				t.Errorf("the brief lacks %q", w)
			}
		}
	})
}
