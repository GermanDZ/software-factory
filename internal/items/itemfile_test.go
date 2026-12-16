package items

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

func TestIDOf(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"T-1.md": "T-1", "T-12.md": "T-12", "T-1-x.md": "T-1", "T-12-export-orders.md": "T-12",
		"BUG-3-a-b.md": "BUG-3", "T-1-2.md": "T-1",
		"_TEMPLATE.md": "", "T-1": "", "T-1x.md": "", "t-1.md": "", "T-.md": "", "T-1-.md": "", "plan.md": "",
	} {
		got, ok := IDOf(name)
		if got != want || ok != (want != "") {
			t.Errorf("IDOf(%q) = %q, %v; want %q", name, got, ok, want)
		}
	}
	// Any slug after an id reads back as that id, never another.
	prop := func(n uint16, slug string) bool {
		slug = strings.Map(func(r rune) rune {
			if r == '/' || r < ' ' {
				return 'x'
			}
			return r
		}, slug)
		id := "T-" + strconv.Itoa(int(n))
		name := id + ".md"
		if slug != "" {
			name = id + "-" + slug + ".md"
		}
		got, ok := IDOf(name)
		return ok && got == id
	}
	if err := quick.Check(prop, nil); err != nil {
		t.Error(err)
	}
}

func TestLoadDuplicate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	item := func(id string) string {
		return "---\nid: " + id + "\ntitle: x\nstatus: pending\nkind: chore\n---\n"
	}
	for name, body := range map[string]string{"T-1.md": item("T-1"), "T-1-x.md": item("T-1"), "T-2-y.md": item("T-2")} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	good, bad, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := good["T-2"]; !ok || len(good) != 1 {
		t.Errorf("good = %v, want T-2 alone", good)
	}
	if e := bad["T-1"]; e == nil || !strings.Contains(e.Error(), "T-1.md") || !strings.Contains(e.Error(), "T-1-x.md") {
		t.Errorf("bad[T-1] = %v, want both names", e)
	}
	fs, err := FileIn(dir, "T-1")
	if want := []string{filepath.Join(dir, "T-1-x.md"), filepath.Join(dir, "T-1.md")}; err != nil || !reflect.DeepEqual(fs, want) {
		t.Errorf("FileIn = %v, %v; want %v", fs, err, want)
	}
	if fs, err := FileIn(filepath.Join(dir, "none"), "T-1"); err != nil || fs != nil {
		t.Errorf("FileIn of a missing dir = %v, %v", fs, err)
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("abcdefghi ", 8) // 80 characters, a word boundary every 10
	for title, want := range map[string]string{
		"Export orders as CSV":         "export-orders-as-csv",
		"  --Ünïcode & spaces!! 2x  ": "n-code-spaces-2x",
		"":                             "",
		"!!!":                          "",
		long:                           "abcdefghi-abcdefghi-abcdefghi-abcdefghi-abcdefghi",
		strings.Repeat("x", 60):        strings.Repeat("x", 50),
	} {
		if got := Slug(title); got != want {
			t.Errorf("Slug(%q) = %q, want %q", title, got, want)
		}
	}
	// Whatever the title, the slug is short, clean, and reads back as the id.
	prop := func(title string) bool {
		s := Slug(title)
		if len(s) > MaxSlug || strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") || strings.Contains(s, "--") {
			return false
		}
		if s == "" {
			return true
		}
		id, ok := IDOf("T-7-" + s + ".md")
		return ok && id == "T-7"
	}
	if err := quick.Check(prop, nil); err != nil {
		t.Error(err)
	}
}
