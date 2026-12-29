package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// This file is one of the two places that point GIT_CONFIG_GLOBAL at a
// config of their own on purpose (T-068 AC-3 names it): a hostile one, to
// prove the packages' tests no longer read the operator's.

func TestOperatorConfigStaysOut(t *testing.T) {
	t.Parallel()
	t.Run("T-068 AC-2: the fixture tests of internal/state and internal/runner pass with a global git config that signs with a failing program and runs a pre-commit hook that exits 1", func(t *testing.T) {
		dir := t.TempDir()
		hooks := filepath.Join(dir, "hooks")
		if err := os.Mkdir(hooks, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := testbin.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\necho hostile pre-commit >&2\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		cfg := filepath.Join(dir, "gitconfig")
		if err := os.WriteFile(cfg, []byte("[commit]\n\tgpgsign = true\n[gpg]\n\tprogram = false\n[core]\n\thooksPath = "+hooks+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// The process's own git isolation is dropped, so the inner go test
		// sees only the hostile config, as an operator's shell would give it.
		var env []string
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "GIT_") {
				env = append(env, kv)
			}
		}
		env = append(env, "GIT_CONFIG_GLOBAL="+cfg)
		// The config is hostile: a commit under it alone fails.
		probe := filepath.Join(dir, "probe")
		gitfixture.Init(t, probe)
		for _, args := range [][]string{{"-C", probe, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "x"}} {
			cmd := exec.Command("git", args...)
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if args[0] == "init" && err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			if args[0] != "init" && err == nil {
				t.Fatal("a commit under the hostile config succeeded: it proves nothing")
			}
		}
		for _, pkg := range []string{"./internal/state", "./internal/runner"} {
			cmd := exec.Command("go", "test", "-count=1", "-run", "^TestFixturesCopyOneBase$", pkg)
			cmd.Dir = root
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil || !regexp.MustCompile(`(?m)^ok\s+`+regexp.QuoteMeta(module+strings.TrimPrefix(pkg, "."))+`\s`).Match(out) {
				t.Errorf("go test %s under the hostile global config: %v\n%s", pkg, err, out)
			}
		}
	})
}
