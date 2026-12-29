package runner

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake walk session that records its environment and origin's push URL as
// git reads it in the stage's clone (or in $WALK_CHECKOUT, when it is set),
// pushes that repository's HEAD to walked, and writes its record (T-095).
const fakeWalkPush = `#!/bin/sh
cat > /dev/null
stage=$(pwd -P)
from=${WALK_CHECKOUT:-$stage/repo}
env > "$WALK_OUT/env"
git -C "$from" config --get remote.origin.pushurl > "$WALK_OUT/pushurl"
git -C "$from" push -q origin HEAD:refs/heads/walked 2> "$WALK_OUT/push.err"
echo $? > "$WALK_OUT/push.code"
echo walked > record.md
echo '{"session_id":"w1","total_cost_usd":0.2,"num_turns":2,"is_error":false,"result":"walked"}'
`

// walkPushRepo is walkRepo with fakeWalkPush as its session, the operator's
// credentials in the runner's environment, and a stage command that puts a
// bare origin.git and its clone repo in the stage, then runs after; its
// product data is the refs of the stage's origin once the session ended.
func walkPushRepo(t *testing.T, after string) walkFixture {
	t.Helper()
	f := walkRepo(t, "commands:\n  stage: 'cp -R \"$WALK_T/made/.\" \"$FACTORY_STAGE\" && git -C \"$FACTORY_STAGE/repo\" remote set-url origin \"$FACTORY_STAGE/origin.git\" && echo \"$FACTORY_STAGE\" > \"$WALK_T/stage\""+after+"'\n"+
		"  product_data: 'git -C \"$FACTORY_STAGE/origin.git\" for-each-ref --format=\"%(refname) %(objectname)\"'\n", "")
	made := filepath.Join(f.tmp, "made")
	gitfixture.Init(t, filepath.Join(made, "origin.git"), "--bare", "-b", "main")
	gitfixture.Clone(t, filepath.Join(made, "origin.git"), filepath.Join(made, "repo"))
	sh(t, filepath.Join(made, "repo"), "git", "commit", "-q", "--allow-empty", "-m", "staged")
	if err := testbin.WriteFile(f.r.Claude, []byte(fakeWalkPush), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, k := range environ.CredentialVars {
		f.r.Environ = append(f.r.Environ, k+"=secret-"+k)
	}
	return f
}

// walked runs the walk and returns the data file it committed.
func (f walkFixture) walked(t *testing.T) string {
	t.Helper()
	res, err := f.r.Walk("J-01", "owner")
	if err != nil {
		t.Fatal(err)
	}
	return gitText(t, filepath.Join(f.root, "o.git"), "show", "refs/heads/"+res.Branch+":"+res.Data)
}

func (f walkFixture) saw(t *testing.T, name string) string {
	t.Helper()
	return strings.TrimSpace(readOut(t, filepath.Join(f.out, name)))
}

// nowhere is the push URL of a session the runner locks.
func nowhere(t *testing.T, r *Runner) string {
	t.Helper()
	dir, err := r.logDir()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "no-push", "nowhere.git")
}

func TestWalkPushesToItsStage(t *testing.T) {
	t.Parallel()
	t.Run("T-095 AC-1: a walk's session sees origin's push URL as the stage's own origin.git, and its push from the stage's clone leaves the branch there", func(t *testing.T) {
		t.Parallel()
		f := walkPushRepo(t, "")
		refs := f.walked(t)
		if got, want := f.saw(t, "pushurl"), filepath.Join(f.read(t, "stage"), "origin.git"); got != want {
			t.Errorf("the session's push URL is %q, want %q", got, want)
		}
		if code := f.saw(t, "push.code"); code != "0" {
			t.Errorf("the push exited %s: %s", code, f.saw(t, "push.err"))
		}
		head := strings.TrimSpace(gitText(t, filepath.Join(f.tmp, "made", "repo"), "rev-parse", "HEAD"))
		if want := "refs/heads/walked " + head; !strings.Contains(refs, want) {
			t.Errorf("the stage's origin holds %q, want %q", refs, want)
		}
	})
	t.Run("T-095 AC-1: a walk started inside a locked session pushes to its stage alone", func(t *testing.T) {
		t.Parallel()
		f := walkPushRepo(t, "")
		env, err := environ.Locked(f.r.Environ, t.TempDir(), "")
		if err != nil {
			t.Fatal(err)
		}
		f.r.Environ = env
		refs := f.walked(t)
		if code := f.saw(t, "push.code"); code != "0" || !strings.Contains(refs, "refs/heads/walked ") {
			t.Errorf("the push exited %s and left %q on the stage's origin: %s", code, refs, f.saw(t, "push.err"))
		}
	})
	t.Run("T-095 AC-3: a session locked inside a walk's session pushes nowhere, its stage's origin included", func(t *testing.T) {
		t.Parallel()
		r, root, out := lockedRunner(t)
		stage := filepath.Join(t.TempDir(), "origin.git")
		gitfixture.Init(t, stage, "--bare", "-b", "main")
		env, err := environ.Locked(r.Environ, t.TempDir(), stage)
		if err != nil {
			t.Fatal(err)
		}
		r.Environ = env
		before := remoteRefs(t, root)
		_, _ = r.File("an idea") // the fake files nothing; its pushes are what is read
		if codes := readOut(t, filepath.Join(out, "codes")); strings.Contains(codes, "push-head 0") {
			t.Errorf("exit codes %q, want the push non-zero", codes)
		}
		if refs := gitText(t, stage, "for-each-ref"); refs != "" {
			t.Errorf("the walk's stage origin got %q", refs)
		}
		if after := remoteRefs(t, root); after != before {
			t.Errorf("origin's refs moved:\n%s\nwant\n%s", after, before)
		}
	})
	for name, after := range map[string]string{
		"no origin.git":                ` && rm -rf "$FACTORY_STAGE/origin.git"`,
		"an origin.git that is a file": ` && rm -rf "$FACTORY_STAGE/origin.git" && touch "$FACTORY_STAGE/origin.git"`,
	} {
		t.Run("T-095 AC-1: a stage with "+name+" keeps the walk's push URL at nothing", func(t *testing.T) {
			t.Parallel()
			f := walkPushRepo(t, after)
			f.walked(t)
			if got, want := f.saw(t, "pushurl"), nowhere(t, f.r); got != want {
				t.Errorf("the session's push URL is %q, want %q", got, want)
			}
			if f.saw(t, "push.code") == "0" {
				t.Error("the push exited 0")
			}
		})
	}
	t.Run("T-095 AC-3: a walk's push from the checkout it ran from never reaches that checkout's origin, and its session holds no credential", func(t *testing.T) {
		t.Parallel()
		f := walkPushRepo(t, "")
		f.r.Env = append(f.r.Env, "WALK_CHECKOUT="+f.dir)
		refs := f.walked(t)
		// The push ran, and landed in the stage.
		head := strings.TrimSpace(gitText(t, f.dir, "rev-parse", "HEAD"))
		if want := "refs/heads/walked " + head; !strings.Contains(refs, want) {
			t.Errorf("the stage's origin holds %q, want %q (push: %s)", refs, want, f.saw(t, "push.err"))
		}
		if err := exec.Command("git", "-C", filepath.Join(f.root, "o.git"), "rev-parse", "-q", "--verify", "refs/heads/walked").Run(); err == nil {
			t.Error("the checkout's own origin holds refs/heads/walked")
		}
		for _, line := range strings.Split(f.saw(t, "env"), "\n") {
			k, _, _ := strings.Cut(line, "=")
			if slices.Contains(environ.CredentialVars, k) || strings.Contains(line, "secret-") {
				t.Errorf("the walk's session holds %s", k)
			}
		}
	})
	t.Run("T-095 AC-3: a step's and a judge's locked session still see origin's push URL at nothing", func(t *testing.T) {
		t.Parallel()
		for _, step := range []string{"build", "judge-spec"} {
			r, _, out := lockedRunner(t)
			if _, err := r.Step("BUG-1", step); err != nil {
				t.Fatal(err)
			}
			if got, want := strings.TrimSpace(readOut(t, filepath.Join(out, "pushurl"))), nowhere(t, r); got != want {
				t.Errorf("%s: the session's push URL is %q, want %q", step, got, want)
			}
		}
	})
}
