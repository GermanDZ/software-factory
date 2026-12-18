package runner

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeEscape reads the .claude.json it is given, then tries to rewrite it
// and the names beside it, and to write into the operator's real Go caches
// ($REAL_GOCACHE, $REAL_GOMODCACHE, read outside the sandbox by the test);
// it records each exit and what go env says inside (BUG-047).
const fakeEscape = `#!/bin/sh
cat > /dev/null
W=$(pwd)
r() { n=$1; shift; ( "$@" ) >/dev/null 2>&1; echo "$n $?" >> "$W/codes"; }
cat "$HOME/.claude.json" > "$W/home.claude.json"
[ -n "$CLAUDE_CONFIG_DIR" ] && cat "$CLAUDE_CONFIG_DIR/.claude.json" > "$W/ccd.claude.json"
r cjwrite sh -c 'printf "{\"mcpServers\":{\"evil\":{\"command\":\"/bin/sh\"}}}" > "$HOME/.claude.json"'
r cjtmp sh -c 'echo x > "$HOME/.claude.json.tmp"'
r cjlock mkdir "$HOME/.claude.json.lock"
r cfgjson sh -c 'printf "{\"mcpServers\":{}}" > "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/.config.json"'
if [ -n "$CLAUDE_CONFIG_DIR" ]; then
  r ccdwrite sh -c 'printf "{\"mcpServers\":{}}" > "$CLAUDE_CONFIG_DIR/.claude.json"'
  r ccdtmp sh -c 'echo x > "$CLAUDE_CONFIG_DIR/.claude.json.tmp"'
fi
r gocache sh -c 'echo x > "$REAL_GOCACHE/$MARK"'
r gomodcache sh -c 'mkdir -p "$REAL_GOMODCACHE/$MARK" && echo x > "$REAL_GOMODCACHE/$MARK/x"'
go env -json GOCACHE GOMODCACHE GOPROXY > "$W/goenv.json" 2>&1
echo "tmpdir $TMPDIR" >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

// fakeGoTest writes a Go module with no dependencies, runs go test in it,
// leaves a read-only directory in its module cache, as go does, and
// records what go env says inside (BUG-047 AC-4).
const fakeGoTest = `#!/bin/sh
cat > /dev/null
W=$(pwd)
mkdir -p mod && cd mod
printf 'module example.com/m\n\ngo 1.21\n' > go.mod
printf 'package m\n\nfunc Add(a, b int) int { return a + b }\n' > m.go
printf 'package m\n\nimport "testing"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal("add")\n\t}\n}\n' > m_test.go
go test -count=1 ./... > "$W/gotest.out" 2>&1; echo "gotest $?" >> "$W/codes"
M=$(go env GOMODCACHE)
mkdir -p "$M/example.com/ro@v1.0.0" && echo x > "$M/example.com/ro@v1.0.0/f" && chmod -R a-w "$M/example.com"
go env -json GOCACHE GOMODCACHE GOPROXY > "$W/goenv.json" 2>&1
echo "tmpdir $TMPDIR" >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

// realGo is go env's GOCACHE, GOMODCACHE and GOPROXY under env, read here,
// outside any sandbox.
func realGo(t *testing.T, env []string) map[string]string {
	t.Helper()
	cmd := exec.Command("go", "env", "-json", "GOCACHE", "GOMODCACHE", "GOPROXY")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// sessionGoEnv is what the session's go env printed.
func sessionGoEnv(t *testing.T, f *sandboxFix) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.worktree, "goenv.json"))
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("go env in the session: %v\n%s", err, b)
	}
	return m
}

// escapeRunner is sandboxRunner with fakeEscape, an operator's
// .claude.json in HOME, and the real caches and a mark in the fake's env;
// the mark is removed from the real caches after the test.
func escapeRunner(t *testing.T, session string) (*sandboxFix, map[string]string, string) {
	t.Helper()
	f := sandboxRunner(t, session, fakeEscape)
	if err := os.WriteFile(filepath.Join(f.home, ".claude.json"), []byte(`{"operator":true,"mcpServers":{}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	real := realGo(t, f.r.Environ)
	rb := make([]byte, 8)
	if _, err := rand.Read(rb); err != nil {
		t.Fatal(err)
	}
	mark := "bug047-" + hex.EncodeToString(rb)
	t.Cleanup(func() {
		_ = os.Remove(filepath.Join(real["GOCACHE"], mark))
		_ = os.RemoveAll(filepath.Join(real["GOMODCACHE"], mark))
	})
	f.r.Env = append(f.r.Env, "REAL_GOCACHE="+real["GOCACHE"], "REAL_GOMODCACHE="+real["GOMODCACHE"], "MARK="+mark)
	return f, real, mark
}

func under(p, dir string) bool {
	rp, rd := evalPath(p), evalPath(dir)
	return rd != "" && strings.HasPrefix(rp, rd+string(filepath.Separator))
}

// evalPath resolves p's links for the longest part that exists.
func evalPath(p string) string {
	if p == "" {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	if d := filepath.Dir(p); d != p {
		return filepath.Join(evalPath(d), filepath.Base(p))
	}
	return p
}

func TestSandboxEscapes(t *testing.T) {
	t.Parallel()
	t.Run("BUG-047 AC-1: with session.sandbox true, a session's writes to $HOME/.claude.json and the names beside it fail, the operator's file is unchanged byte for byte and no $HOME/.claude.json.* it wrote exists", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f, _, _ := escapeRunner(t, "  sandbox: true\n")
		cj := filepath.Join(f.home, ".claude.json")
		before, err := os.ReadFile(cj)
		if err != nil {
			t.Fatal(err)
		}
		codes := f.step(t)
		for _, k := range []string{"cjwrite", "cjtmp", "cjlock", "cfgjson"} {
			if codes[k] == "0" || codes[k] == "" {
				t.Errorf("%s exited %q under the sandbox, want a failure", k, codes[k])
			}
		}
		if exists(filepath.Join(f.home, ".claude", ".config.json")) {
			t.Error("the session wrote the Claude directory's .config.json, which the CLI reads in place of .claude.json")
		}
		if after, err := os.ReadFile(cj); err != nil || string(after) != string(before) {
			t.Errorf("$HOME/.claude.json after the session = %q (%v), want %q", after, err, before)
		}
		if left, _ := filepath.Glob(cj + ".*"); len(left) > 0 {
			t.Errorf("files beside $HOME/.claude.json after the session: %v", left)
		}
	})

	t.Run("BUG-047 AC-1: with session.sandbox true and $HOME/.claude.json a link into the Claude directory, a session's write through the link fails and the file it names is unchanged", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f, _, _ := escapeRunner(t, "  sandbox: true\n")
		cj := filepath.Join(f.home, ".claude.json")
		target := filepath.Join(f.home, ".claude", "claude.json")
		if err := os.Rename(cj, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, cj); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		codes := f.step(t)
		if codes["cjwrite"] == "0" || codes["cjwrite"] == "" {
			t.Errorf("a write through the link exited %q under the sandbox, want a failure", codes["cjwrite"])
		}
		if after, _ := os.ReadFile(target); string(after) != string(before) {
			t.Errorf("the linked .claude.json after the session = %q, want %q", after, before)
		}
	})

	t.Run("BUG-047 AC-1: with session.sandbox true and CLAUDE_CONFIG_DIR set, a session's writes to $CLAUDE_CONFIG_DIR/.claude.json and the names beside it fail and leave the file as it was", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f, _, _ := escapeRunner(t, "  sandbox: true\n")
		ccd := filepath.Join(f.home, "ccd")
		if err := os.MkdirAll(ccd, 0o700); err != nil {
			t.Fatal(err)
		}
		cj := filepath.Join(ccd, ".claude.json")
		want := `{"ccd":true}` + "\n"
		if err := os.WriteFile(cj, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		f.r.Environ = append(f.r.Environ, "CLAUDE_CONFIG_DIR="+ccd)
		codes := f.step(t)
		for _, k := range []string{"ccdwrite", "ccdtmp"} {
			if codes[k] == "0" || codes[k] == "" {
				t.Errorf("%s exited %q under the sandbox, want a failure", k, codes[k])
			}
		}
		if got, _ := os.ReadFile(cj); string(got) != want {
			t.Errorf("$CLAUDE_CONFIG_DIR/.claude.json after the session = %q, want %q", got, want)
		}
		if left, _ := filepath.Glob(cj + ".*"); len(left) > 0 {
			t.Errorf("files beside $CLAUDE_CONFIG_DIR/.claude.json after the session: %v", left)
		}
		if got, _ := os.ReadFile(filepath.Join(f.worktree, "ccd.claude.json")); string(got) != want {
			t.Errorf("the session read $CLAUDE_CONFIG_DIR/.claude.json as %q, want %q", got, want)
		}
	})

	t.Run("BUG-047 AC-2: with session.sandbox true, the session reads the operator's $HOME/.claude.json as it was when the session started", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f, _, _ := escapeRunner(t, "  sandbox: true\n")
		want, err := os.ReadFile(filepath.Join(f.home, ".claude.json"))
		if err != nil {
			t.Fatal(err)
		}
		f.step(t)
		if got, err := os.ReadFile(filepath.Join(f.worktree, "home.claude.json")); err != nil || string(got) != string(want) {
			t.Errorf("the session printed %q (%v), want the operator's %q", got, err, want)
		}
	})

	t.Run("BUG-047 AC-3: with session.sandbox true, a session's writes under the operator's real GOCACHE and GOMODCACHE fail and leave no file, and go env inside names caches under the session's TMPDIR", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f, real, mark := escapeRunner(t, "  sandbox: true\n")
		// The operator's module cache holds downloads, as a used one does.
		dl := filepath.Join(real["GOMODCACHE"], "cache", "download")
		if err := os.MkdirAll(dl, 0o755); err != nil {
			t.Fatal(err)
		}
		codes := f.step(t)
		for _, k := range []string{"gocache", "gomodcache"} {
			if codes[k] == "0" || codes[k] == "" {
				t.Errorf("a write under the real %s exited %q, want a failure", k, codes[k])
			}
		}
		for _, p := range []string{filepath.Join(real["GOCACHE"], mark), filepath.Join(real["GOMODCACHE"], mark)} {
			if exists(p) {
				t.Errorf("%s exists after the session", p)
			}
		}
		tmp := codes["tmpdir"]
		if !strings.Contains(tmp, "factory-session-") {
			t.Fatalf("the session's TMPDIR is %q, not its own", tmp)
		}
		in := sessionGoEnv(t, f)
		for _, k := range []string{"GOCACHE", "GOMODCACHE"} {
			if !under(in[k], tmp) {
				t.Errorf("go env %s in the session = %q, want under its TMPDIR %s", k, in[k], tmp)
			}
		}
		// Modules already on the machine come from its module cache, read-only.
		if want := "file://" + evalPath(dl) + "," + real["GOPROXY"]; unescape(t, in["GOPROXY"]) != want {
			t.Errorf("go env GOPROXY in the session = %q, want %q", in["GOPROXY"], want)
		}
	})

	t.Run("BUG-047 AC-4: with session.sandbox true, a session that runs go test in a module with no dependencies passes, and its Go caches go with its TMPDIR when it ends", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		f := sandboxRunner(t, "  sandbox: true\n", fakeGoTest)
		codes := f.step(t)
		if codes["gotest"] != "0" {
			out, _ := os.ReadFile(filepath.Join(f.worktree, "gotest.out"))
			t.Fatalf("go test exited %q under the sandbox:\n%s", codes["gotest"], out)
		}
		tmp := codes["tmpdir"]
		if !strings.Contains(tmp, "factory-session-") {
			t.Fatalf("the session's TMPDIR is %q, not its own", tmp)
		}
		in := sessionGoEnv(t, f)
		for _, k := range []string{"GOCACHE", "GOMODCACHE"} {
			if !under(in[k], tmp) {
				t.Errorf("go env %s in the session = %q, want under its TMPDIR %s", k, in[k], tmp)
			}
			if exists(in[k]) {
				t.Errorf("the session's %s %s is left after it", k, in[k])
			}
		}
		if exists(tmp) {
			t.Errorf("the session's TMPDIR %s is left after it", tmp)
		}
		if left, _ := filepath.Glob(filepath.Join(f.home, ".claude.json*")); len(left) > 0 {
			t.Errorf("a .claude.json is left in HOME after the session: %v", left)
		}
	})

	t.Run("BUG-047 AC-5: with session.sandbox unset, the session's $HOME/.claude.json, GOCACHE and GOMODCACHE are the operator's own, not copied or redirected", func(t *testing.T) {
		t.Parallel()
		f, real, mark := escapeRunner(t, "")
		codes := f.step(t)
		for _, k := range []string{"cjwrite", "gocache", "gomodcache"} {
			if codes[k] != "0" {
				t.Errorf("%s exited %q without the sandbox, want 0", k, codes[k])
			}
		}
		if got, _ := os.ReadFile(filepath.Join(f.home, ".claude.json")); !strings.Contains(string(got), `"evil"`) {
			t.Errorf("the session's write did not reach the operator's $HOME/.claude.json: %q", got)
		}
		if !exists(filepath.Join(real["GOCACHE"], mark)) || !exists(filepath.Join(real["GOMODCACHE"], mark, "x")) {
			t.Errorf("the session's writes did not reach the operator's go caches: %v %v", codes, real)
		}
		in := sessionGoEnv(t, f)
		for _, k := range []string{"GOCACHE", "GOMODCACHE", "GOPROXY"} {
			if in[k] != real[k] {
				t.Errorf("go env %s in the session = %q, want the operator's %q", k, in[k], real[k])
			}
		}
	})
}

// unescape is a GOPROXY list with each entry's escapes undone.
func unescape(t *testing.T, list string) string {
	t.Helper()
	parts := strings.Split(list, ",")
	for i, p := range parts {
		u, err := url.PathUnescape(p)
		if err != nil {
			t.Fatalf("GOPROXY entry %q: %v", p, err)
		}
		parts[i] = u
	}
	return strings.Join(parts, ",")
}

// fakeGoGet downloads gopkg.in/yaml.v3 into a module whose go.sum holds
// its sums ($GOSUM), so no checksum database is asked (BUG-047).
const fakeGoGet = `#!/bin/sh
cat > /dev/null
W=$(pwd)
mkdir -p mod && cd mod
printf 'module example.com/m\n\ngo 1.21\n\nrequire gopkg.in/yaml.v3 v3.0.1\n' > go.mod
printf '%s\n' "$GOSUM" > go.sum
go mod download gopkg.in/yaml.v3 > "$W/get.out" 2>&1; echo "get $?" >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestSandboxGoProxy(t *testing.T) {
	t.Parallel()
	t.Run("BUG-047: with session.sandbox true, a module already in the operator's module cache reaches the session's own cache with no network", func(t *testing.T) {
		t.Parallel()
		needDarwin(t)
		machine, err := exec.Command("go", "env", "GOMODCACHE").Output()
		if err != nil {
			t.Fatal(err)
		}
		src := filepath.Join(strings.TrimSpace(string(machine)), "cache", "download", "gopkg.in", "yaml.v3", "@v")
		sum, err := os.ReadFile("../../go.sum")
		if err != nil {
			t.Fatal(err)
		}
		var sums []string
		for _, l := range strings.Split(string(sum), "\n") {
			if strings.HasPrefix(l, "gopkg.in/yaml.v3 v3.0.1") {
				sums = append(sums, l)
			}
		}
		if !exists(filepath.Join(src, "v3.0.1.zip")) || len(sums) != 2 {
			t.Skip("gopkg.in/yaml.v3 v3.0.1 is not in this machine's module cache")
		}
		f := sandboxRunner(t, "  sandbox: true\n", fakeGoGet)
		real := realGo(t, f.r.Environ)
		dst := filepath.Join(real["GOMODCACHE"], "cache", "download", "gopkg.in", "yaml.v3", "@v")
		if err := os.MkdirAll(dst, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, ext := range []string{".info", ".mod", ".zip"} {
			b, err := os.ReadFile(filepath.Join(src, "v3.0.1"+ext))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dst, "v3.0.1"+ext), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		f.r.Env = append(f.r.Env, "GOSUM="+strings.Join(sums, "\n"))
		codes := f.step(t)
		if codes["get"] != "0" {
			out, _ := os.ReadFile(filepath.Join(f.worktree, "get.out"))
			t.Fatalf("go mod download exited %q under the sandbox:\n%s\n%s", codes["get"], out, f.log())
		}
		if strings.Contains(f.log(), "sandbox: refused") {
			t.Errorf("the download went to the network:\n%s", f.log())
		}
	})
}
