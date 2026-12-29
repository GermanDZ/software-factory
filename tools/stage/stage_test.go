// Package stage tests make stage and make product-data (T-082, D-147), run
// as a walk runs them (D-144): from a copy of this repository's tracked files
// with no .git, outside the checkout.
package stage

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

func TestMain(m *testing.M) {
	code := testgit.Main(m)
	if exportDir != "" {
		os.RemoveAll(exportDir)
	}
	os.Exit(code)
}

const root = "../.."

var (
	exportOnce sync.Once
	exportDir  string
	exportErr  error
)

// export copies the checkout's files git would commit (tracked, or new and
// not ignored), as they are in the working
// tree, into a directory outside it with no .git, once per test process, as
// the walk's git archive of the base does.
func export(t *testing.T) string {
	t.Helper()
	exportOnce.Do(func() {
		dir, err := os.MkdirTemp("", "factory-stage-export-")
		if err != nil {
			exportErr = err
			return
		}
		exportDir = dir
		out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
		if err != nil {
			exportErr = err
			return
		}
		for _, f := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
			src := filepath.Join(root, f)
			info, err := os.Lstat(src)
			if err != nil || !info.Mode().IsRegular() {
				continue // deleted in the working tree, or a link
			}
			b, err := os.ReadFile(src)
			if err != nil {
				exportErr = err
				return
			}
			dst := filepath.Join(dir, f)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				exportErr = err
				return
			}
			if err := testbin.WriteFile(dst, b, info.Mode().Perm()); err != nil {
				exportErr = err
				return
			}
		}
	})
	if exportErr != nil {
		t.Fatal(exportErr)
	}
	return exportDir
}

// make runs make -C <export> target with FACTORY_STAGE=stage and, when seed
// is not nil, FACTORY_SEED=*seed; it returns the combined output and error.
func runMake(t *testing.T, target, stage string, seed *string) (string, error) {
	t.Helper()
	cmd := exec.Command("make", "-s", "-C", export(t), target)
	env := []string{"FACTORY_STAGE=" + stage}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "FACTORY_STAGE=") && !strings.HasPrefix(e, "FACTORY_SEED=") &&
			!strings.HasPrefix(e, "MAKEFLAGS=") && !strings.HasPrefix(e, "MFLAGS=") {
			env = append(env, e)
		}
	}
	if seed != nil {
		env = append(env, "FACTORY_SEED="+*seed)
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func str(s string) *string { return &s }

type row struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Branch string `json:"branch"`
}

// status runs the staged factory's --json status --all in the staged clone.
func status(t *testing.T, stage string) []row {
	t.Helper()
	cmd := exec.Command(filepath.Join(stage, "factory"), "--offline", "--json", "status", "--all")
	cmd.Dir = filepath.Join(stage, "repo")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("factory status: %v\n%s", err, out)
	}
	var rows []row
	if err := json.Unmarshal(out, &rows); err != nil {
		t.Fatalf("factory --json status --all: %v\n%s", err, out)
	}
	return rows
}

// states maps each row's id to its state.
func states(rows []row) map[string]string {
	m := map[string]string{}
	for _, r := range rows {
		m[r.ID] = r.State
	}
	return m
}

// knownSeeds is the list a refused make stage names.
func knownSeeds(t *testing.T) []string {
	t.Helper()
	out, err := runMake(t, "stage", t.TempDir(), str("no-such-seed"))
	if err == nil {
		t.Fatalf("make stage with an unknown seed exited 0:\n%s", out)
	}
	m := regexp.MustCompile(`known seeds: (.*)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("make stage's refusal names no known seeds:\n%s", out)
	}
	var names []string
	for _, n := range strings.Split(m[1], ",") {
		names = append(names, strings.TrimSpace(n))
	}
	sort.Strings(names)
	return names
}

// processSeeds is the first backticked name of each bullet of process.md's
// ## Seeds section.
func processSeeds(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "docs/process.md"))
	if err != nil {
		t.Fatal(err)
	}
	sec := regexp.MustCompile(`(?ms)^## Seeds\s*$(.*?)(^## |\z)`).FindSubmatch(b)
	if sec == nil {
		t.Fatal("docs/process.md has no ## Seeds section")
	}
	var names []string
	for _, m := range regexp.MustCompile("(?m)^- `([^`]+)`").FindAllSubmatch(sec[1], -1) {
		names = append(names, string(m[1]))
	}
	sort.Strings(names)
	return names
}

// noSource fails for every file of this repository's source, steps or docs
// in the stage. The plugin an adopter installs, its skills included, is
// allowed under $FACTORY_STAGE/plugin alone (T-094).
func noSource(t *testing.T, stage string) {
	t.Helper()
	forbidden := map[string]bool{"steps": true, "skills": true, "cmd": true, "internal": true, "architecture": true}
	docs := map[string]bool{"process.md": true, "design.md": true, "vision.md": true, "gotchas.md": true}
	pluginSkills := filepath.Join("plugin", "skills")
	err := filepath.WalkDir(stage, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(stage, p)
		switch {
		case d.IsDir() && forbidden[d.Name()] && rel != pluginSkills:
			t.Errorf("the stage holds a %s directory: %s", d.Name(), rel)
		case d.Name() == "SKILL.md" && !strings.HasPrefix(rel, pluginSkills+string(filepath.Separator)):
			t.Errorf("the stage holds a skill outside the plugin: %s", rel)
		case strings.HasSuffix(d.Name(), ".go"), d.Name() == "go.mod", d.Name() == "Makefile", d.Name() == "CLAUDE.md":
			t.Errorf("the stage holds this repository's %s", rel)
		case docs[d.Name()]:
			t.Errorf("the stage holds this repository's docs: %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestStageRoadmap(t *testing.T) {
	t.Parallel()
	t.Run("T-082 AC-1: make stage with the roadmap seed leaves the binary and a seeded clone, and no source of this repository", func(t *testing.T) {
		stage := t.TempDir()
		out, err := runMake(t, "stage", stage, str("roadmap"))
		if err != nil {
			t.Fatalf("make stage: %v\n%s", err, out)
		}
		bin := filepath.Join(stage, "factory")
		info, err := os.Stat(bin)
		if err != nil || info.Mode().Perm()&0o111 == 0 {
			t.Fatalf("the stage holds no executable factory: %v", err)
		}
		if !strings.Contains(out, filepath.Join(stage, "repo")) || !strings.Contains(out, "../factory") {
			t.Errorf("make stage does not say how to run the binary in the clone:\n%s", out)
		}
		// Built from the tree it ran in: the binary's help lists walk,
		// which this tree's factory has.
		help, _ := exec.Command(bin, "--help").CombinedOutput()
		if !strings.Contains(string(help), "walk") {
			t.Errorf("the staged factory's help names no walk:\n%s", help)
		}
		// The adapter is on the origin's main.
		if b, err := exec.Command("git", "-C", filepath.Join(stage, "origin.git"), "show", "main:.claude/factory.yml").Output(); err != nil || !strings.Contains(string(b), "items_dir:") {
			t.Errorf("the origin's main holds no adapter: %v\n%s", err, b)
		}
		// The states process.md's Seeds promises for roadmap.
		got := states(status(t, stage))
		want := map[string]string{"T-1": "ready", "T-2": "planned", "T-3": "building", "T-4": "built",
			"T-5": "needs-owner", "T-6": "done", "D-1": "proposed"}
		for id, s := range want {
			if got[id] != s {
				t.Errorf("the seed's %s reads %q, want %q (all: %v)", id, got[id], s, got)
			}
		}
		noSource(t, stage)
	})
}

func TestStageSeeds(t *testing.T) {
	t.Parallel()
	t.Run("T-082 AC-3: make stage refuses a seed it does not know, leaving the stage empty, and stages roadmap with the seed unset or empty", func(t *testing.T) {
		stage := t.TempDir()
		out, err := runMake(t, "stage", stage, str("empty"))
		if err == nil {
			t.Fatalf("make stage FACTORY_SEED=empty exited 0:\n%s", out)
		}
		if !strings.Contains(out, `"empty"`) || !regexp.MustCompile(`known seeds: .*roadmap`).MatchString(out) {
			t.Errorf("the refusal does not name the seed and the known seeds:\n%s", out)
		}
		if left, _ := os.ReadDir(stage); len(left) != 0 {
			t.Errorf("a refused stage left %d entries in FACTORY_STAGE", len(left))
		}
		ref := t.TempDir()
		if out, err := runMake(t, "stage", ref, str("roadmap")); err != nil {
			t.Fatalf("make stage roadmap: %v\n%s", err, out)
		}
		want := states(status(t, ref))
		for name, seed := range map[string]*string{"unset": nil, "empty": str("")} {
			stage := t.TempDir()
			if out, err := runMake(t, "stage", stage, seed); err != nil {
				t.Fatalf("make stage with FACTORY_SEED %s: %v\n%s", name, err, out)
			}
			got := states(status(t, stage))
			if len(got) != len(want) {
				t.Errorf("FACTORY_SEED %s staged %v, roadmap stages %v", name, got, want)
			}
			for id, s := range want {
				if got[id] != s {
					t.Errorf("FACTORY_SEED %s: %s reads %q, roadmap's reads %q", name, id, got[id], s)
				}
			}
		}
		// A FACTORY_STAGE that is unset or not empty is refused too.
		full := t.TempDir()
		if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := runMake(t, "stage", full, nil); err == nil || !strings.Contains(out, "not empty") {
			t.Errorf("make stage into a non-empty directory: %v\n%s", err, out)
		}
		inside := filepath.Join(export(t), "tmp-stage-"+filepath.Base(t.TempDir()))
		if out, err := runMake(t, "stage", inside, nil); err == nil || !strings.Contains(out, "inside") {
			t.Errorf("make stage into the tree it runs from: %v\n%s", err, out)
		}
		if _, err := os.Stat(inside); err == nil {
			t.Errorf("a refused stage inside the tree left %s", inside)
		}
		if out, err := runMake(t, "stage", "", nil); err == nil || !strings.Contains(out, "FACTORY_STAGE") {
			t.Errorf("make stage with FACTORY_STAGE empty: %v\n%s", err, out)
		}
	})
}

func TestStageKnownSeeds(t *testing.T) {
	t.Parallel()
	t.Run("T-082 AC-6: process.md's ## Seeds names the seeds make stage knows, and each stages", func(t *testing.T) {
		listed, known := processSeeds(t), knownSeeds(t)
		if len(listed) == 0 {
			t.Fatal("process.md's ## Seeds lists no seed")
		}
		if strings.Join(listed, ",") != strings.Join(known, ",") {
			t.Errorf("process.md's ## Seeds lists %v; make stage knows %v", listed, known)
		}
		for _, name := range listed {
			stage := t.TempDir()
			if out, err := runMake(t, "stage", stage, str(name)); err != nil {
				t.Errorf("make stage FACTORY_SEED=%s: %v\n%s", name, err, out)
			}
		}
	})
}

func TestProductData(t *testing.T) {
	t.Parallel()
	t.Run("T-082 AC-2: make product-data prints the clone's status, the origin's branches and commits and the run log, and names a claimed item's branch", func(t *testing.T) {
		stage := t.TempDir()
		if out, err := runMake(t, "stage", stage, str("roadmap")); err != nil {
			t.Fatalf("make stage: %v\n%s", err, out)
		}
		out, err := runMake(t, "product-data", stage, nil)
		if err != nil {
			t.Fatalf("make product-data: %v\n%s", err, out)
		}
		m := regexp.MustCompile(`(?s)## factory --json status --all\n(.*?)\n## `).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("make product-data prints no status section:\n%s", out)
		}
		var rows []row
		if err := json.Unmarshal([]byte(m[1]), &rows); err != nil || len(rows) == 0 {
			t.Fatalf("the status section does not decode as status rows: %v\n%s", err, m[1])
		}
		ready := ""
		for _, r := range rows {
			if r.State == "ready" {
				ready = r.ID
			}
		}
		if ready == "" {
			t.Fatalf("the staged clone has no ready item: %v", rows)
		}
		for _, w := range []string{"## Branches of origin", "refs/heads/main", "## Last commits of origin", "greeter: the first items", "## Run log", "no run log"} {
			if !strings.Contains(out, w) {
				t.Errorf("make product-data does not print %q:\n%s", w, out)
			}
		}
		if strings.Contains(out, "feat/"+ready+"-") {
			t.Fatalf("before the claim the output already names %s's branch:\n%s", ready, out)
		}
		claim := exec.Command(filepath.Join(stage, "factory"), "claim", ready)
		claim.Dir = filepath.Join(stage, "repo")
		if b, err := claim.CombinedOutput(); err != nil {
			t.Fatalf("factory claim %s: %v\n%s", ready, err, b)
		}
		out, err = runMake(t, "product-data", stage, nil)
		if err != nil {
			t.Fatalf("make product-data after the claim: %v\n%s", err, out)
		}
		branches := regexp.MustCompile(`(?s)## Branches of origin\n(.*?)\n## `).FindStringSubmatch(out)
		if branches == nil || !strings.Contains(branches[1], "refs/heads/feat/"+ready+"-") {
			t.Errorf("after factory claim %s the origin's branches do not name its branch:\n%s", ready, out)
		}
	})
	t.Run("T-082 AC-2: make product-data refuses a FACTORY_STAGE with no staged clone", func(t *testing.T) {
		if out, err := runMake(t, "product-data", t.TempDir(), nil); err == nil || !strings.Contains(out, "repo") {
			t.Errorf("make product-data on an empty stage: %v\n%s", err, out)
		}
	})
}
