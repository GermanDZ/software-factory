package sessiontest

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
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
	if err := testbin.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// runEnv is the environment factory run is started with: the fake first on
// PATH, a plugin, and the operator's TMPDIR and GOCACHE set to the
// directories given, the test's own left out, its staticcheck cache too.
func runEnv(t *testing.T, fake, tmp, cache string, extra ...string) []string {
	t.Helper()
	var env []string
	for _, kv := range plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir())) {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "TMPDIR", "GOTMPDIR", "GOCACHE", "STATICCHECK_CACHE", "XDG_CACHE_HOME", "FACTORY_GOCACHE_CAP":
			continue
		}
		env = append(env, kv)
	}
	return append(append(env, "TMPDIR="+tmp, "GOCACHE="+cache), extra...)
}

// buildBug claims id and pushes a test that names its criterion, so a
// run's one step is the ship, whose gate runs after the session.
func buildBug(t *testing.T, repo string, env []string, id string) {
	t.Helper()
	if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "claim", id); err != nil {
		t.Fatalf("claim: %v\n%s", err, stderr)
	}
	wt := filepath.Join(filepath.Dir(repo), "repo-worktrees", id)
	plugWrite(t, filepath.Join(wt, "a/one_test.go"), "# "+id+" AC-1: fixed\n")
	plugGit(t, wt, "add", "-A")
	plugGit(t, wt, "commit", "-qm", "fix")
	plugGit(t, wt, "push", "-q", "origin", "HEAD")
}

// userCacheDir is os.UserCacheDir for a home of the test's own, with no
// XDG_CACHE_HOME: a shell's "$HOME" gives the path a command would use.
func userCacheDir(home string) string {
	if runtime.GOOS == "darwin" {
		return home + "/Library/Caches"
	}
	return home + "/.cache"
}

// staticcheckDir is shell that names the directory staticcheck keeps its
// cache in, as honnef.co/go/tools' lintcmd/cache.DefaultDir finds it.
func staticcheckDir() string {
	return `"${STATICCHECK_CACHE:-` + userCacheDir("$HOME") + `/staticcheck}"`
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
		buildBug(t, repo, env, "BUG-1")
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

	t.Run("BUG-055 AC-4: factory run removes a factory-gocache-<pid> last modified an hour before the live process with that pid started, and leaves one modified after", func(t *testing.T) {
		t.Parallel()
		repo := runRepo(t, "")
		tmp, cache := operatorDir(t), operatorDir(t)
		// Each directory's pid is a process started now, standing for one
		// that took a killed run's pid (reused) or a live run (kept).
		dirOf := func(modified time.Duration) string {
			live := exec.Command("sleep", "300")
			if err := live.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = live.Process.Kill(); _ = live.Wait() })
			d := filepath.Join(tmp, "factory-gocache-"+strconv.Itoa(live.Process.Pid))
			plugWrite(t, filepath.Join(d, "aa", "entry"), "x")
			at := time.Now().Add(modified)
			if err := os.Chtimes(d, at, at); err != nil {
				t.Fatal(err)
			}
			return d
		}
		reused, kept := dirOf(-time.Hour), dirOf(0)
		fake := runFake(t, "")
		if _, stderr, err := plugRun(t, bin, runEnv(t, fake, tmp, cache), "--repo", repo, "--offline", "run", "--max", "1"); err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		if _, err := os.Stat(reused); !os.IsNotExist(err) {
			t.Errorf("%s, a killed run's cache whose pid another process took, is still there (%v)", reused, err)
		}
		if _, err := os.Stat(filepath.Join(kept, "aa", "entry")); err != nil {
			t.Errorf("%s, a live run's cache, was touched: %v", kept, err)
		}
	})
}

func TestRunStaticcheckCache(t *testing.T) {
	t.Parallel()

	for _, named := range []bool{true, false} {
		how := "started with none and a HOME of the test's own"
		if named {
			how = "started with STATICCHECK_CACHE naming a directory"
		}
		t.Run("BUG-054 AC-1: factory run "+how+", whose session and gate write where staticcheck keeps its cache, leaves the operator's as it was and removes its own", func(t *testing.T) {
			t.Parallel()
			write := func(who string) string {
				return `c=` + staticcheckDir() + ` && echo "$c" >> "$RUN_SEEN" && mkdir -p "$c/aa" && echo ` + who + ` > "$c/aa/` + who + `-$$"`
			}
			repo := runRepo(t, "commands:\n  gate: '"+write("gate")+"'\n", "BUG-1")
			seen := filepath.Join(t.TempDir(), "seen")
			tmp, cache, home := operatorDir(t), operatorDir(t), operatorDir(t)
			extra := []string{"RUN_SEEN=" + seen, "HOME=" + home}
			operators := filepath.Join(userCacheDir(home), "staticcheck")
			if named {
				operators = operatorDir(t)
				extra = append(extra, "STATICCHECK_CACHE="+operators)
			}
			// The operator's own entry, which the run leaves alone.
			plugWrite(t, filepath.Join(operators, "00", "theirs"), "x")
			before := entries(t, operators)
			env := runEnv(t, runFake(t, write("session")), tmp, cache, extra...)
			buildBug(t, repo, env, "BUG-1")
			out, stderr, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "run", "--max", "1")
			got := fileLines(t, seen)
			if len(got) != 2 {
				t.Fatalf("want the session's and the gate's staticcheck cache, got %q\n%s%s", got, out, stderr)
			}
			for _, c := range got {
				if c == operators {
					t.Errorf("a command wrote the operator's staticcheck cache %s", operators)
				}
				if _, err := os.Stat(c); !os.IsNotExist(err) {
					t.Errorf("the staticcheck cache %s is still there after the run (%v)", c, err)
				}
			}
			if after := entries(t, operators); !slices.Equal(after, before) {
				t.Errorf("the operator's staticcheck cache holds %v after the run, want %v", after, before)
			}
			if left := entries(t, tmp); len(left) > 0 {
				t.Errorf("the operator's TMPDIR holds %v after the run", left)
			}
		})
	}

	t.Run("BUG-054 AC-2: with FACTORY_GOCACHE_CAP=1048576 and 600 KiB written to the Go cache and to staticcheck's each step, the two together hold at most 1 MiB when each later step starts", func(t *testing.T) {
		t.Parallel()
		repo := runRepo(t, "", "BUG-1", "BUG-2", "BUG-3")
		sizes := filepath.Join(t.TempDir(), "sizes")
		tmp, cache, static := operatorDir(t), operatorDir(t), operatorDir(t)
		// held is the bytes of every file under the two, each counted once
		// when one directory is inside the other.
		fake := runFake(t, `g=$(go env GOCACHE); s=`+staticcheckDir()+`
held() { find "$g" "$s" -type f 2>/dev/null | sort -u | while read -r f; do wc -c < "$f"; done | awk '{n += $1} END {print n + 0}'; }
mkdir -p "$g" "$s"
start=$(held)
dd if=/dev/zero of="$g/blob-$$" bs=1024 count=600 2>/dev/null
dd if=/dev/zero of="$s/blob-$$" bs=1024 count=600 2>/dev/null
echo "$start $(held)" >> '`+sizes+`'`)
		env := runEnv(t, fake, tmp, cache, "FACTORY_GOCACHE_CAP=1048576", "STATICCHECK_CACHE="+static)
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "run", "--max", "3"); err != nil {
			t.Fatalf("factory run: %v\n%s", err, stderr)
		}
		got := fileLines(t, sizes)
		if len(got) != 3 {
			t.Fatalf("want three steps, got %q", got)
		}
		for i, l := range got {
			var start, end int
			if _, err := fmt.Sscan(l, &start, &end); err != nil {
				t.Fatalf("size line %q: %v", l, err)
			}
			if start > 1<<20 {
				t.Errorf("step %d started with the two caches at %d bytes, over the 1 MiB cap", i+1, start)
			}
			if end < 2*600<<10 {
				t.Errorf("step %d left %d bytes in the two caches, want the 1200 KiB it wrote", i+1, end)
			}
		}
	})
}
