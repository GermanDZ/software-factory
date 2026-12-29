package mergetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// walkFake is a fake walk session: it says it ran, then writes a record in
// its working directory.
const walkFake = `#!/bin/sh
cat > /dev/null
touch "$WALK_OUT/ran"
printf '## What I did\n\nI ran it.\n' > record.md
echo '{"session_id":"w1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestWalkCommand(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	walkEnv := func(t *testing.T) (out string, env []string) {
		t.Helper()
		fake := t.TempDir()
		out = t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(walkFake), 0o755); err != nil {
			t.Fatal(err)
		}
		return out, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "WALK_OUT="+out)
	}
	// walkRepo is a clone whose base holds the personas owner and reviewer
	// and J-01 for owner, under the adapter's product and commands.
	walkRepo := func(t *testing.T, product bool, commands string) string {
		t.Helper()
		repo := plugRepo(t)
		yml := "forge: none\ntest_globs: [\"*_test.go\"]\njudges: []\nsession: {retries: 1}\n" + commands
		if product {
			yml += "product: {dir: docs/product}\n"
		}
		plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), yml)
		plugWrite(t, filepath.Join(repo, "docs/product/personas/owner.md"), "---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n")
		plugWrite(t, filepath.Join(repo, "docs/product/personas/reviewer.md"), "---\nid: reviewer\nname: A reviewer\n---\n\nReads.\n")
		plugWrite(t, filepath.Join(repo, "docs/product/journeys/J-01.md"), "---\nid: J-01\ntitle: File an idea\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] an item exists\"\n---\n\nThe task.\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "the product")
		plugGit(t, repo, "push", "-q", "origin", "main")
		return repo
	}
	const stage = "commands:\n  stage: 'echo run it here'\n  product_data: 'echo data'\n"
	ran := func(out string) bool {
		_, err := os.Stat(filepath.Join(out, "ran"))
		return err == nil
	}

	t.Run("T-079 AC-5: factory walk exits non-zero printing why, starting no session, for an unknown journey, an unknown persona, a persona the journey does not name, no commands.stage and a failing stage", func(t *testing.T) {
		for _, c := range []struct {
			name, commands string
			args           []string
			product        bool
			want           string
		}{
			{"unknown journey", stage, []string{"J-09", "owner"}, true, "journey J-09 is not under docs/product/journeys"},
			{"unknown persona", stage, []string{"J-01", "nobody"}, true, "persona nobody is not under"},
			{"a persona the journey does not name", stage, []string{"J-01", "reviewer"}, true, "journey J-01 does not name persona reviewer"},
			{"no commands.stage", "", []string{"J-01", "owner"}, true, "no stage command is declared"},
			{"a failing stage", "commands:\n  stage: 'echo the build broke; exit 2'\n", []string{"J-01", "owner"}, true, "the build broke"},
			{"no product:", stage, []string{"J-01", "owner"}, false, runner.ErrNoProduct.Error()},
			{"one argument", stage, []string{"J-01"}, true, "usage: factory walk <journey> <persona>"},
		} {
			t.Run(c.name, func(t *testing.T) {
				repo := walkRepo(t, c.product, c.commands)
				out, env := walkEnv(t)
				_, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline", "walk"}, c.args...)...)
				if err == nil || !strings.Contains(stderr, c.want) {
					t.Errorf("walk: err %v, want stderr holding %q:\n%s", err, c.want, stderr)
				}
				if ran(out) {
					t.Error("a session started")
				}
			})
		}
	})

	t.Run("T-079 AC-3: factory walk prints the record's and the data's paths and exits 0", func(t *testing.T) {
		repo := walkRepo(t, true, stage)
		out, env := walkEnv(t)
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "walk", "J-01", "owner")
		if err != nil {
			t.Fatalf("walk: %v\n%s", err, stderr)
		}
		if !ran(out) {
			t.Error("no session ran")
		}
		lines := strings.Fields(stdout)
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "docs/product/studies/") || !strings.HasSuffix(lines[0], "/walks/J-01.owner.1.md") || !strings.HasSuffix(lines[1], "/data/J-01.owner.1.txt") {
			t.Errorf("walk printed %q, want the record's and the data's paths", stdout)
		}
		day := strings.Split(lines[0], "/")[3]
		if got, err := exec.Command("git", "-C", repo, "show", "origin/docs/study-"+day+":"+lines[1]).Output(); err != nil || string(got) != "data\n" {
			t.Errorf("origin's data file %q", got)
		}
	})
}
