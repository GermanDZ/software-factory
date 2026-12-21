package sessiontest

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// runRepo is a clone of a bare origin whose main holds an adapter (sandbox
// off, no judge, no forge) with extra lines, and one pending bug for each
// id; factory claim commits, so the clone has an identity.
func runRepo(t *testing.T, extra string, ids ...string) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	plugGit(t, dir, "config", "user.name", "t")
	plugGit(t, dir, "config", "user.email", "t@example.com")
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\nmerge: self\njudges: []\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n"+extra)
	for _, id := range ids {
		plugWrite(t, filepath.Join(dir, "docs/work-items", id+".md"), "---\nid: "+id+"\ntitle: a bug\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n")
	}
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

// runFake is a fake claude whose session runs body (a shell fragment) and
// then reports a result with no session id, so one attempt runs.
func runFake(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat > /dev/null\n" + body + "\n" +
		`echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// runEnv is the environment factory run is started with: the fake first on
// PATH, a plugin, and the operator's TMPDIR and GOCACHE set to the
// directories given, the test's own left out.
func runEnv(t *testing.T, fake, tmp, cache string, extra ...string) []string {
	t.Helper()
	var env []string
	for _, kv := range plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir())) {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "TMPDIR", "GOTMPDIR", "GOCACHE", "FACTORY_GOCACHE_CAP":
			continue
		}
		env = append(env, kv)
	}
	return append(append(env, "TMPDIR="+tmp, "GOCACHE="+cache), extra...)
}

// operatorDir is an empty directory standing for the operator's TMPDIR or
// Go build cache; what a failing run leaves read-only in it is made
// writable for TempDir's own removal.
func operatorDir(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	t.Cleanup(func() { environ.RemoveAll(d) })
	return d
}

// entries are the names under dir, recursively, relative to it.
func entries(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && p != dir {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, rel)
		}
		return nil
	})
	return out
}

// fileLines are path's lines, failing the test when it does not exist.
func fileLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		out = append(out, s.Text())
	}
	return out
}

func TestRunLeavesNoTemporaries(t *testing.T) {
	t.Parallel()

	t.Run("BUG-049 AC-3: factory run whose unsandboxed session leaves a directory under its TMPDIR leaves the operator's TMPDIR as it was", func(t *testing.T) {
		t.Parallel()
		repo := runRepo(t, "", "BUG-1")
		tmp, cache := operatorDir(t), operatorDir(t)
		seen := filepath.Join(t.TempDir(), "seen")
		fake := runFake(t, `printf '%s\n' "$TMPDIR" >> '`+seen+`'; mkdir "$TMPDIR/go-build123" "$TMPDIR/TestX456" "$TMPDIR/ro" && chmod 555 "$TMPDIR/ro"`)
		if _, stderr, err := plugRun(t, bin, runEnv(t, fake, tmp, cache), "--repo", repo, "--offline", "run", "--max", "1"); err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		got := fileLines(t, seen)
		if len(got) != 1 || got[0] == tmp || !strings.HasPrefix(got[0], tmp+string(filepath.Separator)) {
			t.Errorf("the session's TMPDIR was %q, want one directory of its own under the operator's %s", got, tmp)
		}
		if left := entries(t, tmp); len(left) > 0 {
			t.Errorf("the operator's TMPDIR holds %v after the run", left)
		}
	})

	t.Run("BUG-049 AC-4: factory run whose session and gate write under $(go env GOCACHE) leaves the operator's GOCACHE as it was and removes its own", func(t *testing.T) {
		t.Parallel()
		write := func(who string) string {
			return `c=$(go env GOCACHE) && echo "$c" >> "$RUN_SEEN" && mkdir -p "$c/aa" && echo ` + who + ` > "$c/aa/` + who + `-$$"`
		}
		repo := runRepo(t, "commands:\n  gate: '"+write("gate")+"'\n", "BUG-1")
		seen := filepath.Join(t.TempDir(), "seen")
		tmp, cache := operatorDir(t), operatorDir(t)
		fake := runFake(t, write("session"))
		env := runEnv(t, fake, tmp, cache, "RUN_SEEN="+seen)
		// BUG-1 built on its branch: the run's one step is the ship, whose
		// gate runs after the session.
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "claim", "BUG-1"); err != nil {
			t.Fatalf("claim: %v\n%s", err, stderr)
		}
		wt := filepath.Join(filepath.Dir(repo), "repo-worktrees", "BUG-1")
		plugWrite(t, filepath.Join(wt, "a/one_test.go"), "# BUG-1 AC-1: fixed\n")
		plugGit(t, wt, "add", "-A")
		plugGit(t, wt, "commit", "-qm", "fix")
		plugGit(t, wt, "push", "-q", "origin", "HEAD")
		out, stderr, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "run", "--max", "1")
		got := fileLines(t, seen)
		if len(got) != 2 {
			t.Fatalf("want the session's and the gate's GOCACHE, got %q\n%s%s", got, out, stderr)
		}
		for _, c := range got {
			if c == cache {
				t.Errorf("a command wrote the operator's GOCACHE %s", cache)
			}
			if _, err := os.Stat(c); !os.IsNotExist(err) {
				t.Errorf("the run's cache %s is still there after the run (%v)", c, err)
			}
		}
		if got[0] != got[1] {
			t.Errorf("the session's cache %s and the gate's %s differ: the run has one", got[0], got[1])
		}
		if left := entries(t, cache); len(left) > 0 {
			t.Errorf("the operator's GOCACHE holds %v after the run", left)
		}
		if left := entries(t, tmp); len(left) > 0 {
			t.Errorf("the operator's TMPDIR holds %v after the run", left)
		}
	})

	t.Run("BUG-049 AC-5: with FACTORY_GOCACHE_CAP=1048576 and 2 MiB written to the cache each step, the run's cache holds at most 1 MiB when each later step starts", func(t *testing.T) {
		t.Parallel()
		repo := runRepo(t, "", "BUG-1", "BUG-2", "BUG-3")
		sizes := filepath.Join(t.TempDir(), "sizes")
		tmp, cache := operatorDir(t), operatorDir(t)
		fake := runFake(t, `c=$(go env GOCACHE) && mkdir -p "$c" && echo "$(du -sk "$c" | cut -f1) $c" >> '`+sizes+`' && dd if=/dev/zero of="$c/blob-$$" bs=1024 count=2048 2>/dev/null`)
		env := runEnv(t, fake, tmp, cache, "FACTORY_GOCACHE_CAP=1048576")
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "run", "--max", "3"); err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		got := fileLines(t, sizes)
		if len(got) < 2 {
			t.Fatalf("want at least two steps, got %q", got)
		}
		for i, l := range got {
			kb, dir, _ := strings.Cut(l, " ")
			n, err := strconv.Atoi(kb)
			if err != nil {
				t.Fatalf("size line %q: %v", l, err)
			}
			if dir == cache {
				t.Errorf("step %d's GOCACHE is the operator's %s", i+1, cache)
			}
			if n > 1024 {
				t.Errorf("step %d started with the run's cache at %d KiB, over the 1 MiB cap", i+1, n)
			}
		}
	})

	t.Run("BUG-049 AC-6: factory run removes a factory-gocache-<pid> whose pid is dead and leaves one whose pid is live", func(t *testing.T) {
		t.Parallel()
		repo := runRepo(t, "")
		tmp, cache := operatorDir(t), operatorDir(t)
		dead := exec.Command("true")
		if err := dead.Run(); err != nil {
			t.Fatal(err)
		}
		live := exec.Command("sleep", "60")
		if err := live.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = live.Process.Kill(); _ = live.Wait() })
		deadDir := filepath.Join(tmp, "factory-gocache-"+strconv.Itoa(dead.Process.Pid))
		liveDir := filepath.Join(tmp, "factory-gocache-"+strconv.Itoa(live.Process.Pid))
		other := filepath.Join(tmp, "factory-gocache-notapid")
		for _, d := range []string{deadDir, liveDir, other} {
			plugWrite(t, filepath.Join(d, "aa", "entry"), "x")
		}
		if err := os.Chmod(filepath.Join(deadDir, "aa"), 0o555); err != nil {
			t.Fatal(err)
		}
		fake := runFake(t, "")
		if _, stderr, err := plugRun(t, bin, runEnv(t, fake, tmp, cache), "--repo", repo, "--offline", "run", "--max", "1"); err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		if _, err := os.Stat(deadDir); !os.IsNotExist(err) {
			t.Errorf("the dead run's cache %s is still there (%v)", deadDir, err)
		}
		for _, d := range []string{liveDir, other} {
			if _, err := os.Stat(filepath.Join(d, "aa", "entry")); err != nil {
				t.Errorf("%s was touched: %v", d, err)
			}
		}
	})
}
