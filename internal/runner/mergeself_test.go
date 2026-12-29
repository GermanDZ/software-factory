package runner

import (
	"context"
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

// argvClaude writes its arguments, one per line, to $ARGV and prints a
// result.
const argvClaude = "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$ARGV\"\ncat > /dev/null\necho '{\"session_id\":\"\",\"total_cost_usd\":0,\"num_turns\":1,\"is_error\":false,\"result\":\"ok\"}'\n"

// mergeArgv runs one session under merge with the adapter's allowed tools
// and the operator's --allow-cmd, and returns the fake claude's argv.
func mergeArgv(t *testing.T, merge string, allowed, allowCmd []string) []string {
	t.Helper()
	root := t.TempDir()
	fake, argv := filepath.Join(root, "claude"), filepath.Join(root, "argv")
	if err := testbin.WriteFile(fake, []byte(argvClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{Merge: merge, Forge: "github"}
	a.Defaults()
	a.Session.AllowedTools = allowed
	r := &Runner{Env: []string{"ARGV=" + argv}, Root: root, Claude: fake, AllowCommands: allowCmd}
	st, err := steps.Get("ship")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.claude(a, root, st, "prompt", "", "T-1"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(argv)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// flagValues are the values passed after each flag in argv.
func flagValues(argv []string, flag string) []string {
	var out []string
	for i := 0; i+1 < len(argv); i++ {
		if argv[i] == flag {
			out = append(out, argv[i+1])
		}
	}
	return out
}

func TestMergeSelfPermissions(t *testing.T) {
	t.Parallel()
	// The name is kept from before T-041, which reversed it: a gh rule is
	// now dropped for every runner session, --allow-cmd gh included, and
	// the merge belongs to the runner's tool (D-096).
	t.Run("T-035 AC-2: under merge self an adapter rule Bash(gh pr merge:*) is passed with --allow-cmd gh, and nothing denies it", func(t *testing.T) {
		argv := mergeArgv(t, "self", []string{"Bash(gh pr merge:*)", "Bash(git:*)"}, []string{"gh"})
		for _, a := range flagValues(argv, "--allowedTools") {
			if strings.HasPrefix(a, "Bash(gh") {
				t.Errorf("--allowedTools passes %s", a)
			}
		}
		if d := flagValues(argv, "--disallowedTools"); !slices.Contains(d, "Bash(gh:*)") {
			t.Errorf("--disallowedTools %v, want Bash(gh:*)", d)
		}
	})

	t.Run("T-035 AC-2: a rule naming a subcommand is checked by its first word", func(t *testing.T) {
		kept, dropped, _ := checkSession(adapter.Session{PermissionMode: "auto", AllowedTools: []string{"Bash(gh pr merge:*)", "Bash(sh -c:*)", "Bash(gh  pr:*)", "Bash(go test:*)"}}, []string{"gh"})
		if !slices.Equal(kept, []string{"Bash(gh pr merge:*)", "Bash(go test:*)"}) || !slices.Equal(dropped, []string{"Bash(sh -c:*)", "Bash(gh  pr:*)"}) {
			t.Errorf("kept %v, dropped %v", kept, dropped)
		}
	})

	t.Run("T-035 AC-8: under merge owner gh pr merge is always denied, Bash(gh:*) and --allow-cmd gh included", func(t *testing.T) {
		// Since T-041 every runner session is denied all of gh, which
		// subsumes the merge rule (D-096).
		argv := mergeArgv(t, "owner", []string{"Bash(gh:*)", "Bash(git:*)"}, []string{"gh"})
		if d := flagValues(argv, "--disallowedTools"); !slices.Contains(d, "Bash(gh:*)") {
			t.Errorf("--disallowedTools %v, want Bash(gh:*)", d)
		}
		for _, a := range flagValues(argv, "--allowedTools") {
			if strings.HasPrefix(a, "Bash(gh") {
				t.Errorf("--allowedTools passes %s", a)
			}
		}
	})
}

const mergeQueueClaude = `#!/bin/sh
cat > "$Q/prompt"
id=$(head -1 "$Q/prompt" | sed 's/^# sf-ship \([A-Z0-9-]*\):.*/\1/')
echo "start $id" >> "$Q/log"
if grep -q "Gate ran" "$Q/prompt" && grep -q "git merge origin/main" "$Q/prompt"; then echo "behind $id" >> "$Q/log"; fi
if [ "$id" = BUG-1 ]; then
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/BUG-1.md && rm docs/work-items/BUG-1.md.bak
  git commit -qam "docs(BUG-1): done" && git push -q "$(git remote get-url origin)" HEAD:main && git fetch -q origin && touch "$Q/merged-$id" # stands in for the forge's merge
fi
echo "end $id" >> "$Q/log"
echo '{"session_id":"s1","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

// mergeQueueRepo is bugRepo with BUG-2 beside BUG-1, each on its own
// pushed branch with a test naming AC-1 and a gate record at the base's
// tip, so both read shipped on one base tip once the forge says their pull
// requests are open.
func mergeQueueRepo(t *testing.T) (root, dir string) {
	t.Helper()
	root, dir = bugRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "docs/work-items/BUG-2.md"), []byte("---\nid: BUG-2\ntitle: another\nstatus: pending\nkind: bug\npriority: high\nacceptance: [\"AC-1 fixed\"]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "BUG-2")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	for _, id := range []string{"BUG-1", "BUG-2"} {
		br := "fix/" + id + "-thing"
		sh(t, dir, "git", "switch", "-q", "-c", br, "main")
		sh(t, dir, "sed", "-i.bak", "s/status: pending/status: in-progress/", "docs/work-items/"+id+".md")
		sh(t, dir, "rm", "docs/work-items/"+id+".md.bak")
		if err := os.WriteFile(filepath.Join(dir, strings.ToLower(id)+"_test.go"), []byte("package x\n// t.Run(\""+id+" AC-1: fixed\")\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		tip, _ := gitOut(dir, "rev-parse", "main")
		if err := os.MkdirAll(filepath.Join(dir, "docs/work-items", id), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "docs/work-items", id, "gate.md"), []byte("---\ntool: gate\nsha: "+strings.TrimSpace(string(tip))+"\nresult: pass\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "fix(x): "+id)
		sh(t, dir, "git", "push", "-q", "-u", "origin", br)
	}
	sh(t, dir, "git", "switch", "-q", "--detach", "main")
	return root, dir
}

func TestMergeSelfOneAtATime(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-7: factory run ships one green pull request at a time, re-reads the base, and the other re-ships with its gate behind; a ship that leaves its pull request open runs once and is skipped", func(t *testing.T) {
		root, dir := mergeQueueRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(mergeQueueClaude), 0o755); err != nil {
			t.Fatal(err)
		}
		// the ship's after tools call the forge (T-041): a fake gh on this
		// runner's PATH only, since the test runs in parallel
		ghBin := t.TempDir()
		if err := testbin.WriteFile(filepath.Join(ghBin, "gh"), []byte(fakeGHLog), 0o755); err != nil {
			t.Fatal(err)
		}
		environ := append(os.Environ(), "PATH="+ghBin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_LOG="+filepath.Join(ghBin, "gh.log"))
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: "self", Judges: []string{}}
		a.Defaults()
		eng := func() (*state.Engine, error) {
			return state.New(dir, a, func(branch string) (*state.PR, error) {
				id := strings.TrimSuffix(strings.TrimPrefix(branch, "fix/"), "-thing")
				st := "OPEN"
				if _, err := os.Stat(filepath.Join(root, "merged-"+id)); err == nil {
					st = "MERGED"
				}
				return &state.PR{Number: 1, State: st, URL: "u-" + id}, nil
			})
		}
		e, err := eng()
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"BUG-1", "BUG-2"} {
			if s, _ := e.Of(id); s.State != state.Shipped || s.Next != "sf-ship" || s.GateBehind != 0 {
				t.Fatalf("before the run %s reads %s → %s, behind %d; want shipped → sf-ship on one tip", id, s.State, s.Next, s.GateBehind)
			}
		}
		r := &Runner{Environ: environ, Env: []string{"Q=" + root}, Root: dir, Claude: fake, Engine: eng}
		res, err := r.Run(context.Background(), 5, 0)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(root, "log"))
		if got := strings.TrimSpace(string(b)); got != "start BUG-1\nend BUG-1\nstart BUG-2\nbehind BUG-2\nend BUG-2" {
			t.Fatalf("sessions:\n%s\nwant BUG-1's ship, then BUG-2's with its gate behind, one at a time", got)
		}
		if len(res) != 2 || res[1].Item != "BUG-2" || res[1].Attempts != 1 || !res[1].Held {
			t.Errorf("results %+v, want BUG-2's ship held after one attempt", res)
		}
		e, _ = eng()
		if s, _ := e.Of("BUG-1"); s.State != state.Done {
			t.Errorf("BUG-1 reads %s after its merge, want done", s.State)
		}
		if s, _ := e.Of("BUG-2"); s.State != state.Shipped || s.Next != "sf-ship" || s.GateBehind < 1 {
			t.Errorf("BUG-2 reads %s → %s, behind %d; want shipped → sf-ship with its gate behind", s.State, s.Next, s.GateBehind)
		}
	})
}

func TestMergeSelfPicksAJudgedDecision(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-6: factory run's pick takes a judged decision under merge self and skips it under merge owner", func(t *testing.T) {
		_, dir := bugRepo(t)
		sh(t, dir, "git", "switch", "-q", "-c", "fix/BUG-1-x") // BUG-1 out of the way: claimed, not ready
		sh(t, dir, "git", "commit", "-q", "--allow-empty", "-m", "claim")
		sh(t, dir, "git", "push", "-q", "-u", "origin", "fix/BUG-1-x")
		sh(t, dir, "git", "switch", "-q", "main")
		d := "# D-1 — x\n\n**status**: proposed\n"
		if err := os.MkdirAll(filepath.Join(dir, "docs/decisions/judgments"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "docs/decisions/D-1.md"), []byte(d), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "D-1")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		blob, _ := gitOut(dir, "rev-parse", "main:docs/decisions/D-1.md")
		sh(t, dir, "git", "switch", "-q", "-c", "docs/D-1-judge")
		if err := os.WriteFile(filepath.Join(dir, "docs/decisions/judgments/D-1.md"), []byte("---\njudge: owner\nverdict: accept\nsha: "+strings.TrimSpace(string(blob))+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "judged")
		sh(t, dir, "git", "push", "-q", "-u", "origin", "docs/D-1-judge")
		sh(t, dir, "git", "switch", "-q", "--detach", "main")
		for merge, want := range map[string]string{"self": "D-1", "owner": ""} {
			a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "github", Merge: merge, Decisions: "docs/decisions", Judges: []string{"owner"}}
			a.Defaults()
			e, err := state.New(dir, a, func(string) (*state.PR, error) { return &state.PR{State: "OPEN", URL: "u"}, nil })
			if err != nil {
				t.Fatal(err)
			}
			if s, _ := e.Of("D-1"); s.State != state.Judged {
				t.Fatalf("D-1 reads %s, want judged", s.State)
			}
			skip := map[string]bool{"BUG-1": true}
			if got, err := pick(e, skip); err != nil || got.id != want {
				t.Errorf("merge %s: pick %q (%v), want %q", merge, got.id, err, want)
			}
		}
	})
}
