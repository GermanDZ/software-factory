package sessiontest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// talkRepo has T-1, on whose issue 11 the owner asked something (comment
// 1001), and T-2, which names no issue. Its sessions have an id, so a
// failed one is resumed.
func talkRepo(t *testing.T, adapter string) *discussFix {
	t.Helper()
	f := discussSetup(t, adapter, map[string]string{
		"docs/work-items/T-1.md": discussItem("T-1", "pending", "high", 11, `"AC-1 x"`),
		"docs/work-items/T-2.md": strings.Replace(discussItem("T-2", "pending", "low", 0, `"AC-1 x"`), "issue: 0\n", "", 1),
	})
	f.issue(t, 11, "OWNER", "a request")
	f.say(t, 11, "OWNER", "This should work differently.")
	f.fake(t, "claude", discussClaude, `"session_id":""`, `"session_id":"s1"`)
	return f
}

// fake rewrites a fake program with old replaced by new.
func (f *discussFix) fake(t *testing.T, name, script, old, new string) {
	t.Helper()
	if !strings.Contains(script, old) {
		t.Fatalf("the fake %s lacks %q", name, old)
	}
	dir := t.TempDir()
	if err := testbin.WriteFile(filepath.Join(dir, name), []byte(strings.Replace(script, old, new, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	for i, kv := range f.env {
		if p, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.env[i] = "PATH=" + dir + string(os.PathListSeparator) + p
		}
	}
}

func talkWorktree(f *discussFix) string {
	return filepath.Join(filepath.Dir(f.repo), "repo-worktrees", "T-1-discuss")
}

func TestDiscussNext(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-1: next prints the reply's step, so factory step $(factory next) runs it, and says when the discussions were not read", func(t *testing.T) {
		f := talkRepo(t, discussOn)
		out, all, err := f.factory(t, "", "next")
		if err != nil || out != "T-1 --step discuss\n" {
			t.Errorf("next: %v, stdout %q\n%s", err, out, all)
		}
		out, all, err = f.factory(t, "", "--offline", "next")
		if err != nil || out != "T-1\n" || !strings.Contains(all, "discussions not read (offline)") {
			t.Errorf("next --offline: %v, stdout %q\n%s", err, out, all)
		}
	})
}

func TestDiscussReplyGuards(t *testing.T) {
	t.Parallel()

	t.Run("T-149 AC-2: a refused reply resumes the session with the tool's reason, leaves no worktree, and the item's own is not touched", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.\n<!-- factory:covered T-2 -->")
		_, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss")
		if err == nil || len(f.posted(t)) != 0 {
			t.Errorf("a reply with a forged marker: %v, posted %q\n%s", err, f.posted(t), all)
		}
		wantList(t, "the sessions", f.sessions(t)[:1], []string{"sf-discuss T-1"})
		if p := f.prompt(t, 1); !strings.Contains(p, brief.TurnEnds) {
			t.Errorf("the brief does not say the turn's end is the session's:\n%s", p)
		}
		if p := f.prompt(t, 2); !strings.Contains(p, "marker, which only the factory writes") || !strings.Contains(p, "Write the reply file again") || strings.Contains(p, "branch") {
			t.Errorf("the resumed session is told:\n%s", p)
		}
		for _, d := range []string{talkWorktree(f), strings.TrimSuffix(talkWorktree(f), "-discuss")} {
			if _, err := os.Stat(d); !os.IsNotExist(err) {
				t.Errorf("%s is there after the step (%v)", d, err)
			}
		}
	})

	t.Run("T-149 AC-2: a reply the forge did not take stays in the worktree, and factory discuss posts it later, once", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, strings.Replace(discussOn, "retries: 1", "retries: 0", 1))
		f.fake(t, "gh", discussGH, "post() { # post <issue number>\n", "post() {\n[ -f \"$GH_DIR/post.fail\" ] && { echo 'HTTP 502' >&2; exit 1; }\n")
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		plugWrite(t, filepath.Join(f.gh, "post.fail"), "")
		if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err == nil || !strings.Contains(all, "HTTP 502") {
			t.Errorf("the step with a failing post: %v\n%s", err, all)
		}
		if err := os.Remove(filepath.Join(f.gh, "post.fail")); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if _, all, err := f.factory(t, "", "discuss", "T-1"); err != nil {
				t.Errorf("discuss: %v\n%s", err, all)
			}
		}
		if got := f.posted(t); len(got) != 1 || !strings.HasPrefix(got[0], "#11 factory: answer") {
			t.Errorf("posted %q, want the reply once", got)
		}
	})

	t.Run("T-149 AC-2: a reply file that is a link, is no JSON or names a comment nobody trusted wrote is not posted", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		stranger := f.say(t, 11, "NONE", "me too")
		p := filepath.Join(talkWorktree(f), "docs/work-items/T-1/discuss.json")
		good := `{"issue":11,"read":1001,"body":"factory: answer\n\nYes."}`
		for _, body := range []string{"yes", strings.Replace(good, "1001", fmt.Sprint(stranger), 1), strings.Replace(good, "1001", "0", 1)} {
			plugWrite(t, p, body)
			if _, all, err := f.factory(t, "", "discuss", "T-1"); err == nil || !strings.Contains(all, "not posted") {
				t.Errorf("%s: %v\n%s", body, err, all)
			}
		}
		elsewhere := filepath.Join(t.TempDir(), "f.json")
		plugWrite(t, elsewhere, good)
		if err := os.Symlink(elsewhere, p); err != nil {
			t.Fatal(err)
		}
		if _, all, err := f.factory(t, "", "discuss", "T-1"); err == nil {
			t.Errorf("a link was read\n%s", all)
		}
		if got := f.posted(t); len(got) != 0 {
			t.Errorf("posted %q, want nothing", got)
		}
	})
}

func TestDiscussRun(t *testing.T) {
	t.Parallel()

	t.Run("T-149 AC-6: a reply left stuck is left by the next run until a new comment, and its item waits with it", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		_, _, _ = f.factory(t, "", "run", "--max", "1")                          // no reply set: stuck after two attempts
		if p := f.prompt(t, 2); !strings.Contains(p, "found no reply to post") { // the resumed attempt
			t.Fatalf("the second attempt is told:\n%s", p)
		}
		_, all, err := f.factory(t, "", "run", "--max", "5")
		s := f.sessions(t)[1:]
		if err != nil || len(ofID(s, "T-1")) != 0 || len(ofID(s, "T-2")) == 0 {
			t.Errorf("the next run (%v) started %q, want T-2 alone\n%s", err, s, all)
		}
		for _, w := range []string{"T-1 is stuck at discuss", "`factory step T-1 --step discuss` tries it again", "T-1 waits: a reply is owed on issue #11"} {
			if !strings.Contains(all, w) {
				t.Errorf("the run does not say %q\n%s", w, all)
			}
		}
		f.say(t, 11, "OWNER", "Well?")
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		_, all, _ = f.factory(t, "", "run", "--max", "1")
		if got := f.posted(t); len(got) != 1 {
			t.Errorf("after a new comment the run posted %q, want one reply\n%s", got, all)
		}
	})

	t.Run("T-149 AC-6: an item stuck at its own step still gets its reply, and the reply does not start that step again", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		f.say(t, 11, "OWNER", "factory: answer\n\nIt does.")
		_, _, _ = f.factory(t, "", "run", "--max", "1")
		own := len(f.sessions(t))
		if own == 0 || slices.Contains(f.sessions(t), "sf-discuss T-1") {
			t.Fatalf("sessions %q, want T-1's own step", f.sessions(t))
		}
		f.say(t, 11, "OWNER", "Why is it slow?")
		f.reply(t, "T-1", 11, "factory: answer\n\nIt is stuck.")
		_, all, _ := f.factory(t, "", "run", "--max", "5")
		s := f.sessions(t)[own:]
		wantList(t, "T-1's sessions", ofID(s, "T-1"), []string{"sf-discuss T-1"})
		if !strings.Contains(all, "T-1 is stuck at plan") {
			t.Errorf("the reply hid that T-1 is stuck at its plan\n%s", all)
		}
	})

	t.Run("T-149 AC-4: when the discussions cannot be read the run says so once, starts nothing on an item that names an issue and goes on with the rest", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		plugWrite(t, filepath.Join(f.gh, "issues.fail"), "")
		_, all, err := f.factory(t, "", "run", "--max", "5")
		s := f.sessions(t)
		if err != nil || len(ofID(s, "T-1")) != 0 || len(ofID(s, "T-2")) == 0 {
			t.Errorf("the run (%v) started %q, want T-2 alone\n%s", err, s, all)
		}
		if strings.Count(all, "discussions not read") != 1 || !strings.Contains(all, "T-1 waits: the forge could not be read") {
			t.Errorf("the run does not say why T-1 waits, or says it more than once\n%s", all)
		}
	})

	t.Run("T-149 AC-4: a held item prints its line once, with the issue and the age", func(t *testing.T) {
		t.Parallel()
		f, _ := heldRepo(t, false, "factory: question\n\nPaper or mail?")
		_, all, _ := f.factory(t, "", "run", "--max", "5")
		if n := strings.Count(all, "T-1 waits: issue #11 waits on a person (3d); no step starts on it"); n != 1 {
			t.Errorf("the hold's line is printed %d times, want 1\n%s", n, all)
		}
	})
}
