package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testgit"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// nextIDEnv is the test's environment without the variables an outer make
// passes down, so `make test` cannot change what the inner make does, and
// without any GIT_* variable or system and global git config, so a hook's
// GIT_DIR or the user's ~/.gitconfig (hooksPath, clone.defaultRemoteName)
// cannot reach the fixture.
func nextIDEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch {
		case strings.HasPrefix(name, "GIT_"):
			continue
		case name == "MAKEFLAGS", name == "MFLAGS", name == "MAKELEVEL", name == "MAKEOVERRIDES", name == "P":
			continue
		}
		env = append(env, kv)
	}
	return append(env, testgit.Env()...)
}

// nextIDGit runs git in dir and fails the test on error.
func nextIDGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = nextIDEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// nextIDCommit writes each file (path relative to dir) and commits them.
func nextIDCommit(t *testing.T, dir string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# "+f+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	nextIDGit(t, dir, append([]string{"add", "--"}, files...)...)
	nextIDGit(t, dir, "commit", "-q", "-m", "add "+strings.Join(files, " "))
}

// nextIDUser sets the fixture's own identity; nextIDEnv shuts out the global one.
func nextIDUser(t *testing.T, dir string) {
	t.Helper()
	nextIDGit(t, dir, "config", "user.name", "next-id test")
	nextIDGit(t, dir, "config", "user.email", "next-id@example.invalid")
	nextIDGit(t, dir, "config", "commit.gpgsign", "false")
}

// nextIDRepo builds a bare origin whose main holds D-008 and BUG-002, and
// whose branch fix/other-work (a name with no id in it) also holds D-009 and
// BUG-003. It returns a fresh clone of origin, on main, that has never had
// fix/other-work checked out: the other branch exists there only as
// refs/remotes/origin/fix/other-work.
func nextIDRepo(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	origin := filepath.Join(tmp, "origin.git")
	seed := filepath.Join(tmp, "seed")
	clone := filepath.Join(tmp, "clone")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Init(t, seed, "-b", "main")
	nextIDUser(t, seed)
	nextIDCommit(t, seed, "docs/decisions/D-008.md", "docs/work-items/BUG-002.md")
	nextIDGit(t, seed, "remote", "add", "origin", origin)
	nextIDGit(t, seed, "push", "-q", "origin", "main")
	nextIDGit(t, seed, "checkout", "-q", "-b", "fix/other-work")
	nextIDCommit(t, seed, "docs/decisions/D-009.md", "docs/work-items/BUG-003.md")
	nextIDGit(t, seed, "push", "-q", "origin", "fix/other-work")
	gitfixture.Clone(t, origin, clone)
	nextIDUser(t, clone)
	return clone
}

// nextID runs this repository's real `make next-id P=<prefix>` with dir as
// the checkout and returns what it printed.
func nextID(t *testing.T, dir, prefix string) string {
	t.Helper()
	makefile, err := filepath.Abs(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("make", "-s", "-f", makefile, "next-id", "P="+prefix)
	cmd.Dir = dir
	cmd.Env = nextIDEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make next-id P=%s: %v\n%s", prefix, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestNextIDReadsWhatBranchesHold(t *testing.T) {
	t.Parallel()
	clone := nextIDRepo(t)

	t.Run("BUG-004 AC-1: a decision committed only on another pushed branch is not handed out again", func(t *testing.T) {
		if got := nextID(t, clone, "D"); got != "D-010" {
			t.Errorf("make next-id P=D = %q, want D-010 (fix/other-work holds D-009)", got)
		}
	})

	t.Run("BUG-004 AC-2: an item filed only on a pushed branch not named for it is not handed out again", func(t *testing.T) {
		if got := nextID(t, clone, "BUG"); got != "BUG-004" {
			t.Errorf("make next-id P=BUG = %q, want BUG-004 (fix/other-work holds BUG-003)", got)
		}
	})

	t.Run("the checkout's own files and branch names still count", func(t *testing.T) {
		dir := nextIDRepo(t)
		nextIDGit(t, dir, "checkout", "-q", "-b", "feat/T-041-local-only")
		nextIDCommit(t, dir, "docs/decisions/D-020.md")
		if got := nextID(t, dir, "D"); got != "D-021" {
			t.Errorf("make next-id P=D = %q, want D-021 (the checkout holds D-020)", got)
		}
		if got := nextID(t, dir, "T"); got != "T-042" {
			t.Errorf("make next-id P=T = %q, want T-042 (a local branch is named T-041)", got)
		}
	})

	t.Run("a prefix no file or branch uses starts at 001", func(t *testing.T) {
		if got := nextID(t, clone, "T"); got != "T-001" {
			t.Errorf("make next-id P=T = %q, want T-001", got)
		}
	})
}
