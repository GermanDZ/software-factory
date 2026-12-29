package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// retroFake is a fake retrospective session: it keeps its prompt and where
// it ran, then, unless $RETRO_MODE is nothing, writes today's retrospective
// on a pushed docs/retro-<today> branch from a worktree of its own, and
// removes the worktree.
const retroFake = `#!/bin/sh
cat > "$RETRO_OUT/prompt.md"
pwd -P > "$RETRO_OUT/pwd"
if [ "$RETRO_MODE" != nothing ]; then
  d=$(date +%F)
  git fetch -q origin
  git worktree add -q --no-track -B "docs/retro-$d" "$RETRO_OUT/wt" origin/main
  cd "$RETRO_OUT/wt"
  mkdir -p docs/retros
  echo "a retrospective" > "docs/retros/$d.md"
  git add -A
  git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -qm "docs(retro): $d"
  git push -q -u origin "docs/retro-$d"
  cd - > /dev/null && git worktree remove "$RETRO_OUT/wt"
fi
echo '{"session_id":"r1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

// retroLine is one run-log line for T-1.
const retroLine = `{"time":"2026-11-12T10:00:00Z","item":"T-1","step":"sf-plan","attempt":1,"model":"opus","turns":4,"cost_usd":0.75,"seconds":60,"from":"ready","reached":"planned","outcome":"advanced"}` + "\n"

func TestRetroCommand(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	retroEnv := func(t *testing.T, mode string) (out string, env []string) {
		t.Helper()
		fake := t.TempDir()
		out = t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(retroFake), 0o755); err != nil {
			t.Fatal(err)
		}
		return out, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "RETRO_OUT="+out, "RETRO_MODE="+mode)
	}
	retroRun := func(t *testing.T, env []string, repo string, args ...string) string {
		t.Helper()
		stdout, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline"}, args...)...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, stderr)
		}
		return stdout
	}
	retroPrompt := func(t *testing.T, out string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(out, "prompt.md"))
		if err != nil {
			t.Fatalf("no session ran: %v", err)
		}
		return string(b)
	}

	t.Run("T-026 AC-2: the prompt factory retro gives its session holds factory log's and factory log --outcomes' output, and says which is empty", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			repo      func(t *testing.T) string
			logged    bool
			has, lack string
		}{
			{"a run log and no done item: the outcomes are empty", func(t *testing.T) string { return plugRepo(t) }, true, runner.OutcomesEmpty, runner.LogEmpty},
			{"done items and no run log: the log is empty", func(t *testing.T) string { w, _ := outRepo(t, ""); return w }, false, runner.LogEmpty, runner.OutcomesEmpty},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := tc.repo(t)
				if tc.logged {
					plugWrite(t, filepath.Join(repo, ".git", "factory", "runs.jsonl"), retroLine)
				}
				out, env := retroEnv(t, "nothing")
				log := retroRun(t, env, repo, "log")
				outcomes := retroRun(t, env, repo, "log", "--outcomes")
				if tc.logged != strings.Contains(log, "T-1") {
					t.Fatalf("factory log does not read as the case says:\n%s", log)
				}
				if _, _, err := plugRun(t, bin, env, "--repo", repo, "--offline", "retro"); err == nil {
					t.Error("a session that writes nothing made factory retro succeed")
				}
				p := retroPrompt(t, out)
				for _, w := range []string{"# sf-retro", log, outcomes, tc.has} {
					if !strings.Contains(p, w) {
						t.Errorf("the prompt lacks %q:\n%s", w, p)
					}
				}
				if strings.Contains(p, tc.lack) {
					t.Errorf("the prompt holds %q:\n%s", tc.lack, p)
				}
			})
		}
	})

	t.Run("T-026 AC-3: factory retro prints the new file and exits 0; a session that leaves none exits 1", func(t *testing.T) {
		repo := plugRepo(t)
		out, env := retroEnv(t, "branch")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "retro")
		if err != nil {
			t.Fatalf("retro: %v\n%s", err, stderr)
		}
		path := strings.TrimSpace(stdout)
		if !strings.HasPrefix(path, "docs/retros/") || !strings.HasSuffix(path, ".md") {
			t.Errorf("retro printed %q, want docs/retros/<date>.md", stdout)
		}
		want, _ := filepath.EvalSymlinks(repo)
		if b, _ := os.ReadFile(filepath.Join(out, "pwd")); strings.TrimSpace(string(b)) != want {
			t.Errorf("the session ran in %q, want the main checkout %s", b, want)
		}
		if log := retroRun(t, env, repo, "log", "--raw"); !strings.Contains(log, `"step":"retro"`) || !strings.Contains(log, `"outcome":"advanced"`) {
			t.Errorf("the run log has no advanced retro line:\n%s", log)
		}

		// The same day again, with a session that writes nothing new.
		_, env = retroEnv(t, "nothing")
		stdout, stderr, err = plugRun(t, bin, env, "--repo", repo, "--offline", "retro")
		if err == nil || !strings.Contains(stderr, "no new file under docs/retros/") || strings.TrimSpace(stdout) != "" {
			t.Errorf("retro: err %v, stdout %q, stderr:\n%s", err, stdout, stderr)
		}
	})

	t.Run("retro takes no argument", func(t *testing.T) {
		repo := plugRepo(t)
		out, env := retroEnv(t, "branch")
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "retro", "now"); err == nil || !strings.Contains(stderr, "usage: factory retro") {
			t.Errorf("retro now: err %v, stderr:\n%s", err, stderr)
		}
		if _, err := os.Stat(filepath.Join(out, "prompt.md")); err == nil {
			t.Error("a session ran on a bad call")
		}
	})
}
