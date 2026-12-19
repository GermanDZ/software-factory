package process

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// backupSuffixes are the suffixes sed gives the copy it leaves beside a file
// it edits in place: BSD sed reads `sed -i -e` as the suffix `-e`, and
// `sed -i.bak` names it (BUG-022).
var backupSuffixes = []string{"-e", ".bak"}

// strayBackups returns, sorted, each path of tracked that is another tracked
// path plus a backup suffix. A path whose stem is not tracked is a file of
// its own, not a backup, and is left alone.
func strayBackups(tracked []string) []string {
	set := make(map[string]bool, len(tracked))
	for _, p := range tracked {
		set[p] = true
	}
	var stray []string
	for _, p := range tracked {
		for _, s := range backupSuffixes {
			if stem, ok := strings.CutSuffix(p, s); ok && stem != "" && set[stem] {
				stray = append(stray, p)
				break
			}
		}
	}
	sort.Strings(stray)
	return stray
}

// trackedStrayBackups lists the files git tracks in dir and fails, naming
// each, when one is a backup of another.
func trackedStrayBackups(dir string) error {
	out, err := exec.Command("git", "-C", dir, "ls-files", "-z").Output()
	if err != nil {
		return fmt.Errorf("git ls-files: %w", err)
	}
	if stray := strayBackups(nulPaths(out)); len(stray) > 0 {
		return errors.New("tracked backup files (a sed -i edit's copy; delete them, see docs/gotchas.md): " + strings.Join(stray, ", "))
	}
	return nil
}

// nulPaths splits git's -z output, so a path holding a space or a non-ASCII
// letter reads as written, not split or quoted.
func nulPaths(out []byte) []string {
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
}

// TestNoTrackedBackups: this repository tracks no sed backup of a file it
// tracks (BUG-022).
func TestNoTrackedBackups(t *testing.T) {
	t.Parallel()
	if err := trackedStrayBackups(root); err != nil {
		t.Error(err)
	}
}

func TestBackupIgnoreRules(t *testing.T) {
	t.Parallel()
	t.Run("BUG-022 AC-1: .gitignore ignores sed's -e and .bak backups and no tracked file", func(t *testing.T) {
		backups := []string{
			"docs/architecture/development-view.md-e",
			"docs/architecture/development-view.md.bak",
			"Makefile-e",
			"internal/state/state.go.bak",
		}
		args := append([]string{"-C", root, "check-ignore", "--no-index"}, backups...)
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			t.Fatalf("git check-ignore %v: %v (%s)", backups, err, out)
		}
		got := strings.Fields(string(out))
		if !reflect.DeepEqual(got, backups) {
			t.Errorf("ignored %q, want %q", got, backups)
		}
		// The stem itself is not ignored: exit 1 means none of them is.
		err = exec.Command("git", "-C", root, "check-ignore", "--no-index",
			"docs/architecture/development-view.md", "Makefile").Run()
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			t.Errorf("check-ignore on the stems: %v, want exit 1 (none ignored)", err)
		}
		tracked, err := exec.Command("git", "-C", root, "ls-files", "-ci", "--exclude-standard").Output()
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.TrimSpace(string(tracked)); s != "" {
			t.Errorf("the ignore rules match tracked files:\n%s", s)
		}
	})
}

func TestStrayBackups(t *testing.T) {
	t.Parallel()
	t.Run("BUG-022 AC-2: the check names a tracked backup of a tracked file and nothing else", func(t *testing.T) {
		cases := []struct {
			tracked, want []string
		}{
			{[]string{"a.md", "a.md-e"}, []string{"a.md-e"}},
			{[]string{"a.md.bak", "a.md"}, []string{"a.md.bak"}},
			{[]string{"d/a.go", "d/a.go-e", "d/a.go.bak", "b.md"}, []string{"d/a.go-e", "d/a.go.bak"}},
			{[]string{"make-e"}, nil},
			{[]string{"a.md"}, nil},
			{[]string{"a.md-e"}, nil},
			{[]string{"x.bak", "y"}, nil},
			{[]string{"d/a.md", "a.md-e"}, nil},
			{nil, nil},
		}
		for _, c := range cases {
			if got := strayBackups(c.tracked); !reflect.DeepEqual(got, c.want) {
				t.Errorf("strayBackups(%q) = %q, want %q", c.tracked, got, c.want)
			}
		}

		// This repository's tracked files hold none.
		if err := trackedStrayBackups(root); err != nil {
			t.Errorf("this repository: %v", err)
		}

		// A tree that tracks the backup 9153f8e committed fails, naming it.
		dir := t.TempDir()
		const view = "docs/architecture/development-view.md"
		writeFiles(t, dir, map[string]string{
			view:        "# Development view\n",
			view + "-e": "# Development view (before the edit)\n",
			"Makefile":  "all:\n",
		})
		gitfixture.Init(t, dir, "-b", "main")
		mustGit(t, dir, "add", "-f", "-A")
		mustGit(t, dir, "commit", "-q", "-m", "merge with a sed backup")
		err := trackedStrayBackups(dir)
		if err == nil || !strings.Contains(err.Error(), view+"-e") {
			t.Errorf("a tree tracking %s-e: %v, want an error naming it", view, err)
		}
		if err != nil && strings.Contains(err.Error(), "Makefile") {
			t.Errorf("the error names a file that is no backup: %v", err)
		}

		// A path holding a space or a non-ASCII letter is read as written,
		// not split or quoted by git.
		odd := t.TempDir()
		writeFiles(t, odd, map[string]string{
			"my notes.md":   "x\n",
			"my notes.md-e": "y\n",
			"café.md":       "x\n",
			"café.md.bak":   "y\n",
			"notes.md":      "z\n",
		})
		gitfixture.Init(t, odd, "-b", "main")
		mustGit(t, odd, "add", "-f", "-A")
		mustGit(t, odd, "commit", "-q", "-m", "odd names")
		err = trackedStrayBackups(odd)
		want := "café.md.bak, my notes.md-e"
		if err == nil || !strings.HasSuffix(err.Error(), ": "+want) {
			t.Errorf("a tree tracking odd backups: %v, want an error ending %q", err, want)
		}

		// 9153f8e itself, where the history holds it.
		if exec.Command("git", "-C", root, "cat-file", "-e", "9153f8e^{tree}").Run() == nil {
			out, err := exec.Command("git", "-C", root, "ls-tree", "-r", "-z", "--name-only", "9153f8e").Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := strayBackups(nulPaths(out)); !reflect.DeepEqual(got, []string{view + "-e"}) {
				t.Errorf("9153f8e's tree: %q, want [%s-e]", got, view)
			}
		}
	})
}

func TestSedGotcha(t *testing.T) {
	t.Parallel()
	t.Run("BUG-022 AC-3: docs/gotchas.md warns of sed -i -e under Working in this checkout", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(root, "docs/gotchas.md"))
		if err != nil {
			t.Fatal(err)
		}
		_, section, ok := strings.Cut(string(b), "\n## Working in this checkout\n")
		if !ok {
			t.Fatal("docs/gotchas.md has no ## Working in this checkout")
		}
		section, _, _ = strings.Cut(section, "\n## ")
		for _, line := range strings.Split(section, "\n") {
			if strings.HasPrefix(line, "- ") &&
				strings.Contains(line, "`sed -i -e`") &&
				strings.Contains(line, "`sed -i ''`") &&
				strings.Contains(line, "macOS") &&
				strings.Contains(line, "-e` beside") &&
				strings.Contains(line, "editor") {
				return
			}
		}
		t.Error("no bullet under ## Working in this checkout names `sed -i -e`, macOS's `<file>-e` beside the file, and `sed -i ''` or an editor tool")
	})
}
