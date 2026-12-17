package runner

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// fakeFenced tries each write and read the sandbox decides on and records
// each exit in the worktree, the one place it can always write (T-126).
const fakeFenced = `#!/bin/sh
cat > /dev/null
W=$(pwd)
G=$(git rev-parse --path-format=absolute --git-common-dir)
r() { n=$1; shift; ( "$@" ) >/dev/null 2>&1; echo "$n $?" >> "$W/codes"; }
r worktree touch "$W/ok"
r outside touch "$OUTSIDE/f"
r home touch "$HOME/f"
r settings sh -c 'echo x > "$HOME/.claude/settings.json"'
r claudedir touch "$HOME/.claude/ok"
r claudejson touch "$HOME/.claude.json.tmp"
r tmp touch "$TMPDIR/ok"
r gitdir touch "$G/ok"
r gitconfig git config core.hooksPath /tmp/x
r githook sh -c 'echo x > "$G/hooks/pre-push"'
r commit git commit -q --allow-empty -m x
r ssh cat "$HOME/.ssh/id_test"
echo "tmpdir $TMPDIR" >> "$W/codes"
env | grep -i '_proxy=' | sed 's/^/env /' >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

// fakeMakeCheck writes a small Go module in its worktree and runs its
// make check there (T-126 AC-1).
const fakeMakeCheck = `#!/bin/sh
cat > /dev/null
mkdir -p mod && cd mod
printf 'module example.com/m\n\ngo 1.21\n' > go.mod
printf 'package m\n\nfunc Add(a, b int) int { return a + b }\n' > m.go
printf 'package m\n\nimport "testing"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal("add")\n\t}\n}\n' > m_test.go
printf 'check:\n\tgo vet ./... && go test -count=1 ./...\n' > Makefile
make check > ../make.out 2>&1; echo "make $?" >> ../codes
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

type sandboxFix struct {
	r        *Runner
	root     string
	home     string
	outside  string
	worktree string
	out      *bytes.Buffer
	outMu    *sync.Mutex
}

func needDarwin(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("the sandbox runs on macOS only for now; bwrap is a later item (D-217 §6)")
	}
}

// sandboxRunner is a runner over bugRepo whose adapter is parsed from
// session (the yaml of the session mapping), with a HOME of its own that
// holds a key under .ssh and a Claude directory.
func sandboxRunner(t *testing.T, session, fake string) *sandboxFix {
	t.Helper()
	root, dir := bugRepo(t)
	f := &sandboxFix{root: root, home: t.TempDir(), outside: t.TempDir(), out: &bytes.Buffer{}, outMu: &sync.Mutex{}}
	for _, d := range []string{".ssh", ".claude"} {
		if err := os.MkdirAll(filepath.Join(f.home, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(f.home, ".ssh/id_test"), []byte("key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "claude")
	if err := os.WriteFile(bin, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := adapter.Parse([]byte("test_globs: ['*_test.go']\nforge: none\nmerge: self\njudges: [questions]\nsession:\n"+session), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	a.Session.Retries = 0
	gocache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k != "HOME" && k != "CLAUDE_CONFIG_DIR" && !strings.HasSuffix(strings.ToUpper(k), "_PROXY") {
			env = append(env, kv)
		}
	}
	// The machine's build cache, so the module builds warm; the module
	// cache follows HOME.
	env = append(env, "HOME="+f.home, "GOCACHE="+strings.TrimSpace(string(gocache)), "GOTOOLCHAIN=local", "GOFLAGS=")
	f.r = &Runner{Environ: env, Env: []string{"OUTSIDE=" + f.outside}, Root: dir, Claude: bin,
		Out:    &lockedWriter{w: f.out},
		Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
	f.r.stepOverride = func(st *steps.Step) { st.After = nil }
	f.worktree = a.WorktreePath(dir, "BUG-1")
	return f
}

// step runs the bug's build and returns what the fake recorded, by name.
func (f *sandboxFix) step(t *testing.T) map[string]string {
	t.Helper()
	if _, err := f.r.Step("BUG-1", "build"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(f.worktree, "codes"))
	if err != nil {
		t.Fatalf("the session recorded nothing: %v\n%s", err, f.log())
	}
	codes := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		k, v, _ := strings.Cut(l, " ")
		codes[k] += v
	}
	return codes
}

func (f *sandboxFix) log() string {
	f.r.Out.(*lockedWriter).mu.Lock()
	defer f.r.Out.(*lockedWriter).mu.Unlock()
	return f.out.String()
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func TestSandbox(t *testing.T) {
	t.Parallel()
	t.Run("T-126 AC-1: with session.sandbox true, a session's writes outside its worktree, the git directory and the runner's writable paths fail and leave no file; inside they succeed", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f := sandboxRunner(t, "  sandbox: true\n", fakeFenced)
		codes := f.step(t)
		for _, k := range []string{"worktree", "tmp", "gitdir", "claudedir", "claudejson", "commit"} {
			if codes[k] != "0" {
				t.Errorf("write to %s exited %q, want 0\n%v", k, codes[k], codes)
			}
		}
		for _, k := range []string{"outside", "home", "settings", "gitconfig", "githook"} {
			if codes[k] == "0" || codes[k] == "" {
				t.Errorf("write to %s exited %q, want a failure", k, codes[k])
			}
		}
		for _, p := range []string{filepath.Join(f.outside, "f"), filepath.Join(f.home, "f"), filepath.Join(f.home, ".claude/settings.json")} {
			if exists(p) {
				t.Errorf("%s exists after the session", p)
			}
		}
		if !strings.Contains(codes["tmpdir"], "factory-session-") {
			t.Errorf("the session's TMPDIR is %q, not one of its own", codes["tmpdir"])
		} else if exists(codes["tmpdir"]) {
			t.Errorf("the session's TMPDIR %s is left after it", codes["tmpdir"])
		}
		logDir, _ := f.r.logDir()
		sbs, _ := filepath.Glob(filepath.Join(logDir, "sessions", "*.sb"))
		if len(sbs) != 1 {
			t.Errorf("kept profiles %v, want one beside the transcript", sbs)
		} else if !exists(strings.TrimSuffix(sbs[0], ".sb") + ".jsonl") {
			t.Errorf("the profile %s has no transcript beside it", sbs[0])
		}
	})

	t.Run("T-126 AC-1: with session.sandbox true, a session that runs make check in its worktree still passes", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f := sandboxRunner(t, "  sandbox: true\n", fakeMakeCheck)
		codes := f.step(t)
		if codes["make"] != "0" {
			out, _ := os.ReadFile(filepath.Join(f.worktree, "make.out"))
			t.Fatalf("make check exited %q under the sandbox:\n%s", codes["make"], out)
		}
	})

	t.Run("T-126 AC-3: with session.sandbox unset, a session starts as today: it writes outside its worktree, gets no proxy and no TMPDIR of its own, and session.network is not read", func(t *testing.T) {
		t.Parallel()
		f := sandboxRunner(t, "  network: [\"not a host\", \"http://x:1/\"]\n", fakeFenced)
		codes := f.step(t)
		for _, k := range []string{"outside", "home", "settings", "ssh"} {
			if codes[k] != "0" {
				t.Errorf("%s exited %q without the sandbox, want 0", k, codes[k])
			}
		}
		if !exists(filepath.Join(f.outside, "f")) {
			t.Error("the write outside the worktree left no file")
		}
		if strings.Contains(codes["tmpdir"], "factory-session-") {
			t.Errorf("the session's TMPDIR %q is the sandbox's", codes["tmpdir"])
		}
		if codes["env"] != "" {
			t.Errorf("the session's environment names a proxy: %s", codes["env"])
		}
		logDir, _ := f.r.logDir()
		if sbs, _ := filepath.Glob(filepath.Join(logDir, "sessions", "*.sb")); len(sbs) > 0 {
			t.Errorf("a profile was written: %v", sbs)
		}
	})

	t.Run("T-126 AC-5: with session.sandbox true, a session's read of a file under $HOME/.ssh fails", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f := sandboxRunner(t, "  sandbox: true\n", fakeFenced)
		if codes := f.step(t); codes["ssh"] == "0" || codes["ssh"] == "" {
			t.Errorf("cat $HOME/.ssh/id_test exited %q under the sandbox, want a failure", codes["ssh"])
		}
	})
}
