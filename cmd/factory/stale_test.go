package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// staleAdapter is cliAdapter with the default forge (github), so the
// engine asks gh for the claiming branch's pull request.
var staleAdapter = strings.Replace(cliAdapter, "forge: none\n", "", 1)

// staleRun runs the binary on dir with cfg, the fake gh and claude in fake
// first on PATH, and returns stdout and stderr; it fails the test on a
// non-zero exit.
func staleRun(t *testing.T, env []string, dir, cfg string, args ...string) (string, string) {
	t.Helper()
	out, errs, err := staleTry(t, env, dir, cfg, args...)
	if err != nil {
		t.Fatalf("factory %v: %v\n%s%s", args, err, out, errs)
	}
	return out, errs
}

// staleTry is staleRun for a command that may exit non-zero.
func staleTry(t *testing.T, env []string, dir, cfg string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--repo", dir, "--config", cfg}, args...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = env
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func TestStaleBranchOnTheBinary(t *testing.T) {
	t.Run("BUG-015 AC-1: factory status reads an item the base closed done, with the stale branch noted; next offers nothing and run starts no session", func(t *testing.T) {
		// T-1 is claimed by cliClaim, pushed before the base sets it done;
		// T-2 is done, so nothing else is work.
		dir, _ := cliRepo(t, map[string]string{"docs/work-items/T-2.md": item("T-2", "done")})
		write(t, dir, "docs/work-items/T-1.md", item("T-1", "done"))
		sh(t, dir, "git", "commit", "-qam", "T-1 done")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		write(t, filepath.Dir(cfg), "factory.yml", staleAdapter)

		fake, argsFile := plugFake(t)
		toolsWrite(t, fake, "gh", noPRFakeGH, 0o755)
		ghLog := filepath.Join(t.TempDir(), "gh.log")
		env := plugEnv(t.TempDir(), fake, "GH_LOG="+ghLog, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))

		out, _ := staleRun(t, env, dir, cfg, "status", "--all")
		row := doneRow(out)
		for _, want := range []string{"done", "stale branch " + cliClaim, "behind origin/main"} {
			if !strings.Contains(row, want) {
				t.Errorf("T-1's row lacks %q:\n%s", want, out)
			}
		}
		if strings.Contains(row, "pull request was not checked") {
			t.Errorf("the forge answered, yet the note says it was not checked:\n%s", row)
		}
		if log := shipRead(t, ghLog); !strings.Contains(log, "pr list") {
			t.Errorf("the forge was not asked for the branch's pull request:\n%s", log)
		}
		js, _ := staleRun(t, env, dir, cfg, "--json", "status", "--all")
		got := states(t, js)["T-1"]
		if got.State != "done" || got.Next != "" || !strings.Contains(strings.Join(got.Notes, "\n"), "stale branch "+cliClaim) {
			t.Errorf("status --json: T-1 %+v\n%s", got, js)
		}
		if js, _ := staleRun(t, env, dir, cfg, "--json", "status"); strings.Contains(js, `"T-1"`) {
			t.Errorf("status lists T-1 in flight:\n%s", js)
		}
		if next, errs, _ := staleTry(t, env, dir, cfg, "next"); strings.Contains(next+errs, "T-1") || !strings.Contains(errs, "no item or decision is ready") {
			t.Errorf("next offers T-1:\n%s%s", next, errs)
		}
		_, errs, _ := staleTry(t, env, dir, cfg, "run", "--max", "1")
		if args := plugArgs(t, argsFile); args != nil {
			t.Errorf("run started a session: %q\n%s", args, errs)
		}
	})

	t.Run("BUG-015 AC-4: with forge none, factory status and next read the stale branch's item as the base's done", func(t *testing.T) {
		dir, cfg := cliRepo(t, nil)
		write(t, dir, "docs/work-items/T-1.md", item("T-1", "done"))
		sh(t, dir, "git", "commit", "-qam", "T-1 done")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		got := states(t, cliOK(t, dir, cfg, "--json", "status", "--all"))["T-1"]
		if got.State != "done" || !strings.Contains(strings.Join(got.Notes, "\n"), "stale branch "+cliClaim) || strings.Contains(strings.Join(got.Notes, "\n"), "not checked") {
			t.Errorf("forge none: T-1 %+v", got)
		}
		if next, errs, _ := cliRun(t, dir, cfg, "--json", "next"); strings.Contains(next+errs, "T-1") {
			t.Errorf("next offers T-1:\n%s%s", next, errs)
		}
	})
}
