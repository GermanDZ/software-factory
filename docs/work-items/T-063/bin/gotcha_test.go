// Package bin proves T-063's criteria. It lives under the item's directory
// because AC-3 limits the branch's diff to docs/gotchas.md and
// docs/work-items/T-063; the directory is named bin so the development view's
// package map (tools/process/architecture_test.go skips bin, dist and testdata)
// does not ask for an item's proof to be listed beside the engine's packages,
// while `go test ./...` still runs it in make check.
package bin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// root is the repository's root, four levels above this directory.
var root = filepath.Join("..", "..", "..", "..")

// makeBuildBullets returns the docs/gotchas.md bullets with a line that
// `grep -n 'make build'` prints: a bullet is one line in that file.
func makeBuildBullets(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "docs", "gotchas.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "- ") && strings.Contains(l, "make build") {
			out = append(out, l)
		}
	}
	return out
}

// staleMainBullet is the one bullet that names factory step, run and file.
func staleMainBullet(t *testing.T) string {
	t.Helper()
	for _, l := range makeBuildBullets(t) {
		if strings.Contains(l, "`factory step`") && strings.Contains(l, "`run`") && strings.Contains(l, "`file`") {
			return l
		}
	}
	t.Fatal("no docs/gotchas.md bullet with `make build` names `factory step`, `run` and `file`")
	return ""
}

func mustSay(t *testing.T, bullet string, phrases ...string) {
	t.Helper()
	for _, p := range phrases {
		if !strings.Contains(bullet, p) {
			t.Errorf("the bullet does not say %q:\n%s", p, bullet)
		}
	}
}

func TestStaleMainGotcha(t *testing.T) {
	t.Parallel()
	t.Run("T-063 AC-1: a gotcha with make build says step, run and file take skills from the checkout above bin/ and the brief from the binary, not origin/main, so pull main and make build after a merge", func(t *testing.T) {
		b := staleMainBullet(t)
		mustSay(t, b,
			"checkout above the binary's `bin/`", // the plugin lookup
			"D-014",
			"steps built into the binary", // the brief
			"neither from `origin/main`",
			"behind `origin/main`",
			"old steps",
			"no warning",
			"pull `main` and run `make build`",
			"after anything merges",
		)
	})
	t.Run("T-063 AC-2: the gotcha names T-061's ship from a stale main that left #158 open, and the rebuild that shipped it", func(t *testing.T) {
		b := staleMainBullet(t)
		mustSay(t, b,
			"T-061",
			"2026-11-19",
			"BUG-019",
			"#158",
			"`in-progress`",
			"rebuilding `bin/factory`",
			"shipped it",
		)
	})
}

func git(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func TestStaleMainGotchaDiff(t *testing.T) {
	t.Parallel()
	t.Run("T-063 AC-3: T-063's branch changes only docs/gotchas.md and files under docs/work-items/T-063", func(t *testing.T) {
		if _, err := git(t, "rev-parse", "--verify", "--quiet", "origin/main"); err != nil {
			t.Skip("no origin/main in this checkout")
		}
		// Only T-063's own branch is held to the list: once it merges, its
		// commits are on origin/main and a later branch's diff is its own.
		mine, err := git(t, "log", "--format=%H", "--grep=T-063", "origin/main..HEAD")
		if err != nil {
			t.Fatal(err)
		}
		if mine == "" {
			t.Skip("HEAD has no T-063 commit that origin/main lacks")
		}
		names, err := git(t, "diff", "--name-only", "origin/main...HEAD")
		if err != nil {
			t.Fatal(err)
		}
		if names == "" {
			t.Fatal("the branch changes nothing; the gotcha is missing")
		}
		sawGotchas := false
		for _, f := range strings.Split(names, "\n") {
			switch {
			case f == "docs/gotchas.md":
				sawGotchas = true
			case strings.HasPrefix(f, "docs/work-items/T-063/") || f == "docs/work-items/T-063.md":
			default:
				t.Errorf("the branch changes %s, outside docs/gotchas.md and docs/work-items/T-063", f)
			}
		}
		if !sawGotchas {
			t.Error("the branch does not change docs/gotchas.md")
		}
	})
}
