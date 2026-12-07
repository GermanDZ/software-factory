package sessiontest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFixturesCommitWithTheirOwnIdentity holds the fixtures the factory
// binary commits in (factory claim, a walk's record) to an identity of
// their own, under testgit's config, which refuses one derived from the
// host (BUG-027).
func TestFixturesCommitWithTheirOwnIdentity(t *testing.T) {
	t.Parallel()
	t.Run("BUG-027 AC-2: under testgit's environment, which refuses a host-derived identity, a plain git commit in plugRepo's and modelsRepo's clones succeeds with the identity the fixture set, as the binary's claim and walk commits there do", func(t *testing.T) {
		t.Parallel()
		out, err := exec.Command("git", "config", "--global", "--get", "user.useConfigOnly").Output()
		if err != nil || strings.TrimSpace(string(out)) != "true" {
			t.Fatalf("the test process's git reads user.useConfigOnly %q (%v), want true: a missing identity would not fail here", out, err)
		}
		for name, dir := range map[string]string{"plugRepo": plugRepo(t), "modelsRepo": modelsRepo(t)} {
			// No -c and no GIT_AUTHOR_*: only what the clone's config holds.
			var env []string
			for _, kv := range os.Environ() {
				k, _, _ := strings.Cut(kv, "=")
				if !strings.HasPrefix(k, "GIT_AUTHOR_") && !strings.HasPrefix(k, "GIT_COMMITTER_") && k != "EMAIL" {
					env = append(env, kv)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"add", "f.txt"}, {"commit", "-qm", "a commit the fixture's identity makes"}} {
				cmd := exec.Command("git", args...)
				cmd.Dir, cmd.Env = dir, env
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s: git %v: %v\n%s", name, args, err, out)
				}
			}
			got := plugGitOut(t, dir, "log", "-1", "--format=%an <%ae>|%cn <%ce>")
			if got != "t <t@example.com>|t <t@example.com>" {
				t.Errorf("%s: the commit's author and committer are %q, want the fixture's t <t@example.com>", name, got)
			}
		}
	})
}
