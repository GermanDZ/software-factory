package sessiontest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

func TestARunThatReachesMax(t *testing.T) {
	t.Parallel()
	t.Run("BUG-026 AC-3: factory run --max 1 with two items owed prints its table and a --max 1 line naming the item it left", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
		gitfixture.Init(t, up, "--bare", "-b", "main")
		gitfixture.Clone(t, up, dir)
		// factory claim commits; the global git config holds no identity.
		plugGit(t, dir, "config", "user.name", "t")
		plugGit(t, dir, "config", "user.email", "t@example.com")
		plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\nmerge: self\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n")
		for _, it := range []struct{ id, prio string }{{"BUG-1", "high"}, {"BUG-2", "low"}} {
			plugWrite(t, filepath.Join(dir, "docs/work-items", it.id+".md"), "---\nid: "+it.id+"\ntitle: a bug\nstatus: pending\nkind: bug\npriority: "+it.prio+"\nacceptance: [\"AC-1 fixed\"]\n---\n")
		}
		plugGit(t, dir, "add", "-A")
		plugGit(t, dir, "commit", "-qm", "init")
		plugGit(t, dir, "push", "-q", "origin", "main")
		fake, argsFile := plugFake(t)
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))

		stdout, stderr, err := plugRun(t, bin, env, "--repo", dir, "--offline", "run", "--max", "1")
		if err != nil {
			t.Fatalf("factory run: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
		}
		if plugArgs(t, argsFile) == nil {
			t.Fatalf("no session ran:\n%s", stderr)
		}
		if !strings.HasPrefix(stdout, "ID ") || !strings.Contains(stdout, "BUG-1") || !strings.Contains(stdout, "total") || strings.Contains(stdout, "BUG-2") {
			t.Errorf("stdout is not a table of BUG-1's one step:\n%s", stdout)
		}
		if strings.Contains(stdout, "--max") {
			t.Errorf("the --max line went to stdout:\n%s", stdout)
		}
		var line string
		for _, l := range strings.Split(stderr, "\n") {
			if strings.Contains(l, "--max 1") {
				line = l
			}
		}
		if line == "" || !strings.Contains(line, "BUG-2 next sf-judge-spec") {
			t.Errorf("stderr has no --max 1 line naming BUG-2 next sf-judge-spec:\n%s", stderr)
		}
	})
}
