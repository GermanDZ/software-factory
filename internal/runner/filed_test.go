package runner

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// syncBuf is the progress output a test reads after the step: the runner
// writes it from the step's goroutine and from a tool's two copiers.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// The owner judge's split of fakeSplit without its filing of T-8: T-7 is
// narrowed and answered, so the step advances in one attempt.
var splitOnly = func() string {
	start := strings.Index(fakeSplit, "git worktree add -q --no-track -b docs/T-8-file")
	end := strings.Index(fakeSplit, "git worktree remove ../T-8-filing\n") + len("git worktree remove ../T-8-filing\n")
	return fakeSplit[:start] + fakeSplit[end:]
}()

// withExtra puts sh into the fake session's script before it reports.
func withExtra(fake, sh string) string {
	i := strings.Index(fake, "echo '{\"session_id\"")
	return fake[:i] + sh + fake[i:]
}

// T-9's item file, committed in the directory the script stands in.
const t9Commit = `printf -- '---\nid: T-9\ntitle: nine\nstatus: pending\nkind: feature\npriority: low\nacceptance: ["AC-1 x"]\n---\n' > docs/work-items/T-9.md
git add -A && git commit -qm "docs(T-9): by hand"
`

// Another worktree of the clone, outside the session's, commits T-9 on
// a branch it still holds.
func otherWorktree(branch string) string {
	return "git worktree add -q --no-track -b " + branch + " ../T-9-other origin/main\ncd ../T-9-other\n" + t9Commit + "cd - > /dev/null\n"
}

// A new item on a branch made with git branch from a commit: the
// worktree that made the commit is gone, and no worktree holds the branch.
const t9Branched = `git worktree add -q --detach ../T-9-detached origin/main
cd ../T-9-detached
` + t9Commit + `sha=$(git rev-parse HEAD)
cd - > /dev/null
git worktree remove ../T-9-detached
git branch feat/T-9-y "$sha"
`

// filedStep runs the owner judge's step on splitRepo's T-7 with fake as
// the session, and returns the clone, the bare origin, the attempts' run
// log entries and the progress output.
func filedStep(t *testing.T, fake string) (dir, origin string, entries []Entry, out string) {
	t.Helper()
	root, dir, last := splitRepo(t)
	path := filepath.Join(root, "claude")
	if err := testbin.WriteFile(path, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf syncBuf
	r := &Runner{Env: []string{"FAKE_SHA=" + last}, Root: dir, Claude: path, Engine: splitEngine(dir), Out: &buf}
	_, _ = r.Step("T-7", "")
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	entries, _, err = readEnded(f)
	if err != nil || len(entries) == 0 {
		t.Fatalf("run log: %v", err)
	}
	return dir, filepath.Join(root, "o.git"), entries, buf.String()
}

// onOrigin reports whether the bare origin has the branch.
func onOrigin(origin, branch string) bool {
	return exec.Command("git", "--git-dir", origin, "rev-parse", "-q", "--verify", "refs/heads/"+branch).Run() == nil
}

func allToolNames(entries []Entry) string {
	var names []string
	for _, e := range entries {
		for _, run := range e.Tools {
			names = append(names, run.Name)
		}
	}
	return strings.Join(names, " ")
}

// noToolFor fails when the progress output names a tool run for id.
func noToolFor(t *testing.T, out, id string) {
	t.Helper()
	if strings.Contains(out, id+": tool ") {
		t.Errorf("the runner ran a tool for %s:\n%s", id, out)
	}
}

func TestPushFiledOnlyTheSessionsFilings(t *testing.T) {
	t.Parallel()
	t.Run("BUG-020 AC-1: an item another worktree commits on chore/T-9-x while the session runs is not pushed nor given a tool run", func(t *testing.T) {
		t.Parallel()
		dir, origin, entries, out := filedStep(t, withExtra(splitOnly, otherWorktree("chore/T-9-x")))
		if !strings.Contains(gitText(t, dir, "branch", "--list", "chore/T-9-x"), "chore/T-9-x") {
			t.Fatal("the fake left no local chore/T-9-x")
		}
		if onOrigin(origin, "chore/T-9-x") {
			t.Error("origin has chore/T-9-x: the runner pushed another worktree's branch")
		}
		if got := allToolNames(entries); got != "push open-pr" {
			t.Errorf("tool runs %q, want the after list's push open-pr alone", got)
		}
		noToolFor(t, out, "T-9")
	})

	t.Run("BUG-020 AC-2: the session's T-8 filing on docs/T-8-file is pushed and given open-pr, another worktree's T-9 on chore/T-9-x is not", func(t *testing.T) {
		t.Parallel()
		_, origin, entries, out := filedStep(t, withExtra(fakeSplit, otherWorktree("chore/T-9-x")))
		if !onOrigin(origin, "docs/T-8-file") {
			t.Error("origin lacks docs/T-8-file: the session's filing was not pushed")
		}
		if onOrigin(origin, "chore/T-9-x") {
			t.Error("origin has chore/T-9-x: the runner pushed another worktree's branch")
		}
		if got := allToolNames(entries); got != "push open-pr push open-pr" {
			t.Errorf("tool runs %q, want the after list's push open-pr, then T-8's", got)
		}
		for _, want := range []string{"T-8: tool push ok", "T-8: tool open-pr ok"} {
			if !strings.Contains(out, want) {
				t.Errorf("the progress output lacks %q:\n%s", want, out)
			}
		}
		noToolFor(t, out, "T-9")
	})

	t.Run("BUG-020 AC-3: an item on a branch no worktree holds and not named docs/T-9-file is not pushed nor given a tool run", func(t *testing.T) {
		t.Parallel()
		dir, origin, entries, out := filedStep(t, withExtra(splitOnly, t9Branched))
		if !strings.Contains(gitText(t, dir, "branch", "--list", "feat/T-9-y"), "feat/T-9-y") {
			t.Fatal("the fake left no local feat/T-9-y")
		}
		if onOrigin(origin, "feat/T-9-y") {
			t.Error("origin has feat/T-9-y: the runner pushed a branch made by hand")
		}
		if got := allToolNames(entries); got != "push open-pr" {
			t.Errorf("tool runs %q, want the after list's push open-pr alone", got)
		}
		noToolFor(t, out, "T-9")
	})

	t.Run("BUG-020 AC-5: an item another worktree commits on docs/T-9-file and still holds is not pushed nor given a tool run", func(t *testing.T) {
		t.Parallel()
		dir, origin, entries, out := filedStep(t, withExtra(splitOnly, otherWorktree("docs/T-9-file")))
		if !strings.Contains(gitText(t, dir, "worktree", "list", "--porcelain"), "branch refs/heads/docs/T-9-file") {
			t.Fatal("no worktree holds docs/T-9-file")
		}
		if onOrigin(origin, "docs/T-9-file") {
			t.Error("origin has docs/T-9-file: the runner pushed a filing branch another worktree still holds")
		}
		if got := allToolNames(entries); got != "push open-pr" {
			t.Errorf("tool runs %q, want the after list's push open-pr alone", got)
		}
		noToolFor(t, out, "T-9")
	})

	t.Run("BUG-020 AC-6: a new item T-8 the session commits on the item's own branch gets no runs of its own and reaches origin through the after list's push", func(t *testing.T) {
		t.Parallel()
		own := withExtra(splitOnly, "printf -- '---\\nid: T-8\\ntitle: eight\\nstatus: pending\\nkind: feature\\npriority: low\\nacceptance: [\"AC-1 x\"]\\n---\\n' > docs/work-items/T-8.md\ngit add -A && git commit -qm \"docs(T-8): on T-7's branch\"\n")
		_, origin, entries, out := filedStep(t, own)
		if got := allToolNames(entries); got != "push open-pr" {
			t.Errorf("tool runs %q, want the after list's push open-pr alone", got)
		}
		noToolFor(t, out, "T-8")
		if err := exec.Command("git", "--git-dir", origin, "cat-file", "-e", "refs/heads/feat/T-7-x:docs/work-items/T-8.md").Run(); err != nil {
			t.Errorf("origin's feat/T-7-x lacks docs/work-items/T-8.md: %v", err)
		}
	})
}

func TestPushFiledAfterAFilingWorktreeDeletedByHand(t *testing.T) {
	t.Parallel()
	// git worktree list still names a worktree whose directory is gone,
	// marked prunable: it holds nothing, so the filing is pushed.
	rmrf := strings.Replace(fakeSplit, "git worktree remove ../T-8-filing\n", "rm -rf ../T-8-filing\n", 1)
	dir, origin, entries, _ := filedStep(t, rmrf)
	if !strings.Contains(gitText(t, dir, "worktree", "list", "--porcelain"), "prunable") {
		t.Fatal("git lists no prunable worktree")
	}
	if !onOrigin(origin, "docs/T-8-file") {
		t.Error("origin lacks docs/T-8-file: a filing whose worktree was deleted by hand was not pushed")
	}
	if got := allToolNames(entries); got != "push open-pr push open-pr" {
		t.Errorf("tool runs %q, want the after list's push open-pr, then T-8's", got)
	}
}
