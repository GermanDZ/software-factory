package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"
)

// The helpers here are prefixed tools*, and the file has no TestMain, so it
// sits beside other test files of this package without clashing.

func toolsGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func toolsWrite(t *testing.T, dir, path, body string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// toolsBinary builds the real factory binary into a temp directory.
func toolsBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "factory")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// claimScript appends its arguments, one line per run, to claimed.txt in
// the directory it runs in.
const claimScript = "#!/bin/sh\nprintf '%s\\n' \"$*\" >> claimed.txt\n"

// toolsRepo: a bare origin and a clone holding T-1 (unclaimed), T-2
// (claimed by a pushed branch named branch), bin/claim and, on origin/main,
// an adapter whose tools: map is toolsYAML.
func toolsRepo(t *testing.T, toolsYAML, branch string) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "w")
	toolsGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	toolsGit(t, root, "clone", "-q", up, dir)
	toolsGit(t, dir, "config", "user.email", "t@example.com")
	toolsGit(t, dir, "config", "user.name", "t")
	for _, id := range []string{"T-1", "T-2"} {
		toolsWrite(t, dir, "docs/work-items/"+id+".md", "---\nid: "+id+"\ntitle: x\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n", 0o644)
	}
	toolsWrite(t, dir, "bin/claim", claimScript, 0o755)
	toolsWrite(t, dir, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\n"+toolsYAML, 0o644)
	toolsGit(t, dir, "add", "-A")
	toolsGit(t, dir, "commit", "-qm", "init")
	toolsGit(t, dir, "push", "-q", "origin", "main")
	toolsGit(t, dir, "switch", "-q", "-c", branch)
	toolsWrite(t, dir, "docs/work-items/T-2.md", "---\nid: T-2\ntitle: x\nstatus: in-progress\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n", 0o644)
	toolsGit(t, dir, "commit", "-qam", "claim T-2")
	toolsGit(t, dir, "push", "-q", "origin", branch)
	toolsGit(t, dir, "switch", "-q", "main")
	return dir
}

// toolsRun runs the binary in dir and returns stdout, stderr and the error.
func toolsRun(bin, dir string, args ...string) (string, string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func toolsRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func TestTools(t *testing.T) {
	bin := toolsBinary(t)

	t.Run("T-011 AC-2: an adapter override renders in the brief and runs instead of the built-in", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  claim: \"bin/claim {id}\"\n  noop: \"bin/claim {id}\"\n", "feat/T-2-x")

		// The brief: the adapter as origin/main holds it, the engine of the clone.
		show := exec.Command("git", "show", "origin/main:"+adapter.DefaultPath)
		show.Dir = dir
		raw, err := show.Output()
		if err != nil {
			t.Fatal(err)
		}
		a, err := adapter.Parse(raw, "origin/main:"+adapter.DefaultPath)
		if err != nil {
			t.Fatal(err)
		}
		e, err := state.New(dir, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		st := steps.Step{Step: "x", Skill: "sf-x", Body: "Run {{tool \"claim\"}}."}
		got, err := st.Render(brief.Ctx(e, "T-1"))
		if err != nil {
			t.Fatal(err)
		}
		if got != "Run `bin/claim T-1`." {
			t.Errorf("brief renders %q, want Run `bin/claim T-1`.", got)
		}

		// The binary runs the override.
		if out, errs, err := toolsRun(bin, dir, "--offline", "claim", "T-1"); err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "claimed.txt")); got != "T-1\n" {
			t.Errorf("after factory claim T-1, claimed.txt holds %q, want T-1", got)
		}
		out, errs, err := toolsRun(bin, dir, "--offline", "noop", "T-1")
		if err != nil {
			t.Fatalf("factory noop T-1: %v\n%s%s", err, out, errs)
		}
		if strings.Contains(out+errs, "nothing to do") {
			t.Errorf("the built-in noop ran despite the override:\n%s%s", out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "claimed.txt")); got != "T-1\nT-1\n" {
			t.Errorf("after factory noop T-1, claimed.txt holds %q, want the override's second run", got)
		}
	})

	t.Run("the built-in noop runs without an override; a bad or unknown id runs nothing", func(t *testing.T) {
		dir := toolsRepo(t, "", "feat/T-2-x")
		out, errs, err := toolsRun(bin, dir, "--offline", "noop", "T-1")
		if err != nil {
			t.Fatalf("factory noop T-1: %v\n%s%s", err, out, errs)
		}
		if out != "noop T-1: nothing to do (ready)\n" {
			t.Errorf("factory noop T-1 printed %q", out)
		}
		for _, id := range []string{"T-1;x", "T-99"} {
			out, errs, err := toolsRun(bin, dir, "--offline", "noop", id)
			if err == nil {
				t.Errorf("factory noop %q succeeded: %s", id, out)
			}
			if out != "" || !strings.Contains(errs, "factory: tool noop:") {
				t.Errorf("factory noop %q printed %q, %q", id, out, errs)
			}
		}
		if _, errs, err := toolsRun(bin, dir, "--offline", "noop"); err == nil || !strings.Contains(errs, "usage: factory noop <ID>") {
			t.Errorf("factory noop with no id: %v %q", err, errs)
		}
		if _, errs, err := toolsRun(bin, dir, "--offline", "nosuch", "T-1"); err == nil || !strings.Contains(errs, `unknown command "nosuch"`) {
			t.Errorf("an unknown tool: %v %q", err, errs)
		}
	})

	t.Run("an override runs in the item's worktree when it exists, with the FACTORY_ variables", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  claim: \"bin/claim {id} {branch} {base} {items_dir}\"\n  envy: 'printf \"%s|%s|%s|%s|%s\\n\" \"$FACTORY_ID\" \"$FACTORY_BRANCH\" \"$FACTORY_BASE\" \"$FACTORY_ITEMS_DIR\" \"$FACTORY_REPO\" > env.txt'\n", "feat/T-2-x")
		wt := filepath.Join(filepath.Dir(dir), "w-worktrees", "T-2")
		toolsGit(t, dir, "worktree", "add", "-q", wt, "feat/T-2-x")
		if out, errs, err := toolsRun(bin, dir, "--offline", "claim", "T-2"); err != nil {
			t.Fatalf("factory claim T-2: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(wt, "claimed.txt")); got != "T-2 feat/T-2-x origin/main docs/work-items\n" {
			t.Errorf("the worktree's claimed.txt holds %q", got)
		}
		if _, err := os.Stat(filepath.Join(dir, "claimed.txt")); err == nil {
			t.Error("the override ran in the repository root, not the worktree")
		}
		if out, errs, err := toolsRun(bin, dir, "--offline", "envy", "T-2"); err != nil {
			t.Fatalf("factory envy T-2: %v\n%s%s", err, out, errs)
		}
		abs, _ := filepath.EvalSymlinks(dir)
		got := strings.TrimSpace(toolsRead(t, filepath.Join(wt, "env.txt")))
		parts := strings.Split(got, "|")
		if len(parts) != 5 || parts[0] != "T-2" || parts[1] != "feat/T-2-x" || parts[2] != "origin/main" || parts[3] != "docs/work-items" {
			t.Fatalf("env.txt holds %q", got)
		}
		if repo, _ := filepath.EvalSymlinks(parts[4]); repo != abs {
			t.Errorf("FACTORY_REPO is %q, want %q", parts[4], abs)
		}
	})

	t.Run("a branch name holding shell is refused before anything runs, quoted or not", func(t *testing.T) {
		evil := "feat/T-2-$(touch${IFS}pwned)"
		dir := toolsRepo(t, "tools:\n  bare: \"bin/claim {branch}\"\n  dq: 'bin/claim \"{branch}\"'\n  sq: \"bin/claim '{branch}'\"\n  envy: 'printf \"%s\\n\" \"$FACTORY_BRANCH\" > env.txt'\n  idonly: \"bin/claim {id}\"\n", evil)
		for _, tool := range []string{"bare", "dq", "sq"} {
			out, errs, err := toolsRun(bin, dir, "--offline", tool, "T-2")
			if err == nil {
				t.Errorf("factory %s T-2 ran with branch %q: %s", tool, evil, out)
			}
			if !strings.Contains(errs, "factory: tool "+tool+":") || !strings.Contains(errs, "{branch}") {
				t.Errorf("factory %s T-2 said %q", tool, errs)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
			t.Fatal("the branch name ran as shell: pwned exists")
		}
		if got := toolsRead(t, filepath.Join(dir, "claimed.txt")); got != "" {
			t.Errorf("a refused override ran: claimed.txt holds %q", got)
		}
		// Through the environment, the same name is only data.
		if out, errs, err := toolsRun(bin, dir, "--offline", "envy", "T-2"); err != nil {
			t.Fatalf("factory envy T-2: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "env.txt")); got != evil+"\n" {
			t.Errorf("FACTORY_BRANCH reached the tool as %q, want %q", got, evil)
		}
		if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
			t.Fatal("FACTORY_BRANCH ran as shell: pwned exists")
		}
		// The brief shows the placeholder, never the spliced value.
		show := exec.Command("git", "show", "origin/main:"+adapter.DefaultPath)
		show.Dir = dir
		raw, err := show.Output()
		if err != nil {
			t.Fatal(err)
		}
		a, err := adapter.Parse(raw, "x")
		if err != nil {
			t.Fatal(err)
		}
		e, err := state.New(dir, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := steps.Step{Step: "x", Body: `{{tool "dq"}}`}.Render(brief.Ctx(e, "T-2"))
		if err != nil {
			t.Fatal(err)
		}
		if got != "`bin/claim \"{branch}\"`" {
			t.Errorf("the brief renders %q", got)
		}
		// An unclaimed item has no branch: a {branch} override is refused.
		if _, errs, err := toolsRun(bin, dir, "--offline", "bare", "T-1"); err == nil || !strings.Contains(errs, "no branch claims T-1") {
			t.Errorf("factory bare T-1 with no branch: %v %q", err, errs)
		}
		if out, errs, err := toolsRun(bin, dir, "--offline", "idonly", "T-1"); err != nil {
			t.Errorf("factory idonly T-1: %v\n%s%s", err, out, errs)
		}
	})
}
