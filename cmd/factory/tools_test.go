package main

import (
	"bytes"
	"encoding/json"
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

// The helpers here are prefixed tools*, so they sit beside main_test.go's
// without clashing; the binary is the one main_test.go's TestMain builds.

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

// toolsRunPath is toolsRun with dir first on the binary's PATH.
func toolsRunPath(bin, dir, pathDir string, args ...string) (string, string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+pathDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

// toolsPathDir is a fresh directory holding the given executables, name to
// script body.
func toolsPathDir(t *testing.T, scripts map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, body := range scripts {
		toolsWrite(t, d, name, body, 0o755)
	}
	return d
}

// toolsEngine is the engine of the clone dir, with the adapter as its
// origin/main holds it, as factory reads it.
func toolsEngine(t *testing.T, dir string) *state.Engine {
	t.Helper()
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
	return e
}

// toolsListed is factory tools --json, by name.
type toolsListed struct {
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	Runs       string   `json:"runs"`
	Overrides  []string `json:"overrides"`
	ShadowedBy string   `json:"shadowed_by"`
}

func toolsList(t *testing.T, bin, dir, pathDir string) map[string]toolsListed {
	t.Helper()
	out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "tools", "--json")
	if err != nil {
		t.Fatalf("factory tools --json: %v\n%s%s", err, out, errs)
	}
	var list []toolsListed
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatalf("factory tools --json is not a JSON list: %v\n%s", err, out)
	}
	got := map[string]toolsListed{}
	for _, l := range list {
		if _, dup := got[l.Name]; dup {
			t.Errorf("factory tools lists %s twice", l.Name)
		}
		got[l.Name] = l
	}
	return got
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
	t.Parallel()
	t.Run("T-011 AC-2: an adapter override renders in the brief and runs instead of the built-in", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  claim: \"bin/claim {id}\"\n  noop: \"bin/claim {id}\"\n", "feat/T-2-x")

		// The brief: the adapter as origin/main holds it, the engine of the clone.
		st := steps.Step{Step: "x", Skill: "sf-x", Body: "Run {{tool \"claim\"}}."}
		got, err := st.Render(brief.Ctx(toolsEngine(t, dir), "T-1"))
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
		if got := toolsRead(t, filepath.Join(wt, "claimed.txt")); got != "T-2 feat/T-2-x refs/remotes/origin/main docs/work-items\n" {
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
		if len(parts) != 5 || parts[0] != "T-2" || parts[1] != "feat/T-2-x" || parts[2] != "refs/remotes/origin/main" || parts[3] != "docs/work-items" {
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
		got, err := steps.Step{Step: "x", Body: `{{tool "dq"}}`}.Render(brief.Ctx(toolsEngine(t, dir), "T-2"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(got, "`bin/claim \"{branch}\"` (refused:") || strings.Contains(got, "touch") {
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

	// helloScript appends its arguments and $FACTORY_ID to hello.txt in
	// the directory it runs in.
	const helloScript = "#!/bin/sh\nprintf '%s|%s\\n' \"$*\" \"$FACTORY_ID\" >> hello.txt\n"

	t.Run("T-011 AC-3: a factory-tool executable on the path is listed and runs for {{tool}} with the item id", func(t *testing.T) {
		dir := toolsRepo(t, "", "feat/T-2-x")
		pathDir := toolsPathDir(t, map[string]string{"factory-tool-hello": helloScript})
		hello := filepath.Join(pathDir, "factory-tool-hello")

		out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "tools")
		if err != nil {
			t.Fatalf("factory tools: %v\n%s%s", err, out, errs)
		}
		var row []string
		for _, l := range strings.Split(out, "\n") {
			if f := strings.Fields(l); len(f) > 0 && f[0] == "hello" {
				row = f
			}
		}
		if len(row) < 3 || row[1] != "path" || row[2] != hello {
			t.Errorf("factory tools does not list hello from the path as %s:\n%s", hello, out)
		}

		// The brief names the tool, not the file: it is read from git.
		got, err := steps.Step{Step: "x", Body: `{{tool "hello"}}`}.Render(brief.Ctx(toolsEngine(t, dir), "T-1"))
		if err != nil {
			t.Fatal(err)
		}
		if got != "`factory hello T-1`" {
			t.Fatalf("the brief renders %q, want `factory hello T-1`", got)
		}
		words := strings.Fields(strings.Trim(got, "`"))
		out, errs, err = toolsRunPath(bin, dir, pathDir, append([]string{"--offline"}, words[1:]...)...)
		if err != nil {
			t.Fatalf("%s: %v\n%s%s", got, err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "hello.txt")); got != "T-1|T-1\n" {
			t.Errorf("factory hello T-1 left hello.txt holding %q, want the id as its one argument and $FACTORY_ID", got)
		}

		// A path tool takes no shell: an id is checked first, and the
		// branch reaches it only as data.
		if _, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "hello", "T-1;x"); err == nil || !strings.Contains(errs, "factory: tool hello:") {
			t.Errorf("factory hello 'T-1;x': %v %q", err, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "hello.txt")); got != "T-1|T-1\n" {
			t.Errorf("a refused id ran the path tool: hello.txt holds %q", got)
		}
		// Without the directory on the path, there is no such tool.
		if _, errs, err := toolsRun(bin, dir, "--offline", "hello", "T-1"); err == nil || !strings.Contains(errs, `unknown command "hello"`) {
			t.Errorf("factory hello T-1 with nothing on the path: %v %q", err, errs)
		}
	})

	t.Run("T-011 AC-4: factory tools lists every tool with where it comes from", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  claim: \"bin/claim {id}\"\n", "feat/T-2-x")
		statusRan := filepath.Join(t.TempDir(), "status-ran")
		pathDir := toolsPathDir(t, map[string]string{
			"factory-tool-hello":  helloScript,
			"factory-tool-status": "#!/bin/sh\ntouch " + statusRan + "\n",
		})
		got := toolsList(t, bin, dir, pathDir)
		for name, want := range map[string]string{"noop": "built-in", "claim": "adapter", "hello": "path", "status": "path"} {
			if got[name].Source != want {
				t.Errorf("factory tools gives %s from %q, want %s (all: %+v)", name, got[name].Source, want, got)
			}
		}
		if got["claim"].Runs != "bin/claim {id}" || got["hello"].Runs != filepath.Join(pathDir, "factory-tool-hello") {
			t.Errorf("factory tools says claim runs %q and hello %q", got["claim"].Runs, got["hello"].Runs)
		}
		for _, name := range []string{"noop", "hello"} {
			if got[name].ShadowedBy != "" || len(got[name].Overrides) != 0 {
				t.Errorf("%s is listed as hiding %v or shadowed by %q", name, got[name].Overrides, got[name].ShadowedBy)
			}
		}
		// claim is a built-in (T-012), which the adapter's claim hides.
		if c := got["claim"]; c.ShadowedBy != "" || len(c.Overrides) != 1 || c.Overrides[0] != "built-in" {
			t.Errorf("the adapter's claim is listed as hiding %v, shadowed by %q; want it to override the built-in", c.Overrides, c.ShadowedBy)
		}
		if got["status"].ShadowedBy != "factory status" {
			t.Errorf("factory-tool-status is not listed as shadowed by factory status: %+v", got["status"])
		}
		out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "tools")
		if err != nil || !strings.Contains(out, "shadowed by factory status") {
			t.Errorf("the table does not say status is shadowed: %v\n%s%s", err, out, errs)
		}

		// factory's own command still runs; the tool never does.
		out, errs, err = toolsRunPath(bin, dir, pathDir, "--offline", "status")
		if err != nil || !strings.HasPrefix(out, "ID") || !strings.Contains(out, "T-2") {
			t.Errorf("factory status with a factory-tool-status on the path: %v\n%s%s", err, out, errs)
		}
		if _, err := os.Stat(statusRan); err == nil {
			t.Error("factory-tool-status ran instead of factory status")
		}
		// Listing writes nothing.
		st := exec.Command("git", "status", "--porcelain")
		st.Dir = dir
		if b, err := st.Output(); err != nil || len(b) != 0 {
			t.Errorf("factory tools left the checkout changed: %v %q", err, b)
		}
	})

	t.Run("a tool says what it hides: the adapter over the path over the built-in, the first path directory first", func(t *testing.T) {
		dir := toolsRepo(t, "tools:\n  hello: 'printf \"adapter\\n\" > hello.txt'\n", "feat/T-2-x")
		first := toolsPathDir(t, map[string]string{
			"factory-tool-noop":    "#!/bin/sh\nprintf 'path %s\\n' \"$1\" > noop.txt\n",
			"factory-tool-hello":   helloScript,
			"factory-tool-Bad":     helloScript,
			"factory-tool-":        helloScript,
			"factory-tool-notexec": "",
		})
		if err := os.Chmod(filepath.Join(first, "factory-tool-notexec"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(first, "factory-tool-adir"), 0o755); err != nil {
			t.Fatal(err)
		}
		second := toolsPathDir(t, map[string]string{"factory-tool-noop": "#!/bin/sh\necho second > noop.txt\n"})
		pathDir := first + string(os.PathListSeparator) + "relative" + string(os.PathListSeparator) + second
		toolsWrite(t, dir, "relative/factory-tool-cwd", helloScript, 0o755)

		got := toolsList(t, bin, dir, pathDir)
		if l := got["noop"]; l.Source != "path" || l.Runs != filepath.Join(first, "factory-tool-noop") || strings.Join(l.Overrides, ",") != "built-in" {
			t.Errorf("noop: %+v, want the first directory's, hiding the built-in", l)
		}
		if l := got["hello"]; l.Source != "adapter" || strings.Join(l.Overrides, ",") != "path" {
			t.Errorf("hello: %+v, want the adapter's, hiding the path's", l)
		}
		for _, name := range []string{"Bad", "", "notexec", "adir", "cwd"} {
			if _, ok := got[name]; ok {
				t.Errorf("factory tools lists %q, which is not a tool on the path", name)
			}
		}
		out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "tools")
		if err != nil || !strings.Contains(out, "overrides built-in") || !strings.Contains(out, "overrides path") {
			t.Errorf("the table does not say what each hides: %v\n%s%s", err, out, errs)
		}

		if out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "noop", "T-1"); err != nil {
			t.Fatalf("factory noop T-1: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "noop.txt")); got != "path T-1\n" {
			t.Errorf("factory noop T-1 left noop.txt holding %q, want the first path directory's tool", got)
		}
		if out, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "hello", "T-1"); err != nil {
			t.Fatalf("factory hello T-1: %v\n%s%s", err, out, errs)
		}
		if got := toolsRead(t, filepath.Join(dir, "hello.txt")); got != "adapter\n" {
			t.Errorf("factory hello T-1 left hello.txt holding %q, want the adapter's override", got)
		}
		if _, errs, err := toolsRunPath(bin, dir, pathDir, "--offline", "cwd", "T-1"); err == nil || !strings.Contains(errs, `unknown command "cwd"`) {
			t.Errorf("a tool in a relative PATH directory ran: %v %q", err, errs)
		}
	})
}
