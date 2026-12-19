package claimtest

import (
	"bytes"
	"debug/buildinfo"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// verModule copies this module's working tree (tracked and untracked files
// git does not ignore) into a fresh git repository, commits it and tags the
// commit v1.2.3, so a plain go build there embeds a known module version.
// Go stamps no VCS information in a git worktree, whose .git is a file, so
// the checkout the test runs in cannot be built directly (gotchas.md).
func verModule(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	ls := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	dir := t.TempDir()
	for _, name := range bytes.Split(bytes.TrimRight(out, "\x00"), []byte{0}) {
		b, err := os.ReadFile(filepath.Join(root, string(name)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // tracked but deleted in the working tree
		}
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, string(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitfixture.Init(t, dir)
	for _, args := range [][]string{
		{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "copy"},
		{"-c", "tag.gpgsign=false", "tag", "v1.2.3"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// verBuild builds the real binary from the module at dir with the given extra
// go build flags into a temp directory and returns its path.
func verBuild(t *testing.T, dir string, flags ...string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "factory")
	args := append([]string{"build"}, flags...)
	args = append(args, "-o", bin, "./cmd/factory")
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, out)
	}
	return bin
}

// verRun runs `<bin> version` from an empty directory outside any repository,
// so the command is shown to need no adapter, and returns its stdout.
func verRun(t *testing.T, bin string) string {
	t.Helper()
	cmd := exec.Command(bin, "version")
	cmd.Dir = t.TempDir()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s version: %v\n%s", bin, err, stderr.String())
	}
	return string(out)
}

func TestVersion(t *testing.T) {
	t.Parallel()
	t.Run("T-005 AC-1: factory version prints the ldflags version, else the module version, else dev", func(t *testing.T) {
		mod := verModule(t)
		t.Run("ldflags win over the module version", func(t *testing.T) {
			bin := verBuild(t, mod, "-ldflags", "-X main.version=v9.8.7-test")
			if got := verRun(t, bin); got != "v9.8.7-test\n" {
				t.Errorf("version = %q, want %q", got, "v9.8.7-test\n")
			}
		})
		t.Run("the module version from a plain build", func(t *testing.T) {
			bin := verBuild(t, mod)
			info, err := buildinfo.ReadFile(bin)
			if err != nil {
				t.Fatal(err)
			}
			if info.Main.Version != "v1.2.3" {
				t.Fatalf("go build embedded module version %q, want v1.2.3 from the tag", info.Main.Version)
			}
			if got := verRun(t, bin); got != "v1.2.3\n" {
				t.Errorf("version = %q, want %q", got, "v1.2.3\n")
			}
		})
		t.Run("dev with neither", func(t *testing.T) {
			bin := verBuild(t, mod, "-buildvcs=false")
			if got := verRun(t, bin); got != "dev\n" {
				t.Errorf("version = %q, want %q", got, "dev\n")
			}
		})
	})
}
