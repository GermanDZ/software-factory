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

// failPosts has the forge refuse every comment until post.fail is removed.
func (f *discussFix) failPosts(t *testing.T) {
	t.Helper()
	f.fake(t, "gh", discussGH, "post() { # post <issue number>\n", "post() {\n[ -f \"$GH_DIR/post.fail\" ] && { echo 'HTTP 502' >&2; exit 1; }\n")
	plugWrite(t, filepath.Join(f.gh, "post.fail"), "")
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
		f.failPosts(t)
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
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

	t.Run("T-149 AC-2: a reply the forge did not take is posted by the next step, with no session", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, strings.Replace(discussOn, "retries: 1", "retries: 0", 1))
		f.failPosts(t)
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		for range 2 { // while the forge refuses it, no session is paid for again
			_, _, _ = f.factory(t, "", "run", "--max", "1")
		}
		wantList(t, "T-1's sessions while the forge refuses the reply", ofID(f.sessions(t), "T-1"), []string{"sf-discuss T-1"})
		if err := os.Remove(filepath.Join(f.gh, "post.fail")); err != nil {
			t.Fatal(err)
		}
		_, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss")
		if got := f.posted(t); err != nil || len(got) != 1 {
			t.Errorf("the step (%v) posted %q, want the kept reply\n%s", err, got, all)
		}
		wantList(t, "T-1's sessions", ofID(f.sessions(t), "T-1"), []string{"sf-discuss T-1"})
		if _, err := os.Stat(talkWorktree(f)); !os.IsNotExist(err) {
			t.Errorf("the worktree is there after its reply was posted (%v)", err)
		}
	})

	t.Run("T-149 AC-2: a session that times out with a reply the forge did not take leaves it to the next run", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, strings.Replace(discussOn, "retries: 1", "retries: 0, timeout: 2s", 1))
		f.fake(t, "claude", discussClaude, "echo '{\"session_id\"", "[ \"${who% *}\" = sf-discuss ] && exec sleep 60\necho '{\"session_id\"")
		f.failPosts(t)
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		_, _, _ = f.factory(t, "", "run", "--max", "1")
		if err := os.Remove(filepath.Join(f.gh, "post.fail")); err != nil {
			t.Fatal(err)
		}
		_, all, _ := f.factory(t, "", "run", "--max", "1")
		if got := f.posted(t); len(got) != 1 {
			t.Errorf("the next run posted %q, want the kept reply\n%s", got, all)
		}
	})

	t.Run("T-149 AC-2: a reply that names an older unread comment ends its round, and the newer one is owed the next", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		f.say(t, 11, "OWNER", "And on Sundays?")
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		plugWrite(t, filepath.Join(f.out, "reply/T-1/read"), "1001")
		if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err != nil {
			t.Errorf("the step: %v\n%s", err, all)
		}
		if p, _ := filepath.Glob(filepath.Join(f.out, "prompt-*")); len(p) != 1 {
			t.Errorf("%d attempts, want 1: the reply is on the issue", len(p))
		}
		wantList(t, "the rows", nexts(f.rows(t), "sf-discuss"), []string{"T-1 #11"})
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

	t.Run("T-149 AC-6: a reply stuck on one issue does not hold back the reply on another issue of the same item", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		_, _, _ = f.factory(t, "", "run", "--max", "1") // stuck on #11
		f.issue(t, 20, "OWNER", "the same, again")
		f.say(t, 20, "OWNER", "<!-- factory:covered T-1 -->\nAnd the colour?")
		f.reply(t, "T-1", 20, "factory: answer\n\nBlue.")
		_, all, _ := f.factory(t, "", "run", "--max", "1")
		if got := f.posted(t); len(got) != 1 || !strings.HasPrefix(got[0], "#20 ") {
			t.Errorf("posted %q, want the reply on #20\n%s", got, all)
		}
	})

	t.Run("T-149 AC-6: a session that leaves its reply file as a link is stuck, and the next run does not pay for it again", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		f.fake(t, "claude", discussClaude, "echo '{\"session_id\":\"\"", "mkdir -p docs/work-items/T-1; ln -sf /dev/null docs/work-items/T-1/discuss.json\necho '{\"session_id\":\"s1\"")
		_, _, _ = f.factory(t, "", "run", "--max", "1")
		first, _ := filepath.Glob(filepath.Join(f.out, "prompt-*"))
		_, all, _ := f.factory(t, "", "run", "--max", "1")
		if s := f.sessions(t); len(first) != 2 || len(ofID(s, "T-1")) != 1 {
			t.Errorf("%d attempts, then sessions %q, want T-1 left after two attempts\n%s", len(first), s, all)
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

func TestDiscussTitled(t *testing.T) {
	t.Parallel()

	t.Run("T-154 AC-3: with no inbox to say it, the first reply under an id says what the issue is about, before its marker, and the next does not", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn)
		f.issue(t, 20, "OWNER", "Was it the heron?")
		talkTitle := func(s string) { plugWrite(t, filepath.Join(f.gh, "issues/20/title"), s+"\n") }
		talkReply := func(id string) string {
			t.Helper()
			f.reply(t, id, 20, "factory: answer\n\nNo.")
			_, all, err := f.factory(t, "", "step", id, "--step", "discuss")
			got := f.posted(t)
			if err != nil || len(got) == 0 {
				t.Fatalf("the step: %v, posted %q\n%s", err, got, all)
			}
			return got[len(got)-1]
		}
		talkTitle("T-2: who parked it?")
		if got := talkReply("T-2"); !strings.HasSuffix(got, "No.\n\nThis issue is about T-2: the item T-2\n\n<!-- factory:reply T-2 to 0 -->") {
			t.Errorf("the first reply is %q", got)
		}
		f.say(t, 20, "OWNER", "Then who?")
		if got := talkReply("T-2"); strings.Contains(got, "is about") {
			t.Errorf("the second reply says it again: %q", got)
		}
		// T-1's own issue is linked by its issue:, so nothing is said there.
		f.reply(t, "T-1", 11, "factory: answer\n\nYes.")
		if _, all, err := f.factory(t, "", "step", "T-1", "--step", "discuss"); err != nil {
			t.Fatalf("T-1's step: %v\n%s", err, all)
		}
		for _, p := range f.posted(t) {
			if strings.HasPrefix(p, "#11 ") && strings.Contains(p, "is about") {
				t.Errorf("the reply on #11 is %q", p)
			}
		}
		talkTitle("T-1: who parked it?")
		f.say(t, 20, "OWNER", "And this one?")
		if got := talkReply("T-1"); !strings.Contains(got, "This issue is about T-1: the item T-1\n") {
			t.Errorf("the first reply under the next id is %q", got)
		}
	})

	t.Run("T-154 AC-3: a run whose comment the forge refuses says so once, though it reads the issues again, and goes on", func(t *testing.T) {
		t.Parallel()
		f := talkRepo(t, discussOn+"inbox: {}\n")
		f.close(t, 11)
		f.failPosts(t)
		f.issue(t, 20, "OWNER", "")
		plugWrite(t, filepath.Join(f.gh, "issues/20/title"), "T-2: who parked it?\n")
		_, all, _ := f.factory(t, "", "run", "--max", "5")
		if n := strings.Count(all, "inbox: #20 T-2 stuck: "); n != 1 {
			t.Errorf("the run says it %d times, want once\n%s", n, all)
		}
		log, err := os.ReadFile(filepath.Join(f.gh, "log"))
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(log), "issues/20/comments -f body="); n < 2 {
			t.Errorf("the comment was tried %d times, want each pass\n%s", n, all)
		}
		if len(f.sessions(t)) == 0 {
			t.Errorf("the run started nothing\n%s", all)
		}
	})
}
