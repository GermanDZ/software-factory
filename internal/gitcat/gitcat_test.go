package gitcat

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReader(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{"d/a b.md": "one\n", "d/b.md": "", "top.txt": "top", "d/ lead": "x", "d/trail ": "yy"} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-qm", "init")
	head := git("rev-parse", "HEAD")

	r := New(dir)
	t.Run("a blob, an empty blob and a path with a space read as git cat-file prints them", func(t *testing.T) {
		for name, want := range map[string]string{"main:d/a b.md": "one\n", "main:d/b.md": "", "HEAD:top.txt": "top"} {
			obj, ok, err := r.Read(name)
			if err != nil || !ok || obj.Type != "blob" || string(obj.Body) != want {
				t.Errorf("%s: %+v %v %v, want blob %q", name, obj, ok, err, want)
			}
			if sha := git("rev-parse", name); obj.SHA != sha {
				t.Errorf("%s: sha %s, git says %s", name, obj.SHA, sha)
			}
		}
	})
	t.Run("ref^{commit} is the commit, and a missing or unusable name is not found, the reader still working after it", func(t *testing.T) {
		obj, ok, err := r.Read("main^{commit}")
		if err != nil || !ok || obj.Type != "commit" || obj.SHA != head {
			t.Errorf("main^{commit}: %+v %v %v, want commit %s", obj, ok, err, head)
		}
		for _, name := range []string{"main:nope", "nope^{commit}", "HEAD:top.txt\nHEAD:top.txt", ""} {
			if _, ok, err := r.Read(name); ok || err != nil {
				t.Errorf("%q: found %v, err %v", name, ok, err)
			}
		}
		if _, ok, _ := r.Read("HEAD:top.txt"); !ok {
			t.Errorf("the reader fails after a missing name")
		}
	})
	t.Run("a tree lists its entries with their shas; a blob is not a tree", func(t *testing.T) {
		es, ok, err := r.Tree("main:d")
		if err != nil || !ok || len(es) != 4 || es[0].Name != " lead" || es[1].Name != "a b.md" || es[2].Name != "b.md" || es[1].SHA != git("rev-parse", "main:d/a b.md") {
			t.Errorf("main:d: %+v %v %v", es, ok, err)
		}
		if _, ok, err := r.Tree("main:top.txt"); ok || err != nil {
			t.Errorf("a blob read as a tree: %v %v", ok, err)
		}
	})
	t.Run("Info gives the sha, type and size with no content", func(t *testing.T) {
		obj, ok, err := r.Info("main:d/a b.md")
		if err != nil || !ok || obj.Type != "blob" || obj.Size != 4 || obj.Body != nil || obj.SHA != git("rev-parse", "main:d/a b.md") {
			t.Errorf("Info: %+v %v %v", obj, ok, err)
		}
	})
	t.Run("a name with a leading or trailing space reads the file of that name", func(t *testing.T) {
		if obj, ok, err := r.Read("main:d/ lead"); err != nil || !ok || string(obj.Body) != "x" {
			t.Errorf("leading space: %+v %v %v", obj, ok, err)
		}
		if obj, ok, err := r.Read("main:d/trail "); err != nil || !ok || string(obj.Body) != "yy" {
			t.Errorf("trailing space: %+v %v %v", obj, ok, err)
		}
	})
	t.Run("the process stops after Close and after Idle with no read, and a later read starts another that sees a new commit", func(t *testing.T) {
		if !r.Running() {
			t.Fatal("no process after reads")
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if r.Running() {
			t.Fatal("a process after Close")
		}
		git("commit", "-q", "--allow-empty", "-m", "two")
		obj, ok, err := r.Info("main^{commit}")
		if err != nil || !ok || obj.SHA != git("rev-parse", "HEAD") || obj.SHA == head {
			t.Errorf("after Close: %+v %v %v, want the new commit", obj, ok, err)
		}
		deadline := time.Now().Add(Idle + 3*time.Second)
		for r.Running() && time.Now().Before(deadline) {
			time.Sleep(100 * time.Millisecond)
		}
		if r.Running() {
			t.Errorf("the process still runs %s after the last read", Idle+3*time.Second)
		}
	})
}
