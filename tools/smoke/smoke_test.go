// Package smoke runs the real smoke.sh with the git config environment of a
// session's push lock (T-050, T-073), its push URL a repository that refuses
// every push: the smoke must still pass and that repository hold no ref.
package smoke

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestMain(m *testing.M) { os.Exit(testgit.Main(m)) }

// refusing makes a bare repository whose pre-receive hook refuses every
// push, and returns its path.
func refusing(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "refuse.git")
	gitfixture.Init(t, dir, "--bare")
	if err := os.MkdirAll(filepath.Join(dir, "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(dir, "hooks", "pre-receive")
	if err := testbin.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// refs lists the refs of a repository.
func refs(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "for-each-ref").CombinedOutput()
	if err != nil {
		t.Fatalf("git for-each-ref: %v\n%s", err, out)
	}
	return string(out)
}

// refusedHere checks that env, given to git, does send a push to the
// refusing repository: a clone pushing to its own origin under env fails.
// Without it the smoke could pass because git never read the variables.
func refusedHere(t *testing.T, env []string) {
	t.Helper()
	dir := t.TempDir()
	origin := filepath.Join(dir, "origin.git")
	run := func(env []string, args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return err
	}
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	w := filepath.Join(dir, "w")
	gitfixture.Clone(t, origin, w)
	if err := run(os.Environ(), "-C", w, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "x"); err != nil {
		t.Fatal(err)
	}
	if err := run(env, "-C", w, "push", "-q", "origin", "HEAD:main"); err == nil {
		t.Fatal("a push under the test's variables reached the clone's own origin: the variables do not redirect the push, so the smoke's pass proves nothing")
	}
}

// runSmoke runs the real tools/smoke/smoke.sh from the repository's root
// with env and returns its combined output and error.
func runSmoke(t *testing.T, env []string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", "tools/smoke/smoke.sh")
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestSmokeIgnoresGitConfigEnvironment(t *testing.T) {
	t.Parallel()
	// The pushurl is the last of two pairs, so the smoke must unset every n
	// below GIT_CONFIG_COUNT, not only the first.
	t.Run("T-073 AC-1: with GIT_CONFIG_COUNT, GIT_CONFIG_KEY_n and GIT_CONFIG_VALUE_n giving remote.origin.pushurl a path that refuses pushes, make smoke still pushes to its temporary origin and passes", func(t *testing.T) {
		smokeIgnores(t, func(refuse string) []string {
			return []string{
				"GIT_CONFIG_COUNT=2",
				"GIT_CONFIG_KEY_0=core.askPass", "GIT_CONFIG_VALUE_0=false",
				"GIT_CONFIG_KEY_1=remote.origin.pushurl", "GIT_CONFIG_VALUE_1=" + refuse,
			}
		})
	})
	t.Run("T-073 AC-2: with GIT_CONFIG_PARAMETERS giving remote.origin.pushurl a path that refuses pushes, make smoke still pushes to its temporary origin and passes", func(t *testing.T) {
		smokeIgnores(t, func(refuse string) []string {
			return []string{"GIT_CONFIG_PARAMETERS='remote.origin.pushurl'='" + refuse + "'"}
		})
	})
}

func smokeIgnores(t *testing.T, vars func(refuse string) []string) {
	t.Helper()
	refuse := refusing(t)
	env := append(os.Environ(), vars(refuse)...)
	refusedHere(t, env)
	out, err := runSmoke(t, env)
	if err != nil {
		t.Fatalf("make smoke failed under the variables: %v\n%s", err, out)
	}
	if !strings.Contains(out, "smoke: pass") {
		t.Fatalf("make smoke exited 0 without saying it passed:\n%s", out)
	}
	if r := refs(t, refuse); r != "" {
		t.Fatalf("the refusing repository received refs:\n%s", r)
	}
}
