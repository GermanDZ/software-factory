package sandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

func TestProfile(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	p := Profile(Spec{Home: tmp, Worktree: filepath.Join(tmp, "w"), Tmp: filepath.Join(tmp, "t"), ClaudeDir: filepath.Join(tmp, ".claude"), Network: true})
	real := Resolve(tmp)
	if want, err := filepath.EvalSymlinks(tmp); err != nil || real != want {
		t.Fatalf("Resolve(%s) = %s, want the symlink-free path %s (%v)", tmp, real, want, err)
	}
	if runtime.GOOS == "darwin" && strings.HasPrefix(tmp, "/var/") && !strings.HasPrefix(real, "/private/") {
		t.Fatalf("Resolve(%s) = %s, want the /private path", tmp, real)
	}
	if strings.Contains(p, `"`+tmp) && tmp != real {
		t.Errorf("the profile names the unresolved %s:\n%s", tmp, p)
	}
	// last match wins: the broad deny, the allows, then the narrower denies
	order := []string{"(deny file-write*)", "(allow file-write*", "(subpath \"" + real + "/.claude/settings.json\")", "(deny file-read* file-write*", "(deny network-outbound)", "(allow network-outbound (remote ip"}
	at := -1
	for _, o := range order {
		i := strings.Index(p, o)
		if i <= at {
			t.Fatalf("%q at %d, not after %d:\n%s", o, i, at, p)
		}
		at = i
	}
	if strings.Contains(Profile(Spec{Home: tmp}), "network") {
		t.Error("a spec without Network fences the network")
	}
}

func TestQuote(t *testing.T) {
	t.Parallel()
	if got := quote(`/a "b"\c`); got != `"/a \"b\"\\c"` {
		t.Errorf("quote = %s", got)
	}
	p := Profile(Spec{Home: `/h"x\y`})
	if !strings.Contains(p, `(regex "^/h\"x\\\\y/\\.claude\\.json")`) {
		t.Errorf("the .claude.json regex is not escaped:\n%s", p)
	}
}

func TestFindAndProbe(t *testing.T) {
	t.Parallel()
	if _, err := Find("linux"); err == nil || !strings.Contains(err.Error(), "bwrap") {
		t.Errorf("Find(linux) = %v, want bwrap not built", err)
	}
	bad := filepath.Join(t.TempDir(), "wrap")
	if err := testbin.WriteFile(bad, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Probe(Wrapper{Path: bad}); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("Probe of a failing wrapper = %v", err)
	}
	if runtime.GOOS != "darwin" {
		return
	}
	w, err := Find("darwin")
	if err != nil {
		t.Fatal(err)
	}
	if err := Probe(w); err != nil {
		t.Fatal(err)
	}
	// the profile holds under the real wrapper
	dir := Resolve(t.TempDir())
	prof := filepath.Join(dir, "p.sb")
	if err := os.WriteFile(prof, []byte(Profile(Spec{Home: dir, Worktree: filepath.Join(dir, "w"), Tmp: dir})), 0o600); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	a := w.Args(prof, "/usr/bin/touch", filepath.Join(other, "x"))
	if exec.Command(a[0], a[1:]...).Run() == nil {
		t.Error("a write outside the profile's paths succeeded")
	}
}
