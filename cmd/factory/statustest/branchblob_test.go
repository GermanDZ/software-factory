package statustest

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// T-067: the overlay starts no git diff for a branch whose copy of the
// item its name carries is the base's blob. bbBaseline is how many git
// processes factory status --all --offline started on bbRepo(t, false,
// false) at origin/main 2047821aed43656ef697146446d5f6f33a1be19f, before
// the change; testdata/branchblob/*.golden hold what that sha's binary
// printed on bbRepo(t, true, false) and bbRepo(t, false, true). Regenerate
// them (only with that sha's code) with
// go test ./cmd/factory/statustest -run TestBranchBlob -update-branchblob.
const bbBaseline = 54

var updateBranchBlob = flag.Bool("update-branchblob", false, "rewrite testdata/branchblob/*.golden from the binary under test")

// bbItem is a feature item's file.
func bbItem(id, status, title string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nstatus: " + status + "\nkind: feature\npriority: medium\nmilestone: M1\nacceptance:\n  - \"AC-1 something\"\n---\n\n# " + id + "\n"
}

// bbBroken is an item file whose frontmatter does not parse.
func bbBroken(id string) string { return "---\nid: " + id + "\nstatus: [\n---\n" }

// bbRepo is a fixture made from scratch with pinned dates. Its base holds
// T-1 to T-10 done, T-20 and T-22 pending and T-23 broken, and ten pushed
// branches named after an item whose copy of that item is the base's blob:
// five merged (T-1 to T-5), three that changed only code (T-6 to T-8) and
// two that edited the item and reverted it (T-9, T-10), plus wip/notes,
// which carries no id. extra adds four branches whose item differs from
// the base's: T-20's status edited, T-21 filed, T-22 broken and T-23
// mended. broken adds T-30, edited to the same broken bytes on the base
// and on feat/T-30-x after they split from a merge-base where it parsed.
func bbRepo(t *testing.T, extra, broken bool) string {
	t.Helper()
	root := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), gcDate...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	origin, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	gitfixture.Init(t, dir, "-b", "main")
	run(dir, "remote", "add", "origin", origin)
	itemPath := func(id string) string { return "docs/work-items/" + id + ".md" }
	write(t, dir, ".claude/factory.yml", "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\njudges: [questions, tests]\n")
	write(t, dir, "src/thing.go", "package src\n")
	for n := 1; n <= 10; n++ {
		id := fmt.Sprintf("T-%d", n)
		write(t, dir, itemPath(id), bbItem(id, "pending", id+" title"))
	}
	write(t, dir, itemPath("T-20"), bbItem("T-20", "pending", "T-20 title"))
	write(t, dir, itemPath("T-22"), bbItem("T-22", "pending", "T-22 title"))
	write(t, dir, itemPath("T-23"), bbBroken("T-23"))
	if broken {
		write(t, dir, itemPath("T-30"), bbItem("T-30", "pending", "T-30 title"))
	}
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "init")
	run(dir, "push", "-q", "origin", "main")

	// T-1 to T-5: shipped on their branches and merged.
	for n := 1; n <= 5; n++ {
		id := fmt.Sprintf("T-%d", n)
		br := "feat/" + id + "-merged"
		run(dir, "switch", "-q", "-c", br, "main")
		write(t, dir, itemPath(id), bbItem(id, "done", id+" title"))
		write(t, dir, "src/"+id+".go", "package src\n")
		run(dir, "add", "-A")
		run(dir, "commit", "-qm", "feat("+id+"): ship")
		run(dir, "push", "-q", "origin", br)
		run(dir, "switch", "-q", "main")
		run(dir, "merge", "-q", "--no-ff", "-m", "merge "+br, br)
	}
	// T-6 to T-10: done on the base.
	for n := 6; n <= 10; n++ {
		id := fmt.Sprintf("T-%d", n)
		write(t, dir, itemPath(id), bbItem(id, "done", id+" title"))
	}
	run(dir, "commit", "-qam", "done: T-6 to T-10")
	// T-6 to T-8: a branch that changed only code.
	for n := 6; n <= 8; n++ {
		id := fmt.Sprintf("T-%d", n)
		br := "chore/" + id + "-code"
		run(dir, "switch", "-q", "-c", br, "main")
		write(t, dir, "src/"+id+".go", "package src\n")
		run(dir, "add", "-A")
		run(dir, "commit", "-qm", "chore("+id+"): code")
		run(dir, "push", "-q", "origin", br)
		run(dir, "switch", "-q", "main")
	}
	// T-9, T-10: the item edited and the edit reverted.
	for n := 9; n <= 10; n++ {
		id := fmt.Sprintf("T-%d", n)
		br := "docs/" + id + "-revert"
		run(dir, "switch", "-q", "-c", br, "main")
		write(t, dir, itemPath(id), bbItem(id, "done", id+" retitled"))
		run(dir, "commit", "-qam", "docs("+id+"): retitle")
		run(dir, "revert", "--no-edit", "HEAD")
		run(dir, "push", "-q", "origin", br)
		run(dir, "switch", "-q", "main")
	}
	// wip/notes: a branch named after no item.
	run(dir, "switch", "-q", "-c", "wip/notes", "main")
	write(t, dir, "notes.txt", "notes\n")
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "wip")
	run(dir, "push", "-q", "origin", "wip/notes")
	run(dir, "switch", "-q", "main")

	if extra {
		branch := func(br, id, body string) {
			run(dir, "switch", "-q", "-c", br, "main")
			write(t, dir, itemPath(id), body)
			run(dir, "add", "-A")
			run(dir, "commit", "-qm", "docs("+id+"): "+br)
			run(dir, "push", "-q", "origin", br)
			run(dir, "switch", "-q", "main")
		}
		branch("feat/T-20-edit", "T-20", bbItem("T-20", "in-progress", "T-20 title"))
		branch("feat/T-21-new", "T-21", bbItem("T-21", "pending", "T-21 title"))
		branch("feat/T-22-break", "T-22", bbBroken("T-22"))
		branch("feat/T-23-mend", "T-23", bbItem("T-23", "pending", "T-23 title"))
	}
	if broken {
		run(dir, "switch", "-q", "-c", "feat/T-30-x", "main")
		write(t, dir, itemPath("T-30"), bbBroken("T-30"))
		run(dir, "commit", "-qam", "docs(T-30): on the branch")
		run(dir, "push", "-q", "origin", "feat/T-30-x")
		run(dir, "switch", "-q", "main")
		write(t, dir, itemPath("T-30"), bbBroken("T-30"))
		run(dir, "commit", "-qam", "docs(T-30): on the base")
	}
	write(t, dir, "src/later.go", "package src\n")
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "later")
	run(dir, "push", "-q", "origin", "main")
	run(dir, "fetch", "-q", "origin")
	run(dir, "remote", "set-head", "origin", "main")
	return dir
}

// bbOut is a run as a golden file holds it: the exit status, stdout and
// stderr, with the fixture's directory written $ROOT.
func bbOut(dir string, r gcResult) string {
	code := 0
	if ee, ok := r.err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if r.err != nil {
		code = -1
	}
	s := fmt.Sprintf("exit: %d\n--- stdout\n%s--- stderr\n%s", code, r.stdout, r.stderr)
	root := filepath.Dir(dir)
	if real, err := filepath.EvalSymlinks(root); err == nil {
		s = strings.ReplaceAll(s, real, "$ROOT")
	}
	return strings.ReplaceAll(s, root, "$ROOT")
}

// bbDone says whether this repository's history holds T-067 done. Until
// then a brief is compared whole; after, only up to its "## The step", the
// part the engine derives, so a later change to a step's text or the
// brief's layout is not this test's to hold (T-061's checks read the done
// commit for the same reason).
func bbDone(t *testing.T) bool {
	t.Helper()
	cmd := exec.Command("git", "log", "-1", "--format=%H", "-G", "^status: done", "--", "docs/work-items/T-067.md")
	cmd.Dir = filepath.Join("..", "..", "..")
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// bbDerived is a brief's text before its "## The step".
func bbDerived(s string) string {
	before, _, _ := strings.Cut(s, "\n## The step\n")
	return before
}

// bbGolden compares got with testdata/branchblob/name.golden, or writes
// it under -update-branchblob; edit, when set, turns the golden into what
// this code prints.
func bbGolden(t *testing.T, name, got string, edit func(string) string) {
	t.Helper()
	if strings.Contains(name, "brief") && !*updateBranchBlob && bbDone(t) {
		inner := edit
		edit = func(want string) string {
			if inner != nil {
				want = inner(want)
			}
			return bbDerived(want)
		}
		got = bbDerived(got)
	}
	golden := filepath.Join("testdata", "branchblob", name+".golden")
	if *updateBranchBlob {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	want := string(b)
	if edit != nil {
		want = edit(want)
	}
	if got != want {
		t.Errorf("output differs from %s:\ngot:\n%s\nwant:\n%s", golden, got, want)
	}
}

// bbCommands are the commands AC-2 and AC-3 compare: status, next, and the
// brief of each item named.
func bbCommands(ids ...string) [][]string {
	cmds := [][]string{{"status", "--all"}, {"next"}}
	for _, id := range ids {
		cmds = append(cmds, []string{"brief", id})
	}
	return cmds
}

func TestBranchBlob(t *testing.T) {
	t.Parallel()
	t.Run("T-067 AC-1: factory status --all --offline starts no git diff for ten branches whose item file is the base's, and fewer git processes than at origin/main", func(t *testing.T) {
		dir := bbRepo(t, false, false)
		r := gcExec(t, dir, "status", "--all")
		if r.err != nil {
			t.Fatalf("factory status: %v\n%s", r.err, r.stderr)
		}
		t.Logf("%d git processes:\n%s", len(r.calls), strings.Join(r.calls, "\n"))
		if *updateBranchBlob {
			t.Logf("baseline: %d git processes", len(r.calls))
			return
		}
		for _, c := range r.calls {
			if strings.HasPrefix(c, "diff ") || strings.Contains(c, " diff ") {
				t.Errorf("a git diff process: git %s", c)
			}
		}
		if len(r.calls) >= bbBaseline {
			t.Errorf("%d git processes, want fewer than %d (origin/main's)", len(r.calls), bbBaseline)
		}
		// The fixture is what the criterion says: the ten branches are
		// there, so the count has something to skip.
		for _, id := range []string{"T-1", "T-5", "T-6", "T-8", "T-9", "T-10"} {
			if !strings.Contains(r.stdout, id+" ") {
				t.Errorf("status names no %s:\n%s", id, r.stdout)
			}
		}
	})
	t.Run("T-067 AC-2: status, next and brief print what origin/main's binary printed for branches whose item file differs from the base's", func(t *testing.T) {
		dir := bbRepo(t, true, false)
		for _, args := range bbCommands("T-20", "T-21", "T-22", "T-23") {
			got := bbOut(dir, gcExec(t, dir, args...))
			bbGolden(t, "ac2-"+bbName(args), got, nil)
		}
	})
	t.Run("T-067 AC-3: a broken item file that is the base's blob on its branch names the base's path, the state and next unchanged", func(t *testing.T) {
		dir := bbRepo(t, false, true)
		const was, now = "origin/feat/T-30-x:docs/work-items/T-30.md: ", "docs/work-items/T-30.md: "
		named := false
		for _, args := range bbCommands("T-30") {
			got := bbOut(dir, gcExec(t, dir, args...))
			bbGolden(t, "ac3-"+bbName(args), got, func(want string) string {
				if strings.Contains(want, was) {
					named = true
				}
				return strings.ReplaceAll(want, was, now)
			})
		}
		if !*updateBranchBlob && !named {
			t.Errorf("no golden names %q: the fixture no longer makes origin/main name the branch's path", was)
		}
	})
}

// bbName is a command's golden file name: status --all is status-all.
func bbName(args []string) string {
	return strings.NewReplacer(" --", "-", " ", "-").Replace(strings.Join(args, " "))
}
