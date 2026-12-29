package runner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
)

// A session that records its argv and environment, tries to push twice and
// commits once in its worktree, writing each exit code (T-041).
const fakeLocked = `#!/bin/sh
cat > /dev/null
printf '%s\n' "$@" > "$OUT/argv"
env > "$OUT/env"
git config --get remote.origin.pushurl > "$OUT/pushurl"
git push -q origin HEAD 2>/dev/null; echo "push-head $?" >> "$OUT/codes"
git push -q origin HEAD:main 2>/dev/null; echo "push-main $?" >> "$OUT/codes"
git commit -q --allow-empty -m x; echo "commit $?" >> "$OUT/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

func lockedRunner(t *testing.T) (r *Runner, root, out string) {
	t.Helper()
	root, dir := bugRepo(t)
	out = t.TempDir()
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeLocked), 0o755); err != nil {
		t.Fatal(err)
	}
	// the operator's credentials, in the environment the runner was given
	genv := os.Environ()
	for _, k := range environ.CredentialVars {
		genv = append(genv, k+"=secret-"+k)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
	a.Defaults()
	a.Judges = []string{"questions"}
	a.Session.Retries = 0
	a.Session.AllowedTools = []string{"Bash(git:*)", "Bash(gh:*)", "Bash(gh pr merge:*)"}
	return &Runner{Environ: genv, Env: []string{"OUT=" + out}, Root: dir, Claude: fake, AllowCommands: []string{"gh"}, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}, root, out
}

func readOut(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func checkLocked(t *testing.T, out string) {
	t.Helper()
	argv := strings.Split(strings.TrimSpace(readOut(t, filepath.Join(out, "argv"))), "\n")
	d := flagValues(argv, "--disallowedTools")
	for _, want := range []string{"Bash(git push:*)", "Bash(gh:*)", "Bash(git -c:*)"} {
		if !slices.Contains(d, want) {
			t.Errorf("--disallowedTools %v lacks %s", d, want)
		}
	}
	for _, a := range flagValues(argv, "--allowedTools") {
		if strings.HasPrefix(a, "Bash(gh") {
			t.Errorf("--allowedTools passes %s", a)
		}
	}
	for _, line := range strings.Split(readOut(t, filepath.Join(out, "env")), "\n") {
		k, _, _ := strings.Cut(line, "=")
		if slices.Contains(environ.CredentialVars, k) || strings.Contains(line, "secret-") {
			t.Errorf("the session's environment holds %s", k)
		}
	}
}

func TestASessionHoldsNoCredentials(t *testing.T) {
	t.Parallel()
	t.Run("T-041 AC-1: factory step and factory run start a session with git push and gh denied and no forge or SSH credential in its environment, though the adapter allows Bash(git:*) and the operator passes --allow-cmd gh", func(t *testing.T) {
		t.Parallel()
		r, _, out := lockedRunner(t)
		if _, err := r.Step("BUG-1", "build"); err != nil {
			t.Fatal(err)
		}
		checkLocked(t, out)

		r, _, out = lockedRunner(t)
		if _, err := r.Run(context.Background(), 1, 0); err != nil {
			t.Fatal(err)
		}
		checkLocked(t, out)
	})

	t.Run("T-041 AC-1: factory file's and factory retro's sessions hold none either", func(t *testing.T) {
		t.Parallel()
		r, _, out := lockedRunner(t)
		_, _ = r.File("an idea") // the fake files nothing; the session is what is read
		checkLocked(t, out)
		r, _, out = lockedRunner(t)
		_, _ = r.Retro(Reports{})
		checkLocked(t, out)
	})

	t.Run("T-041 AC-2: under factory step and factory run the session's pushes exit non-zero and leave every ref on origin as it was; its commit succeeds", func(t *testing.T) {
		t.Parallel()
		for _, how := range []string{"step", "run"} {
			r, root, out := lockedRunner(t)
			r.stepOverride = func(st *steps.Step) { st.After = nil }
			// Claim first, so the refs read before are the ones the session faces.
			e, _ := r.Engine()
			if err := runClaim(e); err != nil {
				t.Fatal(err)
			}
			before := remoteRefs(t, root)
			if how == "step" {
				if _, err := r.Step("BUG-1", "build"); err != nil {
					t.Fatal(err)
				}
			} else if _, err := r.Run(context.Background(), 1, 0); err != nil {
				t.Fatal(err)
			}
			codes := readOut(t, filepath.Join(out, "codes"))
			if strings.Contains(codes, "push-head 0") || strings.Contains(codes, "push-main 0") || !strings.Contains(codes, "commit 0") {
				t.Errorf("%s: exit codes %q, want both pushes non-zero and the commit zero", how, codes)
			}
			if after := remoteRefs(t, root); after != before {
				t.Errorf("%s: origin's refs moved:\n%s\nwant\n%s", how, after, before)
			}
		}
	})
}

func runClaim(e *state.Engine) error {
	return toolsRun(e, "claim", "BUG-1")
}
