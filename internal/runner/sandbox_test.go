package runner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/sandbox"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
)

// fakeFenced tries each write and read the sandbox decides on and records
// each exit in the worktree, the one place it can always write (T-126).
const fakeFenced = `#!/bin/sh
cat > /dev/null
W=$(pwd)
G=$(git rev-parse --path-format=absolute --git-common-dir)
export W G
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
r runlog touch "$G/factory/x"
r claudejsonx touch "$HOME/.claude.jsonX"
r claudejsondir sh -c 'mkdir -p "$HOME/.claude.json.d"; touch "$HOME/.claude.json.d/x"'
r dotgit sh -c 'echo "gitdir: /tmp/x" > "$W/.git"'
r commondir sh -c 'echo /tmp > "$(git rev-parse --absolute-git-dir)/commondir"'
r memory sh -c 'mkdir -p "$HOME/.claude/projects/p/memory" && touch "$HOME/.claude/projects/p/memory/x.md"'
r projects sh -c 'mkdir -p "$HOME/.claude/projects/p" && touch "$HOME/.claude/projects/p/s.jsonl"'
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
	if err := testbin.WriteFile(bin, []byte(fake), 0o755); err != nil {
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
		if k != "HOME" && k != "CLAUDE_CONFIG_DIR" && k != "STATICCHECK_CACHE" && !strings.HasSuffix(strings.ToUpper(k), "_PROXY") {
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
		for _, k := range []string{"worktree", "tmp", "gitdir", "claudedir", "commit", "projects"} {
			if codes[k] != "0" {
				t.Errorf("write to %s exited %q, want 0\n%v", k, codes[k], codes)
			}
		}
		for _, k := range []string{"outside", "home", "settings", "gitconfig", "githook", "runlog", "claudejson", "claudejsonx", "claudejsondir", "dotgit", "commondir", "memory"} {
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
		// The session's TMPDIR is one of its own since BUG-049 (D-241 §2),
		// as the sandbox's is, and removed after it; no profile and no
		// proxy say it is not fenced.
		if codes["tmpdir"] == "" || exists(codes["tmpdir"]) {
			t.Errorf("the session's TMPDIR %q is left after it", codes["tmpdir"])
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

// fakeNet reaches an allowed host and a refused one through the proxy, and
// a TEST-NET address directly (T-126 AC-2).
const fakeNet = `#!/bin/sh
cat > /dev/null
W=$(pwd)
"$CURL" -sf -p -x "$HTTPS_PROXY" http://allowed.test/ > "$W/allowed.out" 2>&1; echo "allowed $?" >> "$W/codes"
"$CURL" -sf -p -x "$HTTPS_PROXY" http://denied.test/ > "$W/denied.out" 2>&1; echo "denied $?" >> "$W/codes"
"$CURL" -sS -v --noproxy '*' -m 3 http://192.0.2.1/ > "$W/direct.out" 2>&1; echo "direct $?" >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestSandboxNetwork(t *testing.T) {
	t.Parallel()
	t.Run("T-126 AC-2: with session.sandbox true and session.network naming a host, the session reaches that host through the proxy, is refused any other, and cannot connect directly", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		curl, err := exec.LookPath("curl")
		if err != nil {
			t.Skip("no curl")
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "from allowed.test") }))
		defer srv.Close()
		f := sandboxRunner(t, "  sandbox: true\n  network: [allowed.test]\n", fakeNet)
		f.r.Env = append(f.r.Env, "CURL="+curl)
		f.r.sandboxDial = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr == "allowed.test:80" {
				addr = srv.Listener.Addr().String()
			}
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		}
		codes := f.step(t)
		out := func(n string) string { b, _ := os.ReadFile(filepath.Join(f.worktree, n)); return string(b) }
		if codes["allowed"] != "0" || !strings.Contains(out("allowed.out"), "from allowed.test") {
			t.Errorf("allowed.test: exit %q, output %q", codes["allowed"], out("allowed.out"))
		}
		if codes["denied"] == "0" || codes["denied"] == "" {
			t.Errorf("denied.test: exit %q, want a failure", codes["denied"])
		}
		if !strings.Contains(f.log(), "sandbox: refused denied.test (not in session.network)") {
			t.Errorf("the refusal is not logged:\n%s", f.log())
		}
		if codes["direct"] == "0" || !strings.Contains(out("direct.out"), "Operation not permitted") {
			t.Errorf("a direct connect: exit %q, output %q, want it denied by the sandbox", codes["direct"], out("direct.out"))
		}
	})
}

func TestSandboxCannotStart(t *testing.T) {
	t.Parallel()
	wrapper := func(t *testing.T, body string) string {
		p := filepath.Join(t.TempDir(), "sandbox-exec")
		if err := testbin.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, c := range []struct {
		name, why string
		set       func(t *testing.T, r *Runner)
	}{
		{"no wrapper", "no sandbox-exec", func(t *testing.T, r *Runner) {
			r.sandboxFind = func() (sandbox.Wrapper, error) { return sandbox.Wrapper{}, errors.New("no sandbox-exec") }
		}},
		{"a wrapper that cannot run a command", "sandbox_apply: Operation not permitted", func(t *testing.T, r *Runner) {
			p := wrapper(t, "echo sandbox_apply: Operation not permitted >&2\nexit 1\n")
			r.sandboxFind = func() (sandbox.Wrapper, error) { return sandbox.Wrapper{Path: p}, nil }
		}},
		{"a proxy that does not come up", "the proxy did not start: no port", func(t *testing.T, r *Runner) {
			// A wrapper that runs its command, so only the proxy fails.
			p := wrapper(t, "shift 2\nexec \"$@\"\n")
			r.sandboxFind = func() (sandbox.Wrapper, error) { return sandbox.Wrapper{Path: p}, nil }
			r.sandboxListen = func(string, string) (net.Listener, error) { return nil, errors.New("no port") }
		}},
	} {
		t.Run("T-126 AC-4: where the sandbox cannot start ("+c.name+"), factory step says so and starts no session", func(t *testing.T) {
			t.Parallel()
			f := sandboxRunner(t, "  sandbox: true\n", fakeFenced)
			c.set(t, f.r)
			before := remoteRefs(t, f.root)
			_, err := f.r.Step("BUG-1", "build")
			if err == nil || !strings.Contains(err.Error(), "session.sandbox is on and the sandbox cannot start") || !strings.Contains(err.Error(), c.why) {
				t.Fatalf("Step = %v, want the sandbox cannot start: %s", err, c.why)
			}
			if exists(f.worktree) {
				t.Error("a worktree was made")
			}
			if p, _ := f.r.LogPath(); exists(p) {
				t.Error("a run log line was written")
			}
			if after := remoteRefs(t, f.root); after != before {
				t.Errorf("the origin changed: %s -> %s", before, after)
			}
		})
	}
}
