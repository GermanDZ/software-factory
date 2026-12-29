package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// designFake is a fake study design session: it keeps its prompt and where
// it ran, then, unless $DESIGN_MODE is nothing, writes a persona and J-1 on
// a docs/study-design-<today> branch from a worktree of its own, commits,
// and removes the worktree; the runner pushes the branch.
const designFake = `#!/bin/sh
cat > "$DESIGN_OUT/prompt.md"
pwd -P > "$DESIGN_OUT/pwd"
if [ "$DESIGN_MODE" != nothing ]; then
  d=$(date +%F)
  git fetch -q origin
  git worktree add -q --no-track -B "docs/study-design-$d" "$DESIGN_OUT/wt" origin/main
  cd "$DESIGN_OUT/wt"
  mkdir -p docs/product/personas docs/product/journeys
  printf -- '---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n' > docs/product/personas/owner.md
  printf -- '---\nid: J-1\ntitle: File an idea\npersonas: [owner]\nseed: empty\nexpectations:\n  - "E-1 [outcome] an item exists"\n---\n\nThe task.\n' > docs/product/journeys/J-1.md
  git add -A
  git -c user.name=t -c user.email=t@example.com -c commit.gpgsign=false commit -qm "docs(study-design): $d"
  cd - > /dev/null && git worktree remove "$DESIGN_OUT/wt"
fi
echo '{"session_id":"s1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestStudyDesignCommand(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	designEnv := func(t *testing.T, mode string) (out string, env []string) {
		t.Helper()
		fake := t.TempDir()
		out = t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(designFake), 0o755); err != nil {
			t.Fatal(err)
		}
		return out, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "DESIGN_OUT="+out, "DESIGN_MODE="+mode)
	}
	// designRepo is a clone whose base names docs/product and reads
	// docs/vision.md for the step, with files more on the base.
	designRepo := func(t *testing.T, product bool, files map[string]string) string {
		t.Helper()
		repo := plugRepo(t)
		yml := "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\nread_first:\n  study-design: [docs/vision.md]\n"
		if product {
			yml += "product: {dir: docs/product}\n"
		}
		plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), yml)
		plugWrite(t, filepath.Join(repo, "docs/vision.md"), "# The vision\n")
		for p, body := range files {
			plugWrite(t, filepath.Join(repo, p), body)
		}
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "the product")
		plugGit(t, repo, "push", "-q", "origin", "main")
		return repo
	}
	prompt := func(t *testing.T, out string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(out, "prompt.md"))
		if err != nil {
			t.Fatalf("no session ran: %v", err)
		}
		return string(b)
	}

	t.Run("T-078 AC-2: the prompt factory study-design gives names the product directory, lists the base's personas and journeys or says there are none, and names read_first for study-design", func(t *testing.T) {
		held := map[string]string{
			"docs/product/personas/reviewer.md": "---\nid: reviewer\nname: The reviewer\n---\n\nReads pull requests.\n",
			"docs/product/journeys/J-7.md":      "---\nid: J-7\ntitle: Review a change\npersonas: [reviewer]\nseed: empty\nexpectations:\n  - \"E-1 [experience] the change is clear\"\n---\n\nThe task.\n",
		}
		broken := map[string]string{
			"docs/product/journeys/J-7.md": "---\nid: J-7\ntitle: Review a change\npersonas: [ghost]\nseed: empty\nexpectations:\n  - \"E-1 [experience] the change is clear\"\n---\n\nThe task.\n",
		}
		for _, tc := range []struct {
			name      string
			files     map[string]string
			has, lack []string
		}{
			{"the base holds a persona and a journey", held, []string{"`reviewer` (The reviewer)", "`J-7` Review a change", "docs/product/journeys/J-7.md"}, []string{runner.NoDesign("docs/product")}},
			{"the base holds none", nil, []string{runner.NoDesign("docs/product")}, []string{"J-7"}},
			{"the base's journey has a fault", broken, []string{"docs/product/journeys/J-7.md", `persona "ghost" has no file`, "fix them in this run"}, []string{runner.NoDesign("docs/product")}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := designRepo(t, true, tc.files)
				out, env := designEnv(t, "nothing")
				if _, _, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study-design"); err == nil {
					t.Error("a session that writes nothing made factory study-design succeed")
				}
				p := prompt(t, out)
				for _, w := range append([]string{"# sf-study-design", "## The product directory", "The product directory is `docs/product`", "- `docs/vision.md`"}, tc.has...) {
					if !strings.Contains(p, w) {
						t.Errorf("the prompt lacks %q:\n%s", w, p)
					}
				}
				for _, w := range tc.lack {
					if strings.Contains(p, w) {
						t.Errorf("the prompt holds %q:\n%s", w, p)
					}
				}
				if i, j := strings.Index(p, "## Read first"), strings.Index(p, "- `docs/vision.md`"); i < 0 || j < i {
					t.Errorf("docs/vision.md is not under ## Read first:\n%s", p)
				}
			})
		}
	})

	t.Run("T-078 AC-3: factory study-design prints the files its session wrote and exits 0, in the main checkout", func(t *testing.T) {
		repo := designRepo(t, true, nil)
		out, env := designEnv(t, "write")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study-design")
		if err != nil {
			t.Fatalf("study-design: %v\n%s", err, stderr)
		}
		if got, want := strings.Fields(stdout), []string{"docs/product/journeys/J-1.md", "docs/product/personas/owner.md"}; strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("study-design printed %q, want %v", stdout, want)
		}
		want, _ := filepath.EvalSymlinks(repo)
		if b, _ := os.ReadFile(filepath.Join(out, "pwd")); strings.TrimSpace(string(b)) != want {
			t.Errorf("the session ran in %q, want the main checkout %s", b, want)
		}
		stdout, _, _ = plugRun(t, bin, env, "--repo", repo, "--offline", "log", "--raw")
		if !strings.Contains(stdout, `"step":"study-design"`) || !strings.Contains(stdout, `"item":"-"`) || !strings.Contains(stdout, `"outcome":"advanced"`) {
			t.Errorf("the run log has no advanced study-design line:\n%s", stdout)
		}
	})

	t.Run("T-078 AC-4: with no product: factory study-design exits non-zero saying so and starts no session", func(t *testing.T) {
		repo := designRepo(t, false, nil)
		out, env := designEnv(t, "write")
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study-design")
		if err == nil || !strings.Contains(stderr, "no product directory is declared") {
			t.Errorf("study-design: err %v, stderr:\n%s", err, stderr)
		}
		if _, err := os.Stat(filepath.Join(out, "prompt.md")); !os.IsNotExist(err) {
			t.Errorf("a session ran: %v", err)
		}
		if _, err := os.Stat(filepath.Join(repo, ".git", "factory", "runs.jsonl")); !os.IsNotExist(err) {
			t.Errorf("the run log was written: %v", err)
		}
	})

	t.Run("study-design takes no argument", func(t *testing.T) {
		repo := designRepo(t, true, nil)
		out, env := designEnv(t, "write")
		_, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study-design", "x")
		if err == nil || !strings.Contains(stderr, "usage: factory study-design") {
			t.Errorf("study-design x: err %v, stderr:\n%s", err, stderr)
		}
		if _, err := os.Stat(filepath.Join(out, "prompt.md")); !os.IsNotExist(err) {
			t.Errorf("a session ran: %v", err)
		}
	})
}
