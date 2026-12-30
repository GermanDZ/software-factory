package main_test

// BUG-057: a case's gate can pass, since its repository holds the release
// tags its base had, and a stuck ship step is not run again on unchanged
// work. The tests run the tool as T-128's do (accRun), over a source of one
// case whose gate command each test gives.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
	"github.com/GermanDZ/software-factory/internal/testbin"
	"github.com/GermanDZ/software-factory/internal/testgit"
)

// The gate source's commits, by when they were made: the base is made at
// noon on 2026-01-02.
const (
	gateFirst = "2026-01-01T12:00:00Z"
	gateBase  = "2026-01-02T12:00:00Z"
	gateAfter = "2026-01-02T12:00:01Z"
	gateLater = "2026-01-03T12:00:00Z"
)

// gateSource is a source repository of one case, T-1, whose adapter's gate
// command is gate and whose sessions are resumed once: main is first,
// base (T-1's merge's first parent), the merge, and a later commit; side is
// on a branch off first that never merged.
type gateSource struct {
	accSource
	first, base, side string
}

// gateGit runs git in dir with the commit and tag dates at when.
func gateGit(t *testing.T, dir, when string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(append(os.Environ(), testgit.Env()...), "GIT_AUTHOR_DATE="+when, "GIT_COMMITTER_DATE="+when)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func makeGateSource(t *testing.T, gate string) gateSource {
	t.Helper()
	d := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	gitfixture.Init(t, d, "-b", "main")
	accGit(t, d, "config", "user.name", "Fixture")
	accGit(t, d, "config", "user.email", "fixture@example.com")
	commit := func(when, msg string) string {
		accGit(t, d, "add", "-A")
		gateGit(t, d, when, "commit", "-q", "-m", msg)
		return accGit(t, d, "rev-parse", "HEAD")
	}
	item := func(status string) string {
		return accItem("T-1", "chore", status, "greet by name", "AC-1 Greet says hello to the name")
	}
	s := gateSource{accSource: accSource{dir: d}}
	accWrite(t, d, "go.mod", "module example.com/tiny\n\ngo 1.21\n")
	accWrite(t, d, ".claude/factory.yml", strings.Replace(accAdapter, "go test ./...", fmt.Sprintf("%q", gate), 1)+"session:\n  retries: 1\n")
	accWrite(t, d, "cmd/factory/greet/greet.go", accGreetBase)
	s.first = commit(gateFirst, "chore: init")
	accWrite(t, d, "docs/work-items/T-1.md", item("pending"))
	// The base is signed, by a gpg that signs and verifies anything.
	gpg := filepath.Join(t.TempDir(), "gpg")
	if err := testbin.WriteFile(gpg, []byte(gateGPG), 0o755); err != nil {
		t.Fatal(err)
	}
	accGit(t, d, "config", "gpg.program", gpg)
	accGit(t, d, "config", "log.showSignature", "true")
	accGit(t, d, "config", "commit.gpgsign", "true")
	s.base = commit(gateBase, "docs(T-1): file work item")
	accGit(t, d, "config", "commit.gpgsign", "false")

	accGit(t, d, "checkout", "-q", "-b", "chore/T-1-greet")
	accWrite(t, d, "cmd/factory/greet/greet.go", accGreetT1)
	accWrite(t, d, "cmd/factory/greet/greet_test.go", accGreetTest)
	accWrite(t, d, "docs/work-items/T-1.md", item("done"))
	commit(gateLater, "chore(greet): T-1 greet by name")
	accGit(t, d, "checkout", "-q", "main")
	gateGit(t, d, gateLater, "merge", "-q", "--no-ff", "-m", "Merge pull request #1 from o/chore/T-1-greet", "chore/T-1-greet")
	s.t1 = accGit(t, d, "rev-parse", "HEAD")
	accWrite(t, d, "README.md", accLaterMarker+"\n")
	s.later = commit(gateLater, "docs: a later commit")
	s.until = s.later

	accGit(t, d, "checkout", "-q", "-b", "side", s.first)
	accWrite(t, d, "side.txt", "never merged\n")
	s.side = commit(gateFirst, "chore: on the side")
	accGit(t, d, "checkout", "-q", "main")
	return s
}

const gateGPG = `#!/bin/sh
cat > /dev/null
echo "a signature" >&2
case "$*" in
*--verify*) echo "[GNUPG:] GOODSIG 0 fixture" ;;
*) echo "[GNUPG:] SIG_CREATED D" >&2
   printf -- '-----BEGIN PGP SIGNATURE-----\n\nx\n-----END PGP SIGNATURE-----\n' ;;
esac
`

// gateFake is the fake claude: it logs each step's name to DIR/steps.log (a
// resumed session's prompt names none, and it does nothing);
// build builds T-1; ship marks it done and then does what SHIP says for the
// n-th ship of the case, a word a ship, the last word for every later one:
// code changes a file outside items_dir, back takes the last change to it
// back in the same session it makes it, open leaves the item not
// done, dirty leaves a change it did not commit, notes writes only the item's notes.
const gateFake = `#!/bin/sh
step=$(sed -n '1s/^# \(sf-[a-z-]*\) .*/\1/p')
[ -n "$step" ] && echo "$step" >> 'DIR/steps.log'
case "$step" in
sf-build)
  cat > cmd/factory/greet/greet.go <<'EOF'
` + accGreetT1 + `EOF
  cat > cmd/factory/greet/built_test.go <<'EOF'
package greet

import "testing"

func TestBuilt(t *testing.T) {
	t.Run("T-1 AC-1: Greet says hello to the name", func(t *testing.T) {
		if Greet("ann") != "hello, ann" {
			t.Fatal(Greet("ann"))
		}
	})
}
EOF
  git add -A && git commit -qm "chore(greet): T-1 greet" ;;
sf-ship)
  sed -i.bak 's/status: in-progress/status: done/' docs/work-items/T-1.md && rm -f docs/work-items/T-1.md.bak
  mkdir -p docs/work-items/T-1
  echo "a ship" >> docs/work-items/T-1/ship-notes.md
  n=$(grep -c sf-ship 'DIR/steps.log')
  set -- SHIP
  while [ "$n" -gt 1 ] && [ $# -gt 1 ]; do shift; n=$((n-1)); done
  case "$1" in
  code) echo "a fix" >> fixes.txt ;;
  open) sed -i.bak 's/status: done/status: in-progress/' docs/work-items/T-1.md && rm -f docs/work-items/T-1.md.bak ;;
  back) echo "a fix" >> fixes.txt; git add -A; git commit -qm "fix: T-1 a try"; git rm -qf fixes.txt ;;
  esac
  [ "$1" = dirty ] || git add -A
  git commit -qam "docs(T-1): done"
  [ "$1" != dirty ] || echo "a fix" >> fixes.txt ;;
esac >&2
echo "{\"session_id\":\"s-$$\",\"total_cost_usd\":0.25,\"num_turns\":2,\"is_error\":false,\"result\":\"done\"}"
`

// gateResult is the one case's baseline run in report.json.
type gateResult struct {
	State, Note string
	Steps       int
}

// gateRun replays s's one case with ships as the fake's SHIP; it returns the
// result, the steps the sessions ran, and the output directory.
func gateRun(t *testing.T, s gateSource, ships string) (gateResult, string, string) {
	t.Helper()
	benchDir, fake := t.TempDir(), t.TempDir()
	cases := accWriteBench(t, benchDir, s.accSource, accCasePin{item: "T-1", merge: s.t1, own: accT1Own, check: accPinT1(s.accSource).check})
	for name, body := range map[string]string{
		"claude": strings.NewReplacer("DIR", fake, "SHIP", ships).Replace(gateFake),
		"gh":     "#!/bin/sh\nexit 1\n",
	} {
		if err := testbin.WriteFile(filepath.Join(fake, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(t.TempDir(), "run")
	stdout, stderr, code := accRun(t, accEnv(t, fake), cases, accVars(out, benchDir))
	if code != 0 {
		t.Fatalf("replay exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	t.Logf("stdout:\n%s\nstderr:\n%s", stdout, stderr) // printed when the test fails
	b, err := os.ReadFile(filepath.Join(out, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Cases []struct{ Runs map[string]gateResult }
	}
	if err := json.Unmarshal(b, &rep); err != nil || len(rep.Cases) != 1 {
		t.Fatalf("report.json: %v\n%s", err, b)
	}
	return rep.Cases[0].Runs["baseline"], strings.Join(accLines(filepath.Join(fake, "steps.log")), " "), out
}

func TestCaseHoldsItsBasesTags(t *testing.T) {
	t.Parallel()
	t.Run("BUG-057 AC-1: a case's repository holds the tags its base had, and no other, so a gate that reads one passes", func(t *testing.T) {
		s := makeGateSource(t, "git cat-file -e refs/tags/v0.1.0^{commit} && git cat-file -e refs/tags/v0.2.0^{commit}")
		// The operator's git shows signatures, and the base has one.
		if shown := accGit(t, s.dir, "show", "-s", "--format=%ct", s.base); !strings.Contains(shown, "a signature") {
			t.Fatalf("fixture: git show prints no signature: %q", shown)
		}
		annotated := func(when, name, at string) {
			gateGit(t, s.dir, when, "tag", "-a", "-m", "notes of "+name, name, at)
		}
		// Held: made by the base's time, on it or an ancestor.
		annotated(gateFirst, "v0.1.0", s.first)
		annotated(gateBase, "v0.2.0", s.base) // the same second
		accGit(t, s.dir, "tag", "light/first", s.first)
		accGit(t, s.dir, "tag", "light-base", s.base)
		// Not held.
		annotated(gateAfter, "late-first", s.first)
		annotated(gateAfter, "late-base", s.base)
		annotated(gateFirst, "early-later", s.later) // backdated
		annotated(gateFirst, "early-side", s.side)
		accGit(t, s.dir, "tag", "light-merge", s.t1)
		accGit(t, s.dir, "tag", "light-later", s.later)
		accGit(t, s.dir, "tag", "light-side", s.side)
		// The operator's own config must not add one.
		accGit(t, s.dir, "config", "push.followTags", "true")

		res, steps, out := gateRun(t, s, "notes")
		if res.State != "done" || res.Note != "" || steps != "sf-build sf-ship" {
			t.Errorf("the case ended %+v after %q, want done after one build and one ship", res, steps)
		}
		want := strings.Join([]string{
			"refs/tags/light-base " + s.base,
			"refs/tags/light/first " + s.first,
			"refs/tags/v0.1.0 " + s.first,
			"refs/tags/v0.2.0 " + s.base,
		}, "\n")
		pairs := accCaseDirs(t, out)
		if len(pairs) != 1 {
			t.Fatalf("%d case directories, want 1", len(pairs))
		}
		for _, g := range pairs[0] {
			var got []string
			for _, ref := range strings.Fields(accGit(t, g, "for-each-ref", "--format=%(refname)", "refs/tags")) {
				got = append(got, ref+" "+accGit(t, g, "rev-parse", ref+"^{commit}"))
			}
			if strings.Join(got, "\n") != want {
				t.Errorf("%s holds the tags\n%s\nwant\n%s", g, strings.Join(got, "\n"), want)
			}
		}
	})
}

func TestStuckShipNotRunAgainOnUnchangedWork(t *testing.T) {
	t.Parallel()
	const stuck = "stopped: ship was stuck, its gate red, with the work unchanged"
	const twice = "stopped: the same state and next after two steps"
	t.Run("BUG-057 AC-2: a stuck ship step is run again only when it changed the work", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, gate, ships, steps, note string
			done                           bool
		}{
			{"BUG-057 AC-2: a stuck ship that changed only the item's records is not run again, and the note says so",
				"false", "notes", "sf-build sf-ship", stuck, false},
			{"BUG-057 AC-2: a stuck ship that took its own change back left the work unchanged",
				"false", "back", "sf-build sf-ship", stuck, false},
			{"BUG-057 AC-2: a stuck ship that changed the work is run again, to the two-step rule",
				"false", "code", "sf-build sf-ship sf-ship", twice, false},
			{"BUG-057 AC-2: a second ship that changes nothing more is where it stops",
				"false", "code notes", "sf-build sf-ship sf-ship", stuck, false},
			{"BUG-057 AC-2: a second ship whose fix is the last the gate needs ends done",
				`test "$(grep -c fix fixes.txt)" = 2`, "code", "sf-build sf-ship sf-ship", "", true},
			{"BUG-057 AC-2: a ship whose gate is green is run again, though it changed no work",
				"true", "open", "sf-build sf-ship sf-ship", twice, false},
			{"BUG-057 AC-2: a ship that left its fix uncommitted, so that no gate ran, is run again",
				"grep -q fix fixes.txt", "dirty code", "sf-build sf-ship sf-ship", "", true},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				res, steps, _ := gateRun(t, makeGateSource(t, c.gate), c.ships)
				if steps != c.steps || res.Steps != len(strings.Fields(c.steps)) {
					t.Errorf("the case ran %q and reports %d steps, want %q", steps, res.Steps, c.steps)
				}
				if res.Note != c.note || (res.State == "done") != c.done {
					t.Errorf("the case ended %+v, want done %v with the note %q", res, c.done, c.note)
				}
			})
		}
	})
}
