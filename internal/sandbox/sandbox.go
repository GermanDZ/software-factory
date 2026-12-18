// Package sandbox fences a session's process tree with the OS (T-126,
// D-217, D-218): on macOS, sandbox-exec with a profile that lets it write
// only in its worktree, the clone's git directory and a short list of
// the runner's, read no credential directory, and, with a port, connect
// only to loopback, where the runner's CONNECT proxy (proxy.go) lets it
// reach the hosts the adapter names.
package sandbox

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// SandboxExec is the one wrapper used on macOS, by absolute path: a
// wrapper found through PATH could be the session's own (D-217 §2).
const SandboxExec = "/usr/bin/sandbox-exec"

// Wrapper is the program a session is started under.
type Wrapper struct {
	Path string
}

// Find is the wrapper for goos: sandbox-exec on darwin; on any other OS
// an error, since bwrap support is not built (D-217 §6).
func Find(goos string) (Wrapper, error) {
	if goos != "darwin" {
		return Wrapper{}, fmt.Errorf("bwrap support is not built: the sandbox runs on macOS only for now (D-217 §6), not on %s", goos)
	}
	if _, err := os.Stat(SandboxExec); err != nil {
		return Wrapper{}, fmt.Errorf("no %s: %v", SandboxExec, err)
	}
	return Wrapper{Path: SandboxExec}, nil
}

// Args is the command line that runs name with args under the profile
// file: the wrapper first.
func (w Wrapper) Args(profile, name string, args ...string) []string {
	return append([]string{w.Path, "-f", profile, name}, args...)
}

// ProbeTimeout bounds Probe.
const ProbeTimeout = 10 * time.Second

// Probe runs /usr/bin/true under the wrapper with a profile that allows
// everything, so a wrapper missing, broken or refused (a nested sandbox
// that cannot apply its own) fails here, before any session.
func Probe(w Wrapper) error {
	ctx, cancel := context.WithTimeout(context.Background(), ProbeTimeout)
	defer cancel()
	f, err := os.CreateTemp("", "factory-probe-*.sb")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString("(version 1)\n(allow default)\n"); err != nil {
		f.Close()
		return err
	}
	f.Close()
	a := w.Args(f.Name(), "/usr/bin/true")
	out, err := exec.CommandContext(ctx, a[0], a[1:]...).CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("%s did not run /usr/bin/true within %s", w.Path, ProbeTimeout)
	}
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s could not run /usr/bin/true: %v: %s", w.Path, err, msg)
		}
		return fmt.Errorf("%s could not run /usr/bin/true: %v", w.Path, err)
	}
	return nil
}

// Spec is what one session's profile fences. Every path is resolved
// (Resolve) before it is written: sandbox-exec matches real paths only,
// and /var and /tmp are links on macOS.
type Spec struct {
	Home      string // the session's HOME
	Worktree  string // where it runs
	GitDir    string // the clone's git common directory
	Tmp       string // the session's own TMPDIR
	ClaudeDir string // $CLAUDE_CONFIG_DIR, else $HOME/.claude
	// Network, when set, fences the network: outbound only to loopback
	// (where the proxy listens) and to unix sockets under Tmp and Worktree.
	Network bool
}

// Credentials are the directories under HOME a session can neither read
// nor write (D-217 §4).
var Credentials = []string{".ssh", ".aws", ".config/gcloud", ".config/gh", ".gnupg", ".netrc", ".docker", ".kube"}

// Instructions are the entries of the Claude directory a session cannot
// write, though the directory is writable: what would steer the operator's
// next session (D-217 §3).
var Instructions = []string{"settings.json", "settings.local.json", "CLAUDE.md", "commands", "agents", "skills", "hooks", "output-styles", "plugins"}

// ClaudeJSON is the CLI's own state file, in HOME or in CLAUDE_CONFIG_DIR:
// no session writes it, nor any name that starts with it (BUG-047).
const ClaudeJSON = ".claude.json"

// LegacyConfig is the older name of the CLI's state file in the Claude
// directory, read in place of .claude.json when it holds anything: no
// session writes it either (BUG-047).
const LegacyConfig = ".config.json"

// GitDenied are the entries of the clone's git directory a session cannot
// write, though the directory is writable: what makes a later git run a
// program, the runner's own included, and the runner's run log and kept
// sessions, which pace and judge the run (D-217 §3).
var GitDenied = []string{"config", "hooks", "factory"}

// worktreeAdmin are the files of a linked worktree's admin directory that
// say where its git directory and config are: a session that rewrote one
// would point the runner's later git at a config it wrote (D-217 §3).
const worktreeAdmin = `/worktrees/[^/]+/(commondir|gitdir|config\.worktree)$`

// Resolve is p with every link resolved, for the longest part that exists;
// the rest is joined as written.
func Resolve(p string) string {
	if p == "" {
		return ""
	}
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	parent := filepath.Dir(p)
	if parent == p {
		return p
	}
	return filepath.Join(Resolve(parent), filepath.Base(p))
}

// Profile is the SBPL text for s. In SBPL the last matching rule wins, so
// the broad deny comes first, then the allows, then the narrower denies.
func Profile(s Spec) string {
	home := Resolve(s.Home)
	claude := Resolve(s.ClaudeDir)
	var b strings.Builder
	b.WriteString("(version 1)\n(allow default)\n")
	b.WriteString("(deny file-write*)\n(allow file-write*\n")
	for _, d := range []string{s.Worktree, s.GitDir, s.Tmp, s.ClaudeDir} {
		if d = Resolve(d); d != "" && d != "/" {
			fmt.Fprintf(&b, "  (subpath %s)\n", quote(d))
		}
	}
	for _, l := range []string{"/dev/null", "/dev/zero", "/dev/dtracehelper"} {
		fmt.Fprintf(&b, "  (literal %s)\n", quote(l))
	}
	b.WriteString("  (regex #\"^/dev/tty\")\n  (regex #\"^/dev/fd/\"))\n")
	b.WriteString("(deny file-write*\n")
	// The CLI's .claude.json, in HOME or in the Claude directory, every
	// name that starts with it, the file a link there names (the profile
	// matches real paths), and the Claude directory's older .config.json,
	// which the CLI reads in its place: their mcpServers start programs in
	// the operator's later sessions (BUG-047, D-222).
	for _, d := range []string{home, claude} {
		if d == "" || d == "/" {
			continue
		}
		cj := filepath.Join(d, ClaudeJSON)
		fmt.Fprintf(&b, "  (regex %s)\n", quote("^"+regexp.QuoteMeta(cj)))
		if r := Resolve(cj); r != cj {
			fmt.Fprintf(&b, "  (literal %s)\n", quote(r))
		}
	}
	if claude != "" && claude != "/" {
		fmt.Fprintf(&b, "  (literal %s)\n", quote(filepath.Join(claude, LegacyConfig)))
	}
	if claude != "" && claude != "/" {
		for _, f := range Instructions {
			fmt.Fprintf(&b, "  (subpath %s)\n", quote(filepath.Join(claude, f)))
		}
		// Auto-memory, which the operator's later sessions load.
		fmt.Fprintf(&b, "  (regex %s)\n", quote("^"+regexp.QuoteMeta(claude+"/projects/")+`[^/]+/memory(/|$)`))
	}
	if wt := Resolve(s.Worktree); wt != "" && wt != "/" {
		// A linked worktree's .git file names its git directory.
		if fi, err := os.Lstat(filepath.Join(wt, ".git")); err == nil && fi.Mode().IsRegular() {
			fmt.Fprintf(&b, "  (literal %s)\n", quote(filepath.Join(wt, ".git")))
		}
	}
	if git := Resolve(s.GitDir); git != "" && git != "/" {
		for _, f := range GitDenied {
			fmt.Fprintf(&b, "  (subpath %s)\n", quote(filepath.Join(git, f)))
		}
		fmt.Fprintf(&b, "  (regex %s)\n", quote("^"+regexp.QuoteMeta(git)+worktreeAdmin))
	}
	b.WriteString(")\n")
	if home != "" && home != "/" {
		b.WriteString("(deny file-read* file-write*\n")
		for _, c := range Credentials {
			fmt.Fprintf(&b, "  (subpath %s)\n", quote(filepath.Join(home, c)))
		}
		b.WriteString(")\n")
	}
	if s.Network {
		b.WriteString("(deny network-outbound)\n")
		b.WriteString("(allow network-outbound (remote ip \"localhost:*\"))\n")
		for _, d := range []string{s.Tmp, s.Worktree} {
			if d = Resolve(d); d != "" && d != "/" {
				fmt.Fprintf(&b, "(allow network-outbound (remote unix-socket (subpath %s)))\n", quote(d))
			}
		}
	}
	return b.String()
}

// quote is an SBPL string: backslash and double quote escaped. A regex is
// written as a string too, never as #"…", which cannot hold a double quote.
func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
