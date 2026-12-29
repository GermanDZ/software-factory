package gitfixture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShared(t *testing.T) {
	t.Parallel()
	builds := 0
	build := func(tb testing.TB) string {
		builds++
		dir := tb.TempDir()
		Copy(tb, dir, "main", "o.git", "w")
		return dir
	}
	a := Shared(t, "TestShared", build)
	b := Shared(t, "TestShared", build)
	if a != b || builds != 1 {
		t.Errorf("two asks got %q and %q after %d builds, want one path and one build", a, b, builds)
	}
	if _, err := os.Stat(filepath.Join(a, "w", ".git", "HEAD")); err != nil {
		t.Errorf("the shared fixture holds no clone: %v", err)
	}
	// A test that writes into it fails at once, rather than reach the next
	// reader.
	if err := os.WriteFile(filepath.Join(a, "w", "new.txt"), []byte("x"), 0o644); err == nil {
		t.Errorf("a write into the shared fixture succeeded")
	}
	if err := os.Remove(filepath.Join(a, "w", ".git", "HEAD")); err == nil {
		t.Errorf("a removal in the shared fixture succeeded")
	}
}

func TestInitClone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	o, w := filepath.Join(dir, "o.git"), filepath.Join(dir, "w")
	Init(t, o, "--bare", "-b", "main")
	Clone(t, o, w)
	// No template: no sample hooks, description or info/exclude.
	for _, p := range []string{filepath.Join(o, "hooks"), filepath.Join(o, "description"), filepath.Join(w, ".git", "hooks"), filepath.Join(w, ".git", "info", "exclude")} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s exists: the repository was made with git's template", p)
		}
	}
	cfg, err := os.ReadFile(filepath.Join(w, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(cfg), "name = t") || !contains(string(cfg), "email = t@example.com") {
		t.Errorf("the clone's config holds no identity:\n%s", cfg)
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
