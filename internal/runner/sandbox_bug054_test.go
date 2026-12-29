package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// fakeStaticcheck writes a file where its STATICCHECK_CACHE says, as
// staticcheck does, and records the exit and the directory (BUG-054).
const fakeStaticcheck = `#!/bin/sh
cat > /dev/null
W=$(pwd)
( mkdir -p "$STATICCHECK_CACHE" && echo x > "$STATICCHECK_CACHE/f" && test -s "$STATICCHECK_CACHE/f" ) 2>/dev/null; echo "write $?" >> "$W/codes"
echo "cache $STATICCHECK_CACHE" >> "$W/codes"
echo "tmpdir $TMPDIR" >> "$W/codes"
echo '{"session_id":"","total_cost_usd":0,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestSandboxStaticcheckCache(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		set  func(t *testing.T, f *sandboxFix)
	}{
		{"the runner's environment naming one outside the fence", func(_ *testing.T, f *sandboxFix) {
			f.r.Environ = append(f.r.Environ, "STATICCHECK_CACHE="+f.outside)
		}},
		{"the runner's environment naming none", func(*testing.T, *sandboxFix) {}},
		{"a go that does not answer", func(t *testing.T, f *sandboxFix) {
			dir := t.TempDir()
			if err := testbin.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			f.r.Environ = append(f.r.Environ, "STATICCHECK_CACHE="+f.outside, "PATH="+dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
		}},
	} {
		t.Run("BUG-054 AC-3: with session.sandbox true and "+c.name+", a session's STATICCHECK_CACHE is under its own TMPDIR, a write there succeeds and it is gone after the session", func(t *testing.T) {
			t.Parallel()
			needDarwin(t)
			f := sandboxRunner(t, "  sandbox: true\n", fakeStaticcheck)
			c.set(t, f)
			codes := f.step(t)
			tmp, cache := codes["tmpdir"], codes["cache"]
			if !strings.Contains(tmp, "factory-session-") {
				t.Fatalf("the session's TMPDIR is %q, not its own", tmp)
			}
			if !strings.HasPrefix(cache, tmp+string(filepath.Separator)) {
				t.Errorf("the session's STATICCHECK_CACHE is %q, want a directory under its TMPDIR %s", cache, tmp)
			}
			if codes["write"] != "0" {
				t.Errorf("a write under STATICCHECK_CACHE exited %q, want 0", codes["write"])
			}
			if cache != "" && exists(filepath.Join(cache, "f")) || exists(tmp) {
				t.Errorf("the session's staticcheck cache %q or TMPDIR %s is left after it", cache, tmp)
			}
			if left, err := os.ReadDir(f.outside); err != nil || len(left) > 0 {
				t.Errorf("the directory outside the fence holds %v after the session (%v)", left, err)
			}
		})
	}
}
