package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/steps"
)

// A fake claude for the tools around a session. Each call keeps its prompt,
// the branch it runs on and origin's refs in $FAKE_DIR, numbered, and adds
// "session" to $FAKE_DIR/order, where the tools add their names too. With
// FAKE_BUILD=1 the first call, and with FAKE_BUILD=resume only a resumed
// one, does the build: the bug's branch with a test naming its criterion,
// pushed. FAKE_SID is the session id it reports (none: one attempt). Its
// settings reach it through the Runner's Env, not the test's environment.
const fakeAround = `#!/bin/sh
n=$(ls "$FAKE_DIR" | grep -c '^prompt-')
n=$((n+1))
cat > "$FAKE_DIR/prompt-$n.md"
git branch --show-current > "$FAKE_DIR/branch-$n"
git ls-remote origin > "$FAKE_DIR/remote-$n"
echo session >> "$FAKE_DIR/order"
build=
case "$FAKE_BUILD:$*" in
1:*) build=1 ;;
resume:*--resume*) build=1 ;;
esac
if [ -n "$build" ]; then
  git switch -q -c fix/BUG-1-thing
  sed -i.bak 's/status: pending/status: in-progress/' docs/work-items/BUG-1.md && rm docs/work-items/BUG-1.md.bak
  printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go
  git add -A && git commit -qm "fix(x): BUG-1" && git push -q -u origin fix/BUG-1-thing
fi
echo '{"session_id":"'"$FAKE_SID"'","total_cost_usd":0.5,"num_turns":3,"is_error":false,"result":"done"}'
`

// tracer is an override line that adds the tool's name to $FAKE_DIR/order,
// and, when red, fails with "<name> is red" on stderr. aroundRepo writes
// the fake directory's path in place of $FAKE_DIR, so the line reads no
// environment: the Runner's Env reaches the claude child alone.
func tracer(name string, red bool) string {
	line := `echo ` + name + ` >> "$FAKE_DIR/order"`
	if red {
		line += `; echo "` + name + ` is red" >&2; exit 1`
	}
	return line
}

type around struct {
	root, dir, fakeDir string
	r                  *Runner
	out                *bytes.Buffer
}

// aroundRepo is bugRepo with the fake above, an adapter that overrides
// tools (judges questions and tests, so a ready bug goes to sf-build), and
// the step's before and after lists set through stepOverride. $FAKE_DIR (or ${FAKE_DIR}) in
// an override is replaced by the fake directory's path; the fake claude
// gets it through the Runner's Env.
func aroundRepo(t *testing.T, overrides map[string]string, before, after []string) *around {
	t.Helper()
	root, dir := bugRepo(t)
	fake := filepath.Join(root, "claude")
	if err := testbin.WriteFile(fake, []byte(fakeAround), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeDir := filepath.Join(root, "fake")
	if err := os.Mkdir(fakeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tools := map[string]string{}
	for k, v := range overrides {
		tools[k] = strings.NewReplacer("${FAKE_DIR}", fakeDir, "$FAKE_DIR", fakeDir).Replace(v)
	}
	if overrides == nil {
		tools = nil
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Tools: tools}
	a.Defaults()
	a.Judges = []string{"questions", "tests"}
	a.Session.Retries = 1
	out := &bytes.Buffer{}
	r := &Runner{Root: dir, Claude: fake, Out: out, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }, Env: []string{"FAKE_DIR=" + fakeDir}}
	r.stepOverride = func(st *steps.Step) { st.Before, st.After = before, after }
	return &around{root: root, dir: dir, fakeDir: fakeDir, r: r, out: out}
}

func (x *around) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(x.fakeDir, name))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func (x *around) entries(t *testing.T) []Entry {
	t.Helper()
	p, err := x.r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	es, skipped, err := readEnded(f)
	if err != nil || skipped != 0 {
		t.Fatalf("ReadLog: %d skipped, %v", skipped, err)
	}
	return es
}

func names(runs []ToolRun) string {
	var n []string
	for _, r := range runs {
		n = append(n, r.Name+":"+r.Result)
	}
	return strings.Join(n, " ")
}

func TestBeforeTools(t *testing.T) {
	t.Parallel()
	t.Run("T-014 AC-1: a step listing before: [claim] has the runner claim first: the branch is there when the session starts, and its brief says so", func(t *testing.T) {
		x := aroundRepo(t, nil, []string{"claim"}, nil)
		res, err := x.r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		const branch = "fix/BUG-1-a-bug"
		if got := strings.TrimSpace(x.read(t, "branch-1")); got != branch {
			t.Errorf("the session ran on branch %q, want %q, made by claim before it", got, branch)
		}
		if !strings.Contains(x.read(t, "remote-1"), "refs/heads/"+branch) {
			t.Errorf("origin held no %s when the session started:\n%s", branch, x.read(t, "remote-1"))
		}
		if p := x.read(t, "prompt-1.md"); !strings.Contains(p, "- Branch: `"+branch+"`") || strings.Contains(p, "- Branch: none yet") {
			t.Errorf("the brief does not say the branch exists:\n%s", p)
		}
		if res.From != state.Ready {
			t.Errorf("from %s, want ready: the state before the tools", res.From)
		}
		es := x.entries(t)
		if len(es) != 1 || names(es[0].Tools) != "claim:ok" || es[0].From != "ready" || es[0].Turns != 3 {
			t.Fatalf("run log %+v, want one entry from ready with claim ok and the session's turns", es)
		}
	})

	t.Run("T-014 AC-2: a failing before tool stops the list and no session starts; the step fails naming the tool, logged stuck with zero turns", func(t *testing.T) {
		x := aroundRepo(t, map[string]string{"claim": "echo nope >&2; exit 3", "noop": tracer("noop", false)}, []string{"claim", "noop"}, []string{"noop"})
		res, err := x.r.Step("BUG-1", "")
		var te *ToolError
		if err == nil || !errors.As(err, &te) || !strings.Contains(err.Error(), "tool claim") || !strings.Contains(err.Error(), "exit status 3") || !strings.Contains(err.Error(), "nope") {
			t.Fatalf("error %v, want a ToolError naming tool claim, its exit and its stderr", err)
		}
		if res == nil || res.Advanced || res.Attempts != 0 || res.CostUSD != 0 {
			t.Errorf("result %+v, want not advanced, no attempt, no cost", res)
		}
		if o := x.read(t, "order"); o != "" {
			t.Errorf("after the failing claim these ran: %q, want nothing (no noop, no session)", o)
		}
		if !strings.Contains(x.out.String(), "tool claim failed") {
			t.Errorf("progress output does not name the failing tool:\n%s", x.out)
		}
		es := x.entries(t)
		if len(es) != 1 {
			t.Fatalf("run log %+v, want one entry", es)
		}
		e := es[0]
		if e.Outcome != "stuck" || e.Turns != 0 || e.CostUSD != 0 || e.Attempt != 1 || e.Session != "" || e.From != "ready" || e.Reached != "ready" ||
			!strings.Contains(e.Error, "tool claim") || !strings.Contains(e.Error, "nope") || names(e.Tools) != "claim:failed" || !strings.Contains(e.Tools[0].Error, "nope") {
			t.Errorf("entry %+v, want stuck, 0 turns, the claim's error and claim:failed", e)
		}
	})

	t.Run("a before tool that moves the item off the step's from states starts no session: advanced at a to state, else stuck", func(t *testing.T) {
		// A claim that finds another clone's finished build: the step's
		// work is already there, so no session is paid for.
		// Its work is made in a worktree it removes after, with the
		// branch, so only the origin holds it (T-143: no test clones).
		done := `c="$FAKE_DIR/other" && git worktree add -q -b fix/BUG-1-thing "$c" && cd "$c" && ` +
			`printf 'package x\n// t.Run("BUG-1 AC-1: fixed")\n' > x_test.go && git add -A && git -c user.email=t@example.com -c user.name=t commit -qm x && git push -q origin fix/BUG-1-thing && ` +
			`cd "$FACTORY_REPO" && git worktree remove --force "$c" && git branch -q -D fix/BUG-1-thing && git fetch -q origin`
		x := aroundRepo(t, map[string]string{"claim": done}, []string{"claim"}, nil)
		res, err := x.r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		if x.read(t, "order") != "" || !res.Advanced || res.To != state.Built {
			t.Errorf("result %+v, order %q: want advanced to built with no session", res, x.read(t, "order"))
		}
		if es := x.entries(t); len(es) != 1 || es[0].Outcome != "advanced" || es[0].Turns != 0 || names(es[0].Tools) != "claim:ok" {
			t.Errorf("run log %+v, want one advanced entry with no session", es)
		}

		y := aroundRepo(t, nil, []string{"claim"}, nil)
		y.r.stepOverride = func(st *steps.Step) { st.Before, st.From = []string{"claim"}, []string{"ready"} }
		res, err = y.r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		if y.read(t, "order") != "" || res.Advanced || res.To != state.Claimed {
			t.Errorf("result %+v, order %q: want stuck at claimed with no session", res, y.read(t, "order"))
		}
		if es := y.entries(t); len(es) != 1 || es[0].Outcome != "stuck" || !strings.Contains(es[0].Error, "claimed") {
			t.Errorf("run log %+v, want one stuck entry naming claimed", es)
		}
	})

	t.Run("a failing before tool under factory run skips the item and the run goes on", func(t *testing.T) {
		x := aroundRepo(t, map[string]string{"claim": "exit 3"}, []string{"claim"}, nil)
		out, err := x.r.Run(context.Background(), 5, 0)
		if err != nil {
			t.Fatalf("run ended on the tool's failure: %v", err)
		}
		if len(out) != 1 || out[0].Item != "BUG-1" || out[0].Advanced {
			t.Errorf("results %+v, want BUG-1 once, not advanced, then skipped", out)
		}
	})
}

func TestAfterTools(t *testing.T) {
	t.Parallel()
	// gates overrides the tools with tracers, those named in red failing.
	gates := func(red ...string) map[string]string {
		m := map[string]string{}
		for _, n := range []string{"gate", "evidence", "pr", "noop"} {
			m[n] = tracer(n, slices.Contains(red, n))
		}
		return m
	}

	t.Run("T-014 AC-3: after: [gate, evidence, pr] run in order after the session and before the state is read; the entry lists them in order", func(t *testing.T) {
		x := aroundRepo(t, gates(), nil, []string{"gate", "evidence", "pr"})
		x.r.Env = append(x.r.Env, "FAKE_BUILD=1")
		res, err := x.r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		if got := x.read(t, "order"); got != "session\ngate\nevidence\npr\n" {
			t.Errorf("order %q, want the session, then gate, evidence, pr", got)
		}
		if !res.Advanced || res.To != state.Built {
			t.Errorf("result %+v, want advanced to built", res)
		}
		es := x.entries(t)
		if len(es) != 1 || names(es[0].Tools) != "gate:ok evidence:ok pr:ok" || es[0].Error != "" {
			t.Fatalf("run log %+v, want gate, evidence, pr ok in that order", es)
		}
	})

	t.Run("T-014 AC-4: a failing after tool stops the list; the entry's error and factory step's output name it and its error", func(t *testing.T) {
		x := aroundRepo(t, gates("evidence"), nil, []string{"gate", "evidence", "pr"})
		x.r.Env = append(x.r.Env, "FAKE_BUILD=1")
		if _, err := x.r.Step("BUG-1", ""); err != nil {
			t.Fatal(err)
		}
		if got := x.read(t, "order"); got != "session\ngate\nevidence\n" {
			t.Errorf("order %q, want pr not run after evidence failed", got)
		}
		es := x.entries(t)
		if len(es) != 1 || names(es[0].Tools) != "gate:ok evidence:failed" {
			t.Fatalf("run log %+v, want gate ok, evidence failed, no pr", es)
		}
		if e := es[0].Error; !strings.Contains(e, "tool evidence") || !strings.Contains(e, "evidence is red") {
			t.Errorf("entry error %q, want tool evidence and its stderr", e)
		}
		if o := x.out.String(); !strings.Contains(o, "tool evidence failed") || !strings.Contains(o, "evidence is red") {
			t.Errorf("factory step's output does not name the failing tool and its error:\n%s", o)
		}
	})

	t.Run("T-014 AC-5: a failing after tool and a short state: the resumed prompt names the tool and its error; a reached state: advanced, the error kept", func(t *testing.T) {
		t.Run("retry", func(t *testing.T) {
			x := aroundRepo(t, gates("gate"), nil, []string{"gate"})
			x.r.Env = append(x.r.Env, "FAKE_SID=s1", "FAKE_BUILD=resume")
			res, err := x.r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			es := x.entries(t)
			if len(es) != 2 || es[0].Outcome != "retry" || es[1].Outcome != "advanced" || !res.Advanced {
				t.Fatalf("run log %+v, want retry then advanced", es)
			}
			p := x.read(t, "prompt-2.md")
			if !strings.Contains(p, "tool gate") || !strings.Contains(p, "gate is red") {
				t.Errorf("the resumed prompt does not carry the failed tool and its error:\n%s", p)
			}
			if strings.Contains(x.read(t, "prompt-1.md"), "gate is red") {
				t.Error("the first prompt already names the gate's failure")
			}
		})
		t.Run("advanced", func(t *testing.T) {
			x := aroundRepo(t, gates("gate"), nil, []string{"gate"})
			x.r.Env = append(x.r.Env, "FAKE_BUILD=1")
			res, err := x.r.Step("BUG-1", "")
			if err != nil {
				t.Fatal(err)
			}
			es := x.entries(t)
			if len(es) != 1 || es[0].Outcome != "advanced" || !res.Advanced || !strings.Contains(es[0].Error, "tool gate") || !strings.Contains(es[0].Error, "gate is red") {
				t.Fatalf("run log %+v, want advanced with the gate's error", es)
			}
		})
	})

	t.Run("T-014 AC-6: turns and cost are the session's; every tool run is on its attempt's entry; factory log counts as without tools", func(t *testing.T) {
		run := func(t *testing.T, before, after []string) []Entry {
			x := aroundRepo(t, gates(), before, after)
			x.r.Env = append(x.r.Env, "FAKE_SID=s1", "FAKE_BUILD=resume")
			if _, err := x.r.Step("BUG-1", ""); err != nil {
				t.Fatal(err)
			}
			return x.entries(t)
		}
		with := run(t, []string{"noop"}, []string{"noop"})
		without := run(t, nil, nil)
		if len(with) != 2 {
			t.Fatalf("run log %+v, want two attempts", with)
		}
		if names(with[0].Tools) != "noop:ok noop:ok" || names(with[1].Tools) != "noop:ok" {
			t.Errorf("tools %q and %q, want attempt 1 the before and after runs, attempt 2 the after run only", names(with[0].Tools), names(with[1].Tools))
		}
		for i, e := range with {
			if e.Turns != 3 || e.CostUSD != without[i].CostUSD || e.Turns != without[i].Turns {
				t.Errorf("attempt %d: turns %d cost %v, want the session's, as without tools (%d, %v)", i+1, e.Turns, e.CostUSD, without[i].Turns, without[i].CostUSD)
			}
			for _, tr := range e.Tools {
				if tr.Seconds < 0 || tr.Result != "ok" || tr.Error != "" {
					t.Errorf("attempt %d: tool run %+v", i+1, tr)
				}
			}
		}
		a, b := Report(with), Report(without)
		if len(a) != 1 || len(b) != 1 || a[0].Steps != b[0].Steps || a[0].Retries != b[0].Retries || a[0].First != b[0].First || a[0].Steps != 1 || a[0].Retries != 1 {
			t.Errorf("report with tools %+v, without %+v: want the same steps and retries (1 and 1)", a, b)
		}
	})
}
