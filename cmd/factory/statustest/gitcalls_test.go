package statustest

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// T-062: the engine batches its git reads. gcBaseline holds how many git
// processes factory status and factory next started on gcRepo at
// origin/main 6937635f03dae62baf40839bdeed89396d5c57b1, before the change;
// testdata/gitcalls/*.golden holds what that sha's binary printed there.
// Regenerate the golden files (only with that sha's code) with
// go test ./cmd/factory/statustest -run TestGitCalls -update-gitcalls.
var gcBaseline = map[string]int{
	"status": 46,
	"next":   28,
}

var updateGitCalls = flag.Bool("update-gitcalls", false, "rewrite testdata/gitcalls/*.golden from the binary under test")

// gcDate pins every commit's dates, so the fixture's shas, and any output
// that names one, are the same on each run.
var gcDate = []string{"GIT_AUTHOR_DATE=2026-11-01T12:00:00Z", "GIT_COMMITTER_DATE=2026-11-01T12:00:00Z"}

// gcRepo is a fixture made from scratch with pinned dates: a bare origin
// whose main holds the adapter, items of every early state, a plan and a
// proposed decision; a pushed branch claiming T-4 with a test naming its
// AC-1; and a worktree on an unpushed branch claiming T-5.
func gcRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), gcDate...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	origin, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Init(t, dir, "-b", "main")
	run(dir, "remote", "add", "origin", origin)
	feature := func(id, status, extra string) string {
		return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: feature\npriority: medium\nmilestone: M1\n" + extra + "acceptance:\n  - \"AC-1 something\"\n  - \"AC-2 something else\"\n---\n\n# " + id + "\n"
	}
	files := map[string]string{
		".claude/factory.yml":           "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\n",
		"docs/work-items/T-1.md":        feature("T-1", "pending", ""),
		"docs/work-items/T-1/plan.md":   "# T-1 plan\n\n## Stage 1\n\nAC-1, AC-2.\n",
		"docs/work-items/T-2.md":        feature("T-2", "pending", "depends_on: [T-1]\n"),
		"docs/work-items/T-3.md":        feature("T-3", "done", ""),
		"docs/work-items/T-4.md":        feature("T-4", "pending", ""),
		"docs/work-items/T-5.md":        feature("T-5", "pending", ""),
		"docs/work-items/BUG-1.md":      "---\nid: BUG-1\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n",
		"docs/decisions/D-001.md":       "# D-001 — a call\n\n**status**: proposed\n\n**Decision**: x.\n",
		"src/thing.go":                  "package src\n",
		"src/thing_test.go":             "package src\n",
		"docs/work-items/_TEMPLATE.md":  "---\nid: T-0\n---\n",
		"docs/work-items/T-3/notes.txt": "done\n",
	}
	for p, body := range files {
		write(t, dir, p, body)
	}
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "init")
	run(dir, "push", "-q", "origin", "main")
	run(dir, "fetch", "-q", "origin")
	run(dir, "remote", "set-head", "origin", "main")

	// T-4: claimed and built on a pushed branch.
	run(dir, "switch", "-q", "-c", "feat/T-4-thing")
	write(t, dir, "docs/work-items/T-4.md", feature("T-4", "in-progress", ""))
	run(dir, "commit", "-qam", "docs(T-4): claim")
	write(t, dir, "src/four_test.go", "package src\n\nfunc TestFour(t *testing.T) {\n\tt.Run(\"T-4 AC-1: it works\", nil)\n}\n")
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "feat(T-4): AC-1")
	run(dir, "push", "-q", "-u", "origin", "feat/T-4-thing")
	run(dir, "switch", "-q", "main")

	// T-5: claimed in a worktree on a branch not pushed.
	wt := filepath.Join(root, "wt-T-5")
	run(dir, "worktree", "add", "-q", "--no-track", "-b", "feat/T-5-other", wt, "origin/main")
	write(t, wt, "docs/work-items/T-5.md", feature("T-5", "in-progress", ""))
	run(wt, "commit", "-qam", "docs(T-5): claim")
	return dir
}

// gcRun runs the binary on dir with a git first on PATH that logs each
// call, and returns stdout and the number of git processes it started.
func gcRun(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	r := gcExec(t, dir, args...)
	if r.err != nil {
		t.Fatalf("factory %v: %v\n%s", args, r.err, r.stderr)
	}
	calls := len(r.calls)
	t.Logf("factory %v: %d git processes:\n%s", args, calls, strings.Join(r.calls, "\n"))
	return r.stdout, calls
}

// gcResult is one run of the binary under gcExec: what it printed, how it
// ended, and the arguments of each git process it started, one per entry.
type gcResult struct {
	stdout, stderr string
	err            error
	calls          []string
}

// gcExec runs the binary on dir, offline, with a git first on PATH that
// logs each call's arguments.
func gcExec(t *testing.T, dir string, args ...string) gcResult {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	wrap := t.TempDir()
	log := filepath.Join(wrap, "git.log")
	write(t, wrap, "git", "#!/bin/sh\necho \"$*\" >> '"+log+"'\nexec '"+real+"' \"$@\"\n")
	if err := os.Chmod(filepath.Join(wrap, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, append([]string{"--repo", dir, "--offline"}, args...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "PATH="+wrap+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	r := gcResult{err: cmd.Run()}
	r.stdout, r.stderr = out.String(), errb.String()
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("no git call logged: %v; factory %v: %v\n%s", err, args, r.err, r.stderr)
	}
	r.calls = strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	return r
}

func TestGitCalls(t *testing.T) {
	t.Parallel()
	dir := gcRepo(t)
	for _, c := range []struct {
		name string
		args []string
	}{
		{"status", []string{"status"}},
		{"next", []string{"next"}},
	} {
		t.Run("T-062 AC-1: factory "+c.name+" --offline starts at most half the git processes it started at origin/main and prints what it printed there", func(t *testing.T) {
			out, calls := gcRun(t, dir, c.args...)
			golden := filepath.Join("testdata", "gitcalls", c.name+".golden")
			if *updateGitCalls {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(withoutLeftOut(out)), 0o644); err != nil {
					t.Fatal(err)
				}
				t.Logf("baseline for %s: %d git processes", c.name, calls)
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if withoutLeftOut(out) != string(want) {
				t.Errorf("output differs from %s:\ngot:\n%s\nwant:\n%s", golden, out, want)
			}
			if max := gcBaseline[c.name] / 2; calls > max {
				t.Errorf("%d git processes, want at most %d (half of %d at origin/main)", calls, max, gcBaseline[c.name])
			}
		})
	}
}

// withoutLeftOut is status's output without the left-out line T-102 added
// under the table (and the blank line before it), so it compares with what
// the binary printed before T-102; leftout_test.go tests the line itself.
func withoutLeftOut(out string) string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if n := len(lines); n >= 2 && lines[n-2] == "" && strings.HasPrefix(lines[n-1], "left out: ") {
		return strings.Join(lines[:n-2], "\n") + "\n"
	}
	return out
}

// t086Baseline holds how many git processes factory status and factory
// next started on gcRepo at 9d4a66f, measured with gcExec (T-086). T-062's
// gcBaseline above keeps what it held.
var t086Baseline = map[string]int{
	"status": 17,
	"next":   10,
}

func TestGitStartsHalved(t *testing.T) {
	t.Parallel()
	dir := gcRepo(t)
	for _, name := range []string{"status", "next"} {
		t.Run("T-086 AC-1: factory "+name+" starts at most half the git processes it started at 9d4a66f on the same fixture", func(t *testing.T) {
			r := gcExec(t, dir, name)
			if r.err != nil {
				t.Fatalf("factory %s: %v\n%s", name, r.err, r.stderr)
			}
			n, was := len(r.calls), t086Baseline[name]
			t.Logf("factory %s: %d git processes (%d at 9d4a66f):\n%s", name, n, was, strings.Join(r.calls, "\n"))
			if n > was/2 {
				t.Errorf("factory %s: %d git processes, want at most %d (half of %d at 9d4a66f)", name, n, was/2, was)
			}
			want, err := os.ReadFile(filepath.Join("testdata", "gitcalls", name+".golden"))
			if err != nil {
				t.Fatal(err)
			}
			if withoutLeftOut(r.stdout) != string(want) {
				t.Errorf("factory %s printed:\n%s\nwant what it printed before:\n%s", name, r.stdout, want)
			}
		})
	}
}
