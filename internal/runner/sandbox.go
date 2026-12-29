package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/sandbox"
)

// claudeHosts are the hosts a sandboxed session reaches whatever
// session.network says: the CLI's API and its login (D-218 §4).
var claudeHosts = []string{"api.anthropic.com", "console.anthropic.com", "platform.claude.com", "claude.ai"}

// findSandbox is the wrapper this machine runs sessions under.
func (r *Runner) findSandbox() (sandbox.Wrapper, error) {
	if r.sandboxFind != nil {
		return r.sandboxFind()
	}
	return sandbox.Find(runtime.GOOS)
}

// checkSandbox ends the step before the brief, a before tool or a claim
// when the adapter turns the sandbox on and it cannot start here: no
// wrapper, a wrapper that cannot run a command, or a proxy that does not
// come up (T-126 AC-4, D-217 §5). It runs on every Step, uncached.
func (r *Runner) checkSandbox(a *adapter.Adapter) error {
	if !a.Session.Sandbox {
		return nil
	}
	fail := func(err error) error {
		return fmt.Errorf("session.sandbox is on and the sandbox cannot start: %w", err)
	}
	w, err := r.findSandbox()
	if err != nil {
		return fail(err)
	}
	if err := sandbox.Probe(w); err != nil {
		return fail(err)
	}
	p := &sandbox.Proxy{Listen: r.sandboxListen}
	_, stop, err := p.Start()
	if err != nil {
		return fail(fmt.Errorf("the proxy did not start: %w", err))
	}
	stop()
	return nil
}

// sandboxed wraps cmd, whose Env is final, in the sandbox for a session
// in dir: a TMPDIR of its own, the proxy for the adapter's hosts and the
// CLI's, and the profile written to profile. done stops the proxy and
// removes the TMPDIR (D-217, D-218).
func (r *Runner) sandboxed(a *adapter.Adapter, dir string, cmd *exec.Cmd, profile string) (done func(), err error) {
	w, err := r.findSandbox()
	if err != nil {
		return nil, fmt.Errorf("session.sandbox is on and the sandbox cannot start: %w", err)
	}
	if cmd.Err != nil {
		return nil, cmd.Err
	}
	env := cmd.Env
	tmp, err := os.MkdirTemp("", "factory-session-")
	if err != nil {
		return nil, err
	}
	tmp = sandbox.Resolve(tmp)
	allow := append(append([]string{}, a.Session.Network...), claudeHosts...)
	if u, err := url.Parse(environ.Get(env, "ANTHROPIC_BASE_URL")); err == nil && u.Hostname() != "" {
		allow = append(allow, u.Hostname())
	}
	p := &sandbox.Proxy{Allow: allow, Dial: r.sandboxDial, Listen: r.sandboxListen, Log: func(s string) { r.logf("%s", s) }}
	port, stop, err := p.Start()
	if err != nil {
		environ.RemoveAll(tmp)
		return nil, fmt.Errorf("session.sandbox is on and the sandbox cannot start: the proxy did not start: %w", err)
	}
	done = func() { stop(); environ.RemoveAll(tmp) }

	home := environ.Get(env, "HOME")
	claudeDir := environ.Get(env, "CLAUDE_CONFIG_DIR")
	if claudeDir == "" && home != "" {
		claudeDir = filepath.Join(home, ".claude")
	}
	gitDir := ""
	if out, gerr := gitOut(dir, "rev-parse", "--path-format=absolute", "--git-common-dir"); gerr == nil {
		gitDir = strings.TrimSpace(string(out))
	}
	spec := sandbox.Spec{Home: home, Worktree: dir, GitDir: gitDir, Tmp: tmp, ClaudeDir: claudeDir, Network: true}
	if err := os.WriteFile(profile, []byte(sandbox.Profile(spec)), 0o600); err != nil {
		done()
		return nil, err
	}
	proxy := fmt.Sprintf("http://127.0.0.1:%d", port)
	env = append(env, "TMPDIR="+tmp)
	if environ.Get(env, "GOTMPDIR") != "" {
		// The operator's is outside the fence; go's work goes in ours.
		env = append(env, "GOTMPDIR="+tmp)
	}
	env = append(env, sessionGo(goEnv(env), tmp)...)
	env = append(env, "STATICCHECK_CACHE="+filepath.Join(tmp, staticcheckCache))
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		env = append(env, k+"="+proxy)
	}
	env = append(env, "NO_PROXY=localhost,127.0.0.1,::1", "no_proxy=localhost,127.0.0.1,::1", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1")
	cmd.Env = env
	withSettings(cmd)
	args := w.Args(profile, cmd.Path, cmd.Args[1:]...)
	cmd.Path, cmd.Args = args[0], args
	return done, nil
}

// goEnv is go's GOCACHE, GOMODCACHE and GOPROXY as the session's
// environment names them, read outside the sandbox; nil when go is not
// on its PATH or does not answer.
func goEnv(env []string) map[string]string {
	cmd := environ.Command(env, "go", "env", "-json", "GOCACHE", "GOMODCACHE", "GOPROXY")
	if cmd.Err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), sandbox.ProbeTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	c.Env = cmd.Env
	out, err := c.Output()
	if err != nil {
		return nil
	}
	m := map[string]string{}
	if json.Unmarshal(out, &m) != nil {
		return nil
	}
	return m
}

// defaultGoProxy is go's GOPROXY when none is set.
const defaultGoProxy = "https://proxy.golang.org,direct"

// sessionGo is the environment that gives a sandboxed session go caches
// of its own under tmp, removed with it, so nothing it builds or fetches
// reaches the operator's caches (BUG-047, D-222). go is the operator's
// go env (goEnv); with none, the session gets nothing. The operator's
// module cache, when it holds a download cache, is the first proxy, read
// only through the fence, so modules already on the machine are not
// fetched again; then the session's own GOPROXY.
func sessionGo(g map[string]string, tmp string) []string {
	if g == nil {
		return nil
	}
	env := []string{"GOCACHE=" + filepath.Join(tmp, "go-build"), "GOMODCACHE=" + filepath.Join(tmp, "go-mod")}
	proxy := g["GOPROXY"]
	if proxy == "" {
		proxy = defaultGoProxy
	}
	if mc := g["GOMODCACHE"]; filepath.IsAbs(mc) {
		dl := sandbox.Resolve(filepath.Join(mc, "cache", "download"))
		if fi, err := os.Stat(dl); err == nil && fi.IsDir() {
			proxy = fileProxy(dl) + "," + proxy
		}
	}
	return append(env, "GOPROXY="+proxy)
}

// fileProxy is a GOPROXY entry for the directory dir: a file URL with a
// comma or a bar escaped, which would otherwise split GOPROXY's list.
func fileProxy(dir string) string {
	u := (&url.URL{Scheme: "file", Path: filepath.ToSlash(dir)}).String()
	return strings.NewReplacer(",", "%2C", "|", "%7C").Replace(u)
}
