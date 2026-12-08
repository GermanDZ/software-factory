package adapter

import (
	"bytes"
	"strings"
	"testing"
)

// TestFromBaseInReadAt: the adapter read from the remote records the full
// ref it was read at and its bytes there, and, after the hop to another
// base, the default branch's bytes too (T-100).
func TestFromBaseInReadAt(t *testing.T) {
	t.Parallel()
	line := func(name string) string {
		return strings.Join([]string{name, "1111111111111111111111111111111111111111", "commit", "", "", ""}, "\t")
	}
	refs := ParseRefs(strings.Join([]string{line("refs/remotes/origin/main"), line("refs/remotes/origin/dev")}, "\n"))
	reader := func(files map[string]string) ReadFunc {
		return func(name string) ([]byte, string, bool, error) {
			b, ok := files[name]
			return []byte(b), "blob", ok, nil
		}
	}
	const (
		plain = "items_dir: docs/work-items\n"
		toDev = "items_dir: docs/work-items\nbase: origin/dev\n"
		dev   = "items_dir: docs/dev-items\n"
		mainF = "refs/remotes/origin/main^{commit}:" + DefaultPath
		devF  = "refs/remotes/origin/dev^{commit}:" + DefaultPath
	)
	for _, c := range []struct {
		name         string
		files        map[string]string
		at, read, df string
	}{
		{"no hop", map[string]string{mainF: plain}, "refs/remotes/origin/main", plain, ""},
		{"hop", map[string]string{mainF: toDev, devF: dev}, "refs/remotes/origin/dev", dev, toDev},
		{"hop to a base with no adapter", map[string]string{mainF: toDev}, "refs/remotes/origin/main", toDev, ""},
	} {
		a, err := FromBaseIn("", refs, reader(c.files))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if a.ReadAt != c.at || string(a.Read) != c.read || !bytes.Equal(a.DefaultRead, []byte(c.df)) && !(c.df == "" && a.DefaultRead == nil) {
			t.Errorf("%s: ReadAt %q, Read %q, DefaultRead %q; want %q, %q, %q", c.name, a.ReadAt, a.Read, a.DefaultRead, c.at, c.read, c.df)
		}
	}
	if a, err := Parse([]byte(plain), "x"); err != nil || a.ReadAt != "" || a.Read != nil {
		t.Errorf("Parse: ReadAt %q, Read %q, %v; want both empty", a.ReadAt, a.Read, err)
	}
}
