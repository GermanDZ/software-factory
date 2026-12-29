package runner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/release"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/steps"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake walk session: it keeps its prompt and where it ran beside the
// fixture, says it ran, and writes a record in its working directory
// unless $WALK_MODE is norecord.
const fakeWalk = `#!/bin/sh
cat > "$WALK_OUT/prompt.md"
pwd -P > "$WALK_OUT/pwd"
touch "$WALK_OUT/ran"
[ "$WALK_MODE" = norecord ] || printf '## What I did\n\nI ran ./factory and it listed nothing.\n' > record.md
echo '{"session_id":"w1","total_cost_usd":0.2,"num_turns":2,"is_error":false,"result":"walked"}'
`

// The stage command of the walk fixtures: it says where it ran, what it
// saw and the seed, starts a process that outlives it, leaves a read-only
// directory in the stage, and prints how to reach the product.
const walkStage = `pwd -P > "$WALK_T/stagepwd"; ls -a > "$WALK_T/stagels"; echo "$FACTORY_SEED" > "$WALK_T/seed"; echo "$FACTORY_STAGE" > "$WALK_T/stage"; ` +
	`echo staged-marker > "$FACTORY_STAGE/marker"; mkdir -p "$FACTORY_STAGE/ro/x" && chmod 555 "$FACTORY_STAGE/ro"; ` +
	`sleep 300 & echo $! > "$WALK_T/pid"; echo "run ./factory in this directory"`

const walkDay = "2026-11-23"

type walkFixture struct {
	root, dir, out, tmp string
	r                   *Runner
}

// walkRepo is bugRepo with a base holding the persona owner and reviewer,
// journey J-01 for owner (seed empty, an expectation the prompt must not
// hold), CLAUDE.md in read_first.all and a file the checkout lacks; the
// adapter is yml (product docs/product and the commands given).
func walkRepo(t *testing.T, commands string, mode string) walkFixture {
	t.Helper()
	root, dir := bugRepo(t)
	f := walkFixture{root: root, dir: dir, out: filepath.Join(root, "out"), tmp: filepath.Join(root, "t")}
	for _, d := range []string{f.out, f.tmp} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"docs/product/personas/owner.md":    "---\nid: owner\nname: The owner\n---\n\nPERSONA-TEXT: runs the factory and wants items done.\n",
		"docs/product/personas/reviewer.md": "---\nid: reviewer\nname: A reviewer\n---\n\nReads pull requests.\n",
		"docs/product/journeys/J-01.md":     "---\nid: J-01\ntitle: File an idea\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] SECRET-EXPECTATION an item exists\"\n---\n\nJOURNEY-TASK: I have an idea and want it on the roadmap.\n",
		"CLAUDE.md":                         "CLAUDE-RULES: how this repository is built.\n",
		"base-only.txt":                     "on the base\n",
	}
	for p, body := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "product")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	// Only in the checkout: never in the stage, never a journey.
	if err := os.WriteFile(filepath.Join(dir, "checkout-only.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/product/journeys/J-03.md"), []byte(strings.ReplaceAll(files["docs/product/journeys/J-01.md"], "J-01", "J-03")), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeWalk), 0o755); err != nil {
		t.Fatal(err)
	}
	yml := "forge: none\njudges: []\nread_first:\n  all: [CLAUDE.md]\nmodels:\n  walk: {model: opus, effort: low}\nproduct: {dir: docs/product}\n" + commands
	a, err := adapter.Parse([]byte(yml), "factory.yml")
	if err != nil {
		t.Fatal(err)
	}
	day, _ := time.ParseInLocation("2006-01-02", walkDay, time.Local)
	f.r = &Runner{Root: dir, Claude: fake, Env: []string{"WALK_OUT=" + f.out, "WALK_MODE=" + mode},
		Environ: append(os.Environ(), "WALK_T="+f.tmp), Now: func() time.Time { return day.Add(10 * time.Hour) },
		Engine: func() (*state.Engine, error) { c := *a; return state.New(dir, &c, nil) }}
	return f
}

func (f walkFixture) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.tmp, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func (f walkFixture) ran() bool {
	_, err := os.Stat(filepath.Join(f.out, "ran"))
	return err == nil
}

// torn checks that the stage's sleep is gone and the stage and export
// directories are removed.
func (f walkFixture) torn(t *testing.T) {
	t.Helper()
	pid, err := strconv.Atoi(f.read(t, "pid"))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		if out, _ := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output(); !strings.HasPrefix(strings.TrimSpace(string(out)), "Z") {
			t.Errorf("the stage's process %d is still running (%s)", pid, out)
		}
	}
	for _, d := range []string{f.read(t, "stage"), filepath.Dir(f.read(t, "stagepwd"))} {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", d, err)
		}
	}
}

func (f walkFixture) entries(t *testing.T) []Entry {
	t.Helper()
	p, err := f.r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	defer b.Close()
	es, _, err := readEnded(b)
	if err != nil {
		t.Fatal(err)
	}
	return es
}

const walkCommands = "commands:\n  stage: '" + walkStage + "'\n  product_data: 'cat \"$FACTORY_STAGE/marker\"; echo data-ok; touch \"$WALK_T/data-ran\"'\n"

func TestWalk(t *testing.T) {
	t.Parallel()
	t.Run("T-079 AC-2: factory walk J-01 owner runs commands.stage outside the checkout with the base's tree and the journey's seed, and the session runs in that directory with the persona, the task and the stage's output in its prompt and no expectation", func(t *testing.T) {
		t.Parallel()
		f := walkRepo(t, walkCommands, "")
		if _, err := f.r.Walk("J-01", "owner"); err != nil {
			t.Fatal(err)
		}
		root, _ := filepath.EvalSymlinks(f.dir)
		stagePwd := f.read(t, "stagepwd")
		if strings.HasPrefix(stagePwd, root) {
			t.Errorf("the stage command ran in %s, inside the checkout %s", stagePwd, root)
		}
		ls := f.read(t, "stagels")
		if !strings.Contains(ls, "base-only.txt") || strings.Contains(ls, "checkout-only.txt") || strings.Contains(ls, ".git") {
			t.Errorf("the stage command did not run in an export of the base's tree:\n%s", ls)
		}
		if got := f.read(t, "seed"); got != "empty" {
			t.Errorf("FACTORY_SEED %q, want empty", got)
		}
		stage := f.read(t, "stage")
		if strings.HasPrefix(stage, root) || strings.HasPrefix(stage, stagePwd) {
			t.Errorf("FACTORY_STAGE %s is inside the checkout or the export", stage)
		}
		if pwd, _ := os.ReadFile(filepath.Join(f.out, "pwd")); strings.TrimSpace(string(pwd)) != stage {
			t.Errorf("the session ran in %q, want FACTORY_STAGE %s", pwd, stage)
		}
		prompt, _ := os.ReadFile(filepath.Join(f.out, "prompt.md"))
		for _, want := range []string{"# sf-walk", "PERSONA-TEXT: runs the factory", "name: The owner", "File an idea", "JOURNEY-TASK: I have an idea", "run ./factory in this directory", stage + "/record.md"} {
			if !strings.Contains(string(prompt), want) {
				t.Errorf("the prompt lacks %q:\n%s", want, prompt)
			}
		}
		for _, bad := range []string{"SECRET-EXPECTATION", "E-1", "expectations", "CLAUDE-RULES", "## Read first"} {
			if strings.Contains(string(prompt), bad) {
				t.Errorf("the prompt holds %q:\n%s", bad, prompt)
			}
		}
	})
	t.Run("T-079 AC-5: a journey or persona the base does not hold, a persona the journey does not name, no commands.stage, or a stage that exits non-zero starts no session; the stage's processes are stopped and its directories removed whatever the outcome", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, journey, persona, commands, want string
		}{
			{"unknown journey", "J-09", "owner", walkCommands, "journey J-09 is not under docs/product/journeys"},
			{"J-1 is not J-01", "J-1", "owner", walkCommands, "journey J-1 is not under"},
			{"a journey only in the checkout", "J-03", "owner", walkCommands, "journey J-03 is not under"},
			{"a journey only on a branch", "J-02", "owner", walkCommands, "journey J-02 is not under"},
			{"unknown persona", "J-01", "nobody", walkCommands, "persona nobody is not under docs/product/personas"},
			{"a persona the journey does not name", "J-01", "reviewer", walkCommands, "journey J-01 does not name persona reviewer"},
			{"no commands.stage", "J-01", "owner", "commands:\n  product_data: 'echo x'\n", "no stage command is declared"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				f := walkRepo(t, c.commands, "")
				sh(t, f.dir, "git", "switch", "-q", "-c", "docs/J-02")
				if err := os.WriteFile(filepath.Join(f.dir, "docs/product/journeys/J-02.md"), []byte("---\nid: J-02\ntitle: x\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] y\"\n---\n\nz\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				sh(t, f.dir, "git", "add", "docs/product/journeys/J-02.md")
				sh(t, f.dir, "git", "commit", "-qm", "J-02")
				sh(t, f.dir, "git", "push", "-q", "origin", "docs/J-02")
				_, err := f.r.Walk(c.journey, c.persona)
				if err == nil || !strings.Contains(err.Error(), c.want) {
					t.Errorf("err %v, want %q", err, c.want)
				}
				if f.ran() {
					t.Error("a session started")
				}
				if _, serr := os.Stat(filepath.Join(f.tmp, "stagepwd")); serr == nil {
					t.Error("the stage command ran")
				}
				if es := f.entries(t); len(es) != 0 {
					t.Errorf("run log %+v, want none", es)
				}
			})
		}
		t.Run("a stage that exits non-zero", func(t *testing.T) {
			t.Parallel()
			f := walkRepo(t, "commands:\n  stage: '"+strings.Replace(walkStage, `echo "run ./factory in this directory"`, `echo stage-broke; exit 4`, 1)+"'\n", "")
			_, err := f.r.Walk("J-01", "owner")
			if err == nil || !strings.Contains(err.Error(), "commands.stage exited 4") || !strings.Contains(err.Error(), "stage-broke") {
				t.Errorf("err %v, want the exit code and the output", err)
			}
			if f.ran() {
				t.Error("a session started")
			}
			f.torn(t)
		})
		t.Run("a walk that succeeds", func(t *testing.T) {
			t.Parallel()
			f := walkRepo(t, walkCommands, "")
			if _, err := f.r.Walk("J-01", "owner"); err != nil {
				t.Fatal(err)
			}
			f.torn(t)
		})
	})
	t.Run("T-079 AC-3: after the session the runner runs commands.product_data against the stage and commits the record with its pinned frontmatter and the data file to docs/study-<date>, pushed to origin; a second walk the same day writes J-01.owner.2", func(t *testing.T) {
		t.Parallel()
		f := walkRepo(t, walkCommands, "")
		res, err := f.r.Walk("J-01", "owner")
		if err != nil {
			t.Fatal(err)
		}
		const walks = "docs/product/studies/" + walkDay + "/walks/"
		const data = "docs/product/studies/" + walkDay + "/data/"
		if res.Branch != "docs/study-"+walkDay || res.Record != walks+"J-01.owner.1.md" || res.Data != data+"J-01.owner.1.txt" {
			t.Fatalf("result %+v", res)
		}
		origin := filepath.Join(f.root, "o.git")
		show := func(path string) string {
			t.Helper()
			out, err := exec.Command("git", "-C", origin, "show", "refs/heads/docs/study-"+walkDay+":"+path).CombinedOutput()
			if err != nil {
				t.Fatalf("origin's docs/study-%s has no %s: %v %s", walkDay, path, err, out)
			}
			return string(out)
		}
		var fm map[string]any
		body, err := items.Frontmatter([]byte(show(walks+"J-01.owner.1.md")), &fm)
		if err != nil {
			t.Fatal(err)
		}
		st, err := steps.Get("walk")
		if err != nil {
			t.Fatal(err)
		}
		baseSHA := strings.TrimSpace(gitText(t, f.dir, "rev-parse", "origin/main"))
		want := map[string]any{"journey": "J-01", "persona": "owner", "repeat": 1, "sha": baseSHA, "seed": "empty", "model": "opus", "effort": "low", "step_hash": st.Hash, "release": release.String()}
		for k, v := range want {
			if fm[k] != v {
				t.Errorf("frontmatter %s = %v, want %v", k, fm[k], v)
			}
		}
		if len(fm) != len(want) {
			t.Errorf("frontmatter %v, want exactly %v", fm, want)
		}
		if !strings.Contains(string(body), "I ran ./factory and it listed nothing.") {
			t.Errorf("the record's body is not the session's:\n%s", body)
		}
		if got := show(data + "J-01.owner.1.txt"); got != "staged-marker\ndata-ok\n" {
			t.Errorf("data file %q, want what product_data printed against the stage", got)
		}
		if _, err := f.r.Walk("J-01", "owner"); err != nil {
			t.Fatal(err)
		}
		show(walks + "J-01.owner.1.md")
		if fm2 := show(walks + "J-01.owner.2.md"); !strings.Contains(fm2, "repeat: 2") {
			t.Errorf("the second walk's record:\n%s", fm2)
		}
		// A walk from another clone fetches first and numbers on.
		other := filepath.Join(f.root, "other")
		gitfixture.Clone(t, origin, other)
		sh(t, other, "git", "config", "user.email", "t@example.com")
		sh(t, other, "git", "config", "user.name", "t")
		f.r.Root = other
		f.r.Engine = func() (*state.Engine, error) {
			a, err := adapter.Parse([]byte("forge: none\njudges: []\nproduct: {dir: docs/product}\n"+walkCommands), "factory.yml")
			if err != nil {
				return nil, err
			}
			return state.New(other, a, nil)
		}
		if res, err := f.r.Walk("J-01", "owner"); err != nil || res.Record != walks+"J-01.owner.3.md" {
			t.Fatalf("third walk %+v, %v; want J-01.owner.3", res, err)
		}
		show(walks + "J-01.owner.3.md")
	})
	t.Run("a walk whose push origin refuses twice keeps its record under the run log's walks/, one file per walk", func(t *testing.T) {
		t.Parallel()
		f := walkRepo(t, walkCommands, "")
		hook := filepath.Join(f.root, "o.git", "hooks", "pre-receive")
		if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := testbin.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		kept := map[string]bool{}
		for range 2 {
			_, err := f.r.Walk("J-01", "owner")
			if err == nil || !strings.Contains(err.Error(), "the record is kept at ") {
				t.Fatalf("err %v, want the record kept", err)
			}
			path := strings.TrimSpace(err.Error()[strings.Index(err.Error(), "the record is kept at ")+len("the record is kept at "):])
			b, rerr := os.ReadFile(path)
			if rerr != nil || !strings.Contains(string(b), "I ran ./factory") {
				t.Fatalf("kept record %s: %v %q", path, rerr, b)
			}
			kept[path] = true
		}
		if len(kept) != 2 {
			t.Errorf("two refused walks kept %v, want two files", kept)
		}
		if es := f.entries(t); len(es) != 2 || es[0].Outcome != "stuck" || es[1].Outcome != "stuck" {
			t.Errorf("run log %+v, want two stuck lines", es)
		}
	})
	t.Run("T-079 AC-4: a session that leaves no record is stuck with one run-log line and commits nothing; a product_data that fails leaves the record committed with its exit code and output in the data file", func(t *testing.T) {
		t.Parallel()
		f := walkRepo(t, walkCommands, "norecord")
		_, err := f.r.Walk("J-01", "owner")
		if err == nil || !strings.Contains(err.Error(), "no record at") {
			t.Errorf("err %v, want no record", err)
		}
		if es := f.entries(t); len(es) != 1 || es[0].Outcome != "stuck" || es[0].Item != "-" || es[0].Step != "walk" {
			t.Errorf("run log %+v, want one stuck line, item -, step walk", es)
		}
		if out := gitText(t, f.dir, "ls-remote", "origin", "docs/study-"+walkDay); strings.TrimSpace(out) != "" {
			t.Errorf("origin has docs/study-%s: %s", walkDay, out)
		}
		if _, err := os.Stat(filepath.Join(f.tmp, "data-ran")); err == nil {
			t.Error("product_data ran for a walk with no record")
		}
		f.torn(t)

		g := walkRepo(t, "commands:\n  stage: '"+walkStage+"'\n  product_data: 'echo boom; exit 3'\n", "")
		res, err := g.r.Walk("J-01", "owner")
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("git", "-C", filepath.Join(g.root, "o.git"), "show", "refs/heads/"+res.Branch+":"+res.Data).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, out)
		}
		if !strings.HasPrefix(string(out), "factory: commands.product_data exited 3\n") || !strings.Contains(string(out), "boom") {
			t.Errorf("data file %q, want the exit code and the output", out)
		}
		if es := g.entries(t); len(es) != 1 || es[0].Outcome != "advanced" {
			t.Errorf("run log %+v, want one advanced line", es)
		}
		g.torn(t)
	})
}
