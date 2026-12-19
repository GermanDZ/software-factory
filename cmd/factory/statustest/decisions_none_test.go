package statustest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// unjudgedRepo is a clone whose base holds the adapter yml and the given
// decision files (id → status, titled "Title of <id>"), and no owner
// verdict anywhere.
func unjudgedRepo(t *testing.T, yml string, decisions map[string]string) string {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	run := func(cwd string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = cwd
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	write(".claude/factory.yml", yml)
	write("README.md", "fixture\n")
	for id, status := range decisions {
		write("docs/decisions/"+id+".md", "# "+id+" — Title of "+id+"\n\n**Date**: 2026-11-01\n\n**status**: "+status+"\n\n**Decision**: something.\n")
	}
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "init")
	run(dir, "push", "-q", "origin", "main")
	return dir
}

// decisionsRun runs factory decisions offline in dir and fails on a
// non-zero exit.
func decisionsRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, stderr, code := factorytest.ShipRun(t, "", nil, append([]string{"--repo", dir, "--offline", "decisions"}, args...)...)
	if code != 0 {
		t.Fatalf("decisions %v: exit %d, stdout %q, stderr %s", args, code, out, stderr)
	}
	return out
}

const noneLine = "no decision judged in the owner's place"

func TestDecisionsNoneJudged(t *testing.T) {
	t.Parallel()
	t.Run("BUG-029 AC-1: with no owner verdict, factory decisions says none was judged in the owner's place and names each decision still proposed, exit 0", func(t *testing.T) {
		t.Parallel()
		for _, yml := range []string{
			"forge: none\ndecisions: docs/decisions\njudges: [owner]\n",
			// No owner judge runs: the decision still waits on the owner.
			"forge: none\ndecisions: docs/decisions\njudges: [tests]\n",
		} {
			dir := unjudgedRepo(t, yml, map[string]string{"D-1": "proposed", "D-2": "accepted", "D-10": "proposed"})
			out := decisionsRun(t, dir)
			lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
			if len(lines) != 3 || lines[0] != noneLine {
				t.Fatalf("%q: printed\n%s\nwant the no-decision line and two proposed lines", yml, out)
			}
			for i, id := range []string{"D-1", "D-10"} {
				f := strings.Fields(lines[i+1])
				if len(f) < 3 || f[0] != id || f[1] != "proposed" || strings.Join(f[2:], " ") != "Title of "+id {
					t.Errorf("%q: line %q, want %s proposed Title of %s", yml, lines[i+1], id, id)
				}
			}
			if strings.Contains(out, "D-2") {
				t.Errorf("%q: accepted D-2 is listed:\n%s", yml, out)
			}
			// With --since the dated line comes first, then the same rows.
			if got := decisionsRun(t, dir, "--since", "2026-11-20"); got != strings.Replace(out, noneLine, noneLine+" after 2026-11-20", 1) {
				t.Errorf("%q: --since 2026-11-20 printed\n%s\nwant the dated line and the same proposed lines as\n%s", yml, got, out)
			}
			if got := strings.TrimSpace(decisionsRun(t, dir, "--json")); got != "[]" {
				t.Errorf("%q: --json printed %q, want []", yml, got)
			}
		}
	})
	t.Run("BUG-029 AC-2: --since on or after every owner verdict's date says none was judged after that date, exit 0", func(t *testing.T) {
		t.Parallel()
		dir := judgedRepo(t) // the last verdict is dated 2026-11-25; D-3 waits on a person, not proposed
		for _, since := range []string{"2026-11-25", "2026-11-30"} {
			out := decisionsRun(t, dir, "--since", since)
			if want := noneLine + " after " + since + "\n"; out != want {
				t.Errorf("--since %s printed %q, want %q", since, out, want)
			}
		}
		// A date before the last verdict still lists rows and no such line.
		if out := decisionsRun(t, dir, "--since", "2026-11-24"); strings.Contains(out, noneLine) || !strings.HasPrefix(out, "D-3") {
			t.Errorf("--since 2026-11-24 printed %q", out)
		}
	})
	t.Run("BUG-029 AC-3: with no owner verdict and no proposed decision, factory decisions prints the no-decision line alone, exit 0", func(t *testing.T) {
		t.Parallel()
		for name, decisions := range map[string]map[string]string{
			"decided only": {"D-1": "accepted", "D-2": "superseded"},
			"no decisions": {},
		} {
			dir := unjudgedRepo(t, "forge: none\ndecisions: docs/decisions\njudges: [owner]\n", decisions)
			if out := decisionsRun(t, dir); out != noneLine+"\n" {
				t.Errorf("%s: printed %q, want %q", name, out, noneLine+"\n")
			}
		}
	})
}
